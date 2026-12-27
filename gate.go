package main

import (
	"container/heap"
	"container/list"
	"strings"
	"sync"
	"sync/atomic"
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
	req         *request
	ready       chan struct{}
	timer       *time.Timer
	deadlineIdx int
	acctEl      *list.Element
}

type deadlineHeap []*waiter

func (h deadlineHeap) Len() int { return len(h) }
func (h deadlineHeap) Less(i, j int) bool {
	di, dj := h[i].req.deadline, h[j].req.deadline
	if !di.Equal(dj) {
		return di.Before(dj)
	}
	return h[i].req.number < h[j].req.number
}
func (h deadlineHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].deadlineIdx = i
	h[j].deadlineIdx = j
}
func (h *deadlineHeap) Push(x any) {
	w := x.(*waiter)
	w.deadlineIdx = len(*h)
	*h = append(*h, w)
}
func (h *deadlineHeap) Pop() any {
	old := *h
	n := len(old)
	w := old[n-1]
	old[n-1] = nil
	w.deadlineIdx = -1
	*h = old[:n-1]
	return w
}

type accountQueue struct {
	key      accountID
	queue    list.List
	readyIdx int
}

func (aq *accountQueue) frontNumber() uint64 {
	return aq.queue.Front().Value.(*waiter).req.number
}

type readyHeap []*accountQueue

func (h readyHeap) Len() int           { return len(h) }
func (h readyHeap) Less(i, j int) bool { return h[i].frontNumber() < h[j].frontNumber() }
func (h readyHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].readyIdx = i
	h[j].readyIdx = j
}
func (h *readyHeap) Push(x any) {
	aq := x.(*accountQueue)
	aq.readyIdx = len(*h)
	*h = append(*h, aq)
}
func (h *readyHeap) Pop() any {
	old := *h
	n := len(old)
	aq := old[n-1]
	old[n-1] = nil
	aq.readyIdx = -1
	*h = old[:n-1]
	return aq
}

type gate struct {
	mu             sync.Mutex
	cfg            config
	zone           *time.Location
	warning        string
	active         map[string]*request
	pending        map[string]*list.Element
	queue          list.List
	deadlines      deadlineHeap
	byAccount      map[accountID]*accountQueue
	ready          readyHeap
	sequence       uint64
	history        history
	counts         map[accountID]int
	hints          []bindingHint
	hintLoads      map[accountID]int
	advisorEnabled atomic.Bool
}

func newGate() *gate {
	g := &gate{
		active:    make(map[string]*request),
		pending:   make(map[string]*list.Element),
		byAccount: make(map[accountID]*accountQueue),
		counts:    make(map[accountID]int),
		hintLoads: make(map[accountID]int),
	}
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
	g.advisorEnabled.Store(c.PerAccount > 0 && c.PerAccount < c.Max)
	g.hints = nil
	clear(g.hintLoads)
	for _, aq := range g.ready {
		aq.readyIdx = -1
	}
	g.ready = g.ready[:0]
	for key, aq := range g.byAccount {
		if aq.queue.Len() > 0 && g.available(key) {
			aq.readyIdx = len(g.ready)
			g.ready = append(g.ready, aq)
		}
	}
	heap.Init(&g.ready)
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

func (g *gate) syncAccountReady(key accountID) {
	aq := g.byAccount[key]
	if aq == nil {
		return
	}
	if aq.queue.Len() > 0 && g.available(key) {
		if aq.readyIdx >= 0 {
			heap.Fix(&g.ready, aq.readyIdx)
		} else {
			heap.Push(&g.ready, aq)
		}
	} else if aq.readyIdx >= 0 {
		heap.Remove(&g.ready, aq.readyIdx)
	}
}

// FIFO among eligible requests. A continuation pinned to a busy credential
// cannot consume a global slot while waiting or block a different credential.
func (g *gate) drain(now time.Time) {
	g.observe(now)
	for len(g.deadlines) > 0 && !now.Before(g.deadlines[0].req.deadline) {
		g.finishWait(g.deadlines[0], now, "timeout")
	}
	for len(g.active) < g.cfg.Max && len(g.ready) > 0 {
		w := g.ready[0].queue.Front().Value.(*waiter)
		g.finishWait(w, now, "admitted")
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
	if w.deadlineIdx >= 0 {
		heap.Remove(&g.deadlines, w.deadlineIdx)
	}
	if aq := g.byAccount[r.account]; aq != nil && w.acctEl != nil {
		aq.queue.Remove(w.acctEl)
		w.acctEl = nil
		g.syncAccountReady(r.account)
		if aq.queue.Len() == 0 {
			delete(g.byAccount, r.account)
		}
	}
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
	w := &waiter{req: r, ready: make(chan struct{}), deadlineIdx: -1}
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
	aq := g.byAccount[r.account]
	if aq == nil {
		aq = &accountQueue{key: r.account, readyIdx: -1}
		g.byAccount[r.account] = aq
	}
	ael := aq.queue.Back()
	for ael != nil && ael.Value.(*waiter).req.number > r.number {
		ael = ael.Prev()
	}
	if ael == nil {
		w.acctEl = aq.queue.PushFront(w)
	} else {
		w.acctEl = aq.queue.InsertAfter(w, ael)
	}
	heap.Push(&g.deadlines, w)
	g.syncAccountReady(r.account)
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
			clear(g.hintLoads)
		}
	}
	g.drain(now)
}
