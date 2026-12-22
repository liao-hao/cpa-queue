package main

import (
	"sort"
	"time"
)

const (
	interval = 5
	buckets  = 30 * 60 / interval
	eventCap = 50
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
	Canceled    uint64 `json:"canceled"`
}

type entry struct {
	Number   uint64 `json:"number"`
	Model    string `json:"model"`
	Caller   string `json:"caller,omitempty"`
	Label    string `json:"label,omitempty"`
	At       int64  `json:"at"`
	WaitMS   int64  `json:"waitMs"`
	Deadline int64  `json:"deadline,omitempty"`
	Outcome  string `json:"outcome,omitempty"`
}

type history struct {
	day        daily
	midnight   time.Time
	points     [buckets][3]int64
	last       int64
	used       int
	recent     [eventCap]entry
	next, size int
}

func (h *history) resetDay(now time.Time, zone *time.Location, active int) {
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
		h.resetDay(now, g.zone, len(g.active))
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
	return entry{Number: req.number, Model: req.model, Caller: req.caller, At: at.UnixMilli(), WaitMS: at.Sub(req.arrived).Milliseconds()}
}

func (h *history) record(req *request, now time.Time, outcome string) {
	e := row(req, now)
	e.Outcome = outcome
	h.recent[h.next] = e
	h.next = (h.next + 1) % eventCap
	h.size = min(eventCap, h.size+1)
}

type snapshot struct {
	Version    string     `json:"version"`
	Now        int64      `json:"now"`
	Limit      int        `json:"limit"`
	QueueLimit int        `json:"queueLimit"`
	TimeoutMS  int64      `json:"timeoutMs"`
	Timezone   string     `json:"timezone"`
	Warning    string     `json:"warning,omitempty"`
	Daily      daily      `json:"daily"`
	Active     []entry    `json:"active"`
	Queue      []entry    `json:"queue"`
	Recent     []entry    `json:"recent"`
	Series     [][3]int64 `json:"series"`
}

func (g *gate) snapshot() snapshot {
	g.mu.Lock()
	now := time.Now()
	g.drain(now)
	h := &g.history
	s := snapshot{
		Version: version, Now: now.UnixMilli(), Limit: g.cfg.Max, QueueLimit: g.cfg.Queue,
		TimeoutMS: g.cfg.Wait.Milliseconds(), Timezone: g.cfg.Timezone, Warning: g.warning,
		Daily: h.day, Active: make([]entry, 0, len(g.active)), Queue: make([]entry, 0, g.queue.Len()),
		Recent: make([]entry, 0, h.size), Series: make([][3]int64, 0, h.used),
	}
	for _, r := range g.active {
		s.Active = append(s.Active, row(r, r.started))
	}
	for el := g.queue.Front(); el != nil; el = el.Next() {
		r := el.Value.(*waiter).req
		e := row(r, r.arrived)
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
	for _, rows := range [][]entry{s.Active, s.Queue, s.Recent} {
		for i := range rows {
			rows[i].Label = aliases[rows[i].Caller]
		}
	}
	sort.Slice(s.Active, func(i, j int) bool { return s.Active[i].Number < s.Active[j].Number })
	return s
}
