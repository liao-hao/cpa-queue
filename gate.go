package main

import (
	"container/list"
	"sync"
	"time"
)

// IDs are used only to correlate callbacks. Public snapshots use a sequence number.
type request struct {
	id, model, caller          string
	number                     uint64
	arrived, deadline, started time.Time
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
}

func newGate() *gate {
	g := &gate{active: make(map[string]*request), pending: make(map[string]*list.Element)}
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
	if g.zone == nil || g.cfg.Timezone != c.Timezone {
		g.history.resetDay(time.Now(), zone, len(g.active))
	}
	g.cfg, g.zone, g.warning = c, zone, ""
	g.drain(time.Now())
	return nil
}

// The host may continue serving traffic without a plugin if registration fails.
// Keep the last working limits (defaults on first load) and surface the error.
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

// All calls to drain and finishWait hold mu. Expired requests never take a slot.
func (g *gate) drain(now time.Time) {
	g.observe(now)
	for g.queue.Len() > 0 {
		w := g.queue.Front().Value.(*waiter)
		if !now.Before(w.req.deadline) {
			g.finishWait(w, now, "timeout")
		} else if len(g.active) < g.cfg.Max {
			g.finishWait(w, now, "admitted")
		} else {
			break
		}
	}
}

func (g *gate) finishWait(w *waiter, now time.Time, outcome string) {
	req := w.req
	el := g.pending[req.id]
	if el == nil || el.Value != w {
		return
	}
	g.observe(now)
	w.timer.Stop()
	g.queue.Remove(el)
	delete(g.pending, req.id)
	switch outcome {
	case "admitted":
		g.start(req, now)
		g.history.day.WaitCount++
		g.history.day.WaitTotalMS += now.Sub(req.arrived).Milliseconds()
	case "timeout":
		g.history.day.TimedOut++
	case "canceled":
		g.history.day.Canceled++
	}
	g.history.record(req, now, outcome)
	close(w.ready)
}

func (g *gate) start(req *request, now time.Time) {
	req.started = now
	g.active[req.id] = req
	g.history.day.Admitted++
	g.observe(now)
}

func (g *gate) acquire(id, model, caller string) bool {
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
	req := &request{id: id, number: g.sequence, model: model, caller: caller, arrived: now}
	if len(g.active) < g.cfg.Max {
		g.start(req, now)
		g.mu.Unlock()
		return true
	}
	if g.cfg.Wait == 0 || g.queue.Len() >= g.cfg.Queue {
		g.history.day.Full++
		g.history.record(req, now, "full")
		g.mu.Unlock()
		return false
	}
	req.deadline = now.Add(g.cfg.Wait)
	w := &waiter{req: req, ready: make(chan struct{})}
	g.pending[id] = g.queue.PushBack(w)
	g.history.day.Queued++
	g.observe(now)
	w.timer = time.AfterFunc(time.Until(req.deadline), func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.finishWait(w, time.Now(), "timeout")
	})
	return g.await(w)
}

// await takes ownership of the lock and returns without it.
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
	delete(g.active, id)
	g.drain(now)
}
