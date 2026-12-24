package main

import (
	"container/list"
	"strings"
	"sync"
	"time"
)

// A logical request can enter twice (before selection and after selection),
// and may switch credentials on retry. It owns at most one global slot and
// one credential slot. Only an opaque, truncated account code is displayed.
type request struct {
	id, model, caller               string
	account                         accountID
	number                          uint64
	started, waitingSince, deadline time.Time
	waited, budget                  time.Duration
	queued, waitReported, admitted  bool
}

type waiter struct {
	req   *request
	ready chan struct{}
	timer *time.Timer
}

type gate struct {
	mu       sync.Mutex
	cfg      config
	zone     *time.Location
	warning  string
	active   map[string]*request
	pending  map[string]*list.Element
	queue    list.List
	sequence uint64
	history  history
	counts   map[accountID]int
	hints    []bindingHint
}

func newGate() *gate {
	g := &gate{active: make(map[string]*request), pending: make(map[string]*list.Element), counts: make(map[accountID]int)}
	_ = g.configure(defaults())
	return g
}

func (g *gate) configure(c config) error {
	zone, err := c.location()
	if err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if g.zone == nil || g.cfg.Timezone != c.Timezone {
		g.resetDay(now, zone)
	}
	g.cfg, g.zone, g.warning = c, zone, ""
	g.hints = nil
	g.drain(now)
	return nil
}

// A failed registration can leave the host running without a limiter.
// Keep the last working limits and surface an invalid configuration.
func (g *gate) reload(raw []byte) {
	c, err := parseConfig(raw)
	if err == nil {
		err = g.configure(c)
	}
	if err != nil {
		g.mu.Lock()
		g.warning = err.Error()
		g.mu.Unlock()
	}
}

func (g *gate) available(key accountID) bool {
	return key == noAccount || g.cfg.PerAccount == 0 || g.counts[key] < g.cfg.PerAccount
}

// FIFO among eligible requests. A continuation pinned to a busy credential
// cannot consume a global slot while waiting or block a different credential.
func (g *gate) drain(now time.Time) {
	g.observe(now)
	for el := g.queue.Front(); el != nil; {
		next := el.Next()
		w := el.Value.(*waiter)
		if !now.Before(w.req.deadline) {
			g.finishWait(w, now, "timeout")
		} else if len(g.active) >= g.cfg.Max {
			break
		} else if g.available(w.req.account) {
			g.finishWait(w, now, "admitted")
		}
		el = next
	}
}

func (g *gate) finishWait(w *waiter, now time.Time, outcome string) {
	r := w.req
	el := g.pending[r.id]
	if el == nil || el.Value != w {
		return
	}
	g.observe(now)
	w.timer.Stop()
	g.queue.Remove(el)
	delete(g.pending, r.id)
	r.waited += max(0, now.Sub(r.waitingSince))
	r.waitingSince = time.Time{}
	if outcome == "admitted" {
		g.start(r, now)
	} else {
		if outcome == "canceled" {
			g.history.day.Canceled++
		} else {
			g.history.day.TimedOut++
		}
		g.history.record(r, now, outcome)
	}
	close(w.ready)
}

func (g *gate) start(r *request, now time.Time) {
	g.active[r.id] = r
	r.started = now
	if r.account != noAccount {
		g.use(r.account)
	}
	// With a per-account limit, the before-auth reservation may still have
	// to join the queue. Count admission only after the credential is known.
	if g.cfg.PerAccount == 0 || r.account != noAccount {
		g.confirm(r, now)
	}
	g.observe(now)
}

func (g *gate) confirm(r *request, now time.Time) {
	if !r.admitted {
		r.admitted = true
		g.history.day.Admitted++
	}
	if r.queued && !r.waitReported {
		r.waitReported = true
		g.history.day.WaitCount++
		g.history.day.WaitTotalMS += r.waited.Milliseconds()
		g.history.record(r, now, "admitted")
	}
}

func (g *gate) acquire(id, model, caller string) bool {
	return g.admit(id, model, caller, noAccount)
}

func (g *gate) admit(id, model, caller string, pinned accountID) bool {
	if id == "" {
		return false
	}
	g.mu.Lock()
	now := time.Now()
	g.drain(now)
	if g.active[id] != nil {
		g.mu.Unlock()
		return true
	}
	if el := g.pending[id]; el != nil {
		return g.await(el.Value.(*waiter))
	}
	g.sequence++
	r := &request{id: strings.Clone(id), number: g.sequence, model: model, caller: caller, account: pinned}
	if len(g.active) < g.cfg.Max && g.available(pinned) {
		g.start(r, now)
		g.mu.Unlock()
		return true
	}
	return g.enqueue(r, now)
}

// enqueue and await take ownership of the lock. Each blocked request uses
// one timer. Waiting for the global and credential limits shares one budget.
func (g *gate) enqueue(r *request, now time.Time) bool {
	if !r.queued {
		r.budget = g.cfg.Wait
	}
	remaining := r.budget - r.waited
	if remaining <= 0 || g.queue.Len() >= g.cfg.Queue {
		if r.queued && remaining <= 0 {
			g.history.day.TimedOut++
			g.history.record(r, now, "timeout")
		} else {
			g.history.day.Full++
			g.history.record(r, now, "full")
		}
		g.mu.Unlock()
		return false
	}
	if !r.queued {
		g.history.day.Queued++
		r.queued = true
	}
	r.waitingSince = now
	r.deadline = now.Add(remaining)
	w := &waiter{req: r, ready: make(chan struct{})}
	// Restore the initial order if an already-queued turn learns its
	// credential after passing the global gate.
	el := g.queue.Back()
	for el != nil && el.Value.(*waiter).req.number > r.number {
		el = el.Prev()
	}
	if el == nil {
		g.pending[r.id] = g.queue.PushFront(w)
	} else {
		g.pending[r.id] = g.queue.InsertAfter(w, el)
	}
	g.observe(now)
	w.timer = time.AfterFunc(time.Until(r.deadline), func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.finishWait(w, time.Now(), "timeout")
	})
	return g.await(w)
}

func (g *gate) await(w *waiter) bool {
	g.mu.Unlock()
	<-w.ready
	g.mu.Lock()
	ok := g.active[w.req.id] == w.req
	g.mu.Unlock()
	return ok
}

func (g *gate) complete(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.observe(now)
	if el := g.pending[id]; el != nil {
		g.finishWait(el.Value.(*waiter), now, "canceled")
	}
	if r := g.active[id]; r != nil {
		g.release(r.account)
		delete(g.active, id)
		if len(g.active) == 0 {
			g.hints = nil
		}
	}
	g.drain(now)
}
