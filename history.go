package main

import (
	"sort"
	"time"
)

const (
	interval          = 5
	buckets           = 30 * 60 / interval
	eventCap          = 50
	accountHistoryCap = 256
)

type daily struct {
	Date        string `json:"date"`
	Since       int64  `json:"since"`
	Peak        int    `json:"peak"`
	Admitted    uint64 `json:"admitted"`
	Queued      uint64 `json:"queued"`
	WaitCount   uint64 `json:"waitCount"`
	WaitTotalMS int64  `json:"waitTotalMs"`
	TimedOut    uint64 `json:"timedOut"`
	Full        uint64 `json:"full"`
	Unavailable uint64 `json:"unavailable"`
	Canceled    uint64 `json:"canceled"`
}

type entry struct {
	Account  string `json:"account,omitempty"`
	Number   uint64 `json:"number"`
	Model    string `json:"model"`
	Caller   string `json:"caller,omitempty"`
	Label    string `json:"label,omitempty"`
	At       int64  `json:"at"`
	WaitMS   int64  `json:"waitMs"`
	Deadline int64  `json:"deadline,omitempty"`
	Outcome  string `json:"outcome,omitempty"`
}

type accountSummary struct {
	Code    string `json:"code"`
	Running int    `json:"running"`
	Waiting int    `json:"waiting"`
	Peak    int    `json:"peak"`
}

type history struct {
	peaks      map[accountID]int
	day        daily
	midnight   time.Time
	points     [buckets][3]int64
	last       int64
	used       int
	recent     [eventCap]entry
	next, size int
}

func (h *history) peakFor(a accountID, running int) {
	if running > h.peaks[a] && (len(h.peaks) < accountHistoryCap || h.peaks[a] != 0) {
		h.peaks[a] = running
	}
}

func (g *gate) resetDay(now time.Time, zone *time.Location) {
	h := &g.history
	h.peaks = make(map[accountID]int)
	for a, n := range g.counts {
		h.peakFor(a, n)
	}
	active := len(g.active)
	local := now.In(zone)
	y, m, d := local.Date()
	h.midnight = time.Date(y, m, d+1, 0, 0, 0, 0, zone)
	h.day = daily{Date: local.Format("2006-01-02"), Since: now.UnixMilli(), Peak: active}
}

// Fill gaps lazily using the previous occupancy at the start of the change.
// A short spike is retained even if it fits between two UI refreshes.
func (g *gate) observe(now time.Time) {
	h := &g.history
	if !now.Before(h.midnight) || now.UnixMilli() < h.day.Since {
		g.resetDay(now, g.zone)
	}
	h.day.Peak = max(h.day.Peak, len(g.active))
	tick := now.Unix() / interval
	if h.used == 0 || tick < h.last {
		h.last = tick - 1
		h.used = 0
	}
	a, q := int64(len(g.active)), int64(g.queue.Len())
	for i := max(h.last+1, tick-buckets+1); i <= tick; i++ {
		h.points[i%buckets] = [3]int64{i * interval * 1000, a, q}
		h.used = min(h.used+1, buckets)
	}
	h.last = tick
	point := &h.points[tick%buckets]
	point[1], point[2] = max(point[1], a), max(point[2], q)
}

func row(req *request, at time.Time) entry {
	return entry{Account: req.account.code(), Number: req.number, Model: req.model, Caller: req.caller, At: at.UnixMilli(), WaitMS: req.waited.Milliseconds()}
}

func (h *history) record(req *request, now time.Time, outcome string) {
	e := row(req, now)
	e.Outcome = outcome
	h.recent[h.next] = e
	h.next = (h.next + 1) % eventCap
	h.size = min(eventCap, h.size+1)
}

type snapshot struct {
	AccountLimit int              `json:"accountLimit"`
	Accounts     []accountSummary `json:"accounts"`
	Version      string           `json:"version"`
	Now          int64            `json:"now"`
	Limit        int              `json:"limit"`
	QueueLimit   int              `json:"queueLimit"`
	TimeoutMS    int64            `json:"timeoutMs"`
	Timezone     string           `json:"timezone"`
	Warning      string           `json:"warning,omitempty"`
	Daily        daily            `json:"daily"`
	Active       []entry          `json:"active"`
	Queue        []entry          `json:"queue"`
	Recent       []entry          `json:"recent"`
	Series       [][3]int64       `json:"series"`
}

func (g *gate) snapshot() snapshot {
	g.mu.Lock()
	now := time.Now()
	g.drain(now)
	h := &g.history
	s := snapshot{
		Version: version, AccountLimit: g.cfg.PerAccount, Now: now.UnixMilli(), Limit: g.cfg.Max, QueueLimit: g.cfg.Queue,
		TimeoutMS: g.cfg.Wait.Milliseconds(), Timezone: g.cfg.Timezone, Warning: g.warning,
		Daily: h.day, Active: make([]entry, 0, len(g.active)), Queue: make([]entry, 0, g.queue.Len()),
		Recent: make([]entry, 0, h.size), Series: make([][3]int64, 0, h.used),
	}
	accounts := make(map[string]accountSummary, len(h.peaks))
	for key, peak := range h.peaks {
		code := key.code()
		accounts[code] = accountSummary{Code: code, Peak: peak}
	}
	for key, running := range g.counts {
		code := key.code()
		a := accounts[code]
		a.Code, a.Running, a.Peak = code, running, max(a.Peak, running)
		accounts[code] = a
	}
	for _, r := range g.active {
		s.Active = append(s.Active, row(r, r.started))
	}
	for el := g.queue.Front(); el != nil; el = el.Next() {
		r := el.Value.(*waiter).req
		e := row(r, r.waitingSince.Add(-r.waited))
		if e.Account != "" {
			a := accounts[e.Account]
			a.Code = e.Account
			a.Waiting++
			accounts[e.Account] = a
		}
		e.Deadline = r.deadline.UnixMilli()
		s.Queue = append(s.Queue, e)
	}
	for i := 1; i <= h.size; i++ {
		s.Recent = append(s.Recent, h.recent[(h.next+eventCap-i)%eventCap])
	}
	for i := h.last - int64(h.used) + 1; i <= h.last; i++ {
		s.Series = append(s.Series, h.points[i%buckets])
	}
	aliases := g.cfg.Aliases
	g.mu.Unlock()
	s.Accounts = make([]accountSummary, 0, len(accounts))
	for _, a := range accounts {
		s.Accounts = append(s.Accounts, a)
	}
	sort.Slice(s.Accounts, func(i, j int) bool {
		a, b := s.Accounts[i], s.Accounts[j]
		return a.Code < b.Code
	})
	for _, rows := range [][]entry{s.Active, s.Queue, s.Recent} {
		for i := range rows {
			rows[i].Label = aliases[rows[i].Caller]
		}
	}
	sort.Slice(s.Active, func(i, j int) bool { return s.Active[i].Number < s.Active[j].Number })
	return s
}
