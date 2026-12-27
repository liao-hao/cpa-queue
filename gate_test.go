package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func configured(t *testing.T, max, queue int, wait time.Duration) *gate {
	t.Helper()
	g := newGate()
	if err := g.configure(config{Max: max, Queue: queue, Wait: wait, Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	return g
}
func enqueue(g *gate, id string) chan bool {
	ch := make(chan bool, 1)
	go func() { ch <- g.acquire(id, "model", "") }()
	synctest.Wait()
	return ch
}

func TestFIFOAndCounters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 1, 2, 5*time.Second)
		if g.acquire("", "", "") || !g.acquire("a", "a", "") || !g.acquire("a", "a", "") {
			t.Fatal("admission or duplicate")
		}
		b := enqueue(g, "b")
		duplicateB := enqueue(g, "b")
		c := enqueue(g, "c")
		if g.acquire("over", "", "") {
			t.Fatal("queue overflow")
		}
		s := g.snapshot()
		if s.Daily.Full != 1 || len(s.Active) != 1 || len(s.Queue) != 2 || s.Queue[0].Number != 2 {
			t.Fatalf("bad snapshot: %+v", s)
		}
		time.Sleep(250 * time.Millisecond)
		g.complete("a")
		g.complete("a")
		synctest.Wait()
		if !<-b || !<-duplicateB || len(c) > 0 {
			t.Fatal("FIFO or duplicate release")
		}
		g.complete("b")
		if !<-c {
			t.Fatal("second waiter rejected")
		}
		cancel := enqueue(g, "canceled")
		g.complete("canceled")
		if <-cancel {
			t.Fatal("cancellation lost")
		}
		if g.acquire("timeout", "", "") {
			t.Fatal("wait did not expire")
		}
		g.complete("c")
		s = g.snapshot()
		d := s.Daily
		if d.Admitted != 3 || d.Peak != 1 || d.Queued != 4 || d.WaitCount != 2 || d.WaitTotalMS != 500 || d.TimedOut != 1 || d.Canceled != 1 || d.Full != 1 {
			t.Fatalf("bad totals: %+v", d)
		}
		if len(s.Recent) != 5 || s.Recent[0].Outcome != "timeout" || s.Recent[0].WaitMS != 5000 || len(s.Active)+len(s.Queue) != 0 {
			t.Fatal("event log or leaked state")
		}
	})
}
func TestWaitDeadlineAndHotReload(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 1, 3, 5*time.Second)
		g.acquire("a", "", "")
		b := enqueue(g, "b")
		g.reload([]byte("max_concurrency: 1\nwait_timeout: 100ms"))
		c := enqueue(g, "c")
		time.Sleep(100 * time.Millisecond)
		synctest.Wait()
		if len(c) == 0 || <-c || len(b) > 0 {
			t.Fatal("new waiter deadline ignored")
		}
		g.reload([]byte("max_concurrency: 2\nwait_timeout: 0s"))
		if !<-b || g.acquire("full", "", "") {
			t.Fatal("raise limit or immediate rejection")
		}
		g.reload([]byte("max_concurrency: 1\nmax_queue: 0"))
		g.complete("a")
		if g.acquire("d", "", "") {
			t.Fatal("reduction interrupted admitted request")
		}
		g.complete("b")
		if !g.acquire("d", "", "") {
			t.Fatal("capacity did not recover")
		}
		s := g.snapshot()
		if s.Daily.Peak != 2 || s.Daily.Full != 2 || s.Daily.TimedOut != 1 {
			t.Fatal("reload lost counts")
		}
	})
}
func TestDrainExpiresTailAtCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 1, 2, 5*time.Second)
		g.acquire("active", "", "")
		head := enqueue(g, "head")
		g.reload([]byte("max_concurrency: 1\nmax_queue: 2\nwait_timeout: 100ms"))
		tail := enqueue(g, "tail")
		// Simulate a timer callback that has yet to run at the deadline.
		g.pending["tail"].Value.(*waiter).timer.Stop()
		time.Sleep(100 * time.Millisecond)
		g.mu.Lock()
		g.drain(time.Now())
		g.mu.Unlock()
		synctest.Wait()
		if len(tail) != 1 || <-tail || len(head) != 0 || g.queue.Len() != 1 || g.history.day.TimedOut != 1 {
			t.Fatal("expired tail still occupies queue capacity")
		}
		g.complete("active")
		if !<-head {
			t.Fatal("live head was dropped")
		}
	})
}

func TestNoSlotAfterDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 1, 1, time.Second)
		g.acquire("a", "", "")
		ch := enqueue(g, "b")
		time.Sleep(time.Second)
		g.complete("a")
		if <-ch || g.snapshot().Daily.TimedOut != 1 {
			t.Fatal("late request admitted")
		}
	})
}
func TestHistoryIsBoundedAndLazy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 1, 0, 0)
		g.acquire("a", "", "")
		for i := 0; i < 120; i++ {
			g.acquire(fmt.Sprint(i), "", "")
		}
		time.Sleep(31 * time.Minute)
		g.complete("a")
		s := g.snapshot()
		if len(s.Series) != buckets || len(s.Recent) != eventCap || s.Recent[0].Number != 121 || s.Recent[eventCap-1].Number != 72 {
			t.Fatal("ring bounds")
		}
		for i, p := range s.Series {
			if p[1] != 1 || p[2] != 0 || i > 0 && p[0]-s.Series[i-1][0] != 5000 {
				t.Fatalf("gap at %d: %v", i, p)
			}
		}
		time.Sleep(24 * time.Hour)
		next := g.snapshot()
		if next.Daily.Date == s.Daily.Date || next.Daily.Full != 0 || next.Series[buckets-1][1] != 0 {
			t.Fatalf("daily rollover failed: %+v", next.Daily)
		}
	})
}
func TestMidnightIncludesStillRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 2, 3, time.Second)
		g.reload([]byte("timezone: Asia/Shanghai"))
		g.acquire("old", "", "")
		time.Sleep(time.Until(g.history.midnight))
		g.complete("old")
		s := g.snapshot()
		if s.Daily.Peak != 1 || s.Daily.Admitted != 0 {
			t.Fatal("midnight occupancy")
		}
	})
}
func TestReloadValidation(t *testing.T) {
	g := newGate()
	g.reload([]byte("max_concurrency: 9\nmax_queue: 0\nwait_timeout: 1s"))
	for _, invalid := range []string{"max_queue: -2", "max_concurrency: 0", "wait_timeout: 35s", "timezone: No/SuchZone", "wait_timeout: -1s", "wait_timeout: 9us", "caller_aliases: {bad: test}", "max_queue: nope", "caller_aliases: {abcdefabcdef: 'sk-redacted'}"} {
		g.reload([]byte(invalid))
		s := g.snapshot()
		if s.Warning == "" || s.Limit != 9 || s.QueueLimit != 0 {
			t.Fatalf("invalid input changed limits: %s", invalid)
		}
	}
	g.reload(nil)
	if s := g.snapshot(); s.Warning != "" || s.Limit != 10 || s.TimeoutMS != 5000 || s.QueueLimit != 10 {
		t.Fatal("default config")
	}
}
func TestTimezoneAndAliasBoundaries(t *testing.T) {
	c := defaults()
	for _, zone := range []string{"Local", "local", "LOCAL", "LoCaL"} {
		c.Timezone = zone
		if _, err := c.location(); err == nil {
			t.Fatal("accepted local timezone")
		}
	}
	c.Timezone = "UTC"
	for _, label := range []string{"task-1", "helpdesk-ops@example.com", "risk-v1", "task-123456", "sk-short"} {
		c.Aliases = map[string]string{"abcdefabcdef": label}
		if _, err := c.location(); err != nil || modelLabel(label) != label {
			t.Fatalf("ordinary name rejected: %s", label)
		}
	}
	for _, label := range []string{"sk-redacted", "team:SK-a_b-12", "组sk-123456"} {
		c.Aliases = map[string]string{"abcdefabcdef": label}
		if _, err := c.location(); err == nil || modelLabel(label) != "—" {
			t.Fatal("sensitive name accepted")
		}
	}
}

func TestPrivateSnapshots(t *testing.T) {
	g := newGate()
	scope := strings.Repeat("ab", 32)
	if callerCode("secret") != "" || callerCode(scope) != scope[:12] || modelLabel("<b>raw</b>") != "—" || modelLabel("sk-redacted") != "—" {
		t.Fatal("unsafe request fields")
	}
	g.reload([]byte("caller_aliases: {abababababab: 'demo'}"))
	g.acquire("secret-request-id", modelLabel("model-v1"), callerCode(scope))
	page, err := g.serve("GET", resourcePath, nil)
	if err != nil || page.StatusCode != 200 || !strings.Contains(page.Headers.Get("Content-Security-Policy"), "sha256-") {
		t.Fatal("public shell")
	}
	status, err := g.serve("GET", statusPath, nil)
	if err != nil || status.StatusCode != 200 || !json.Valid(status.Body) {
		t.Fatal("invalid status")
	}
	if strings.Contains(string(status.Body), "secret-request-id") || strings.Contains(string(status.Body), scope) || !strings.Contains(string(status.Body), "demo") || strings.Contains(string(page.Body), "abababababab") {
		t.Fatal("unexpected contents")
	}
	for _, path := range []string{resourcePath + "/status", "/v0/resource/plugins/cpa-queue/status", "/status"} {
		if r, _ := g.serve("GET", path, nil); r.StatusCode != 404 {
			t.Fatal("public data alias")
		}
	}
}
func TestConcurrent(t *testing.T) {
	g := configured(t, 10, 400, 5*time.Second)
	var n atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 400; i++ {
		wg.Go(func() {
			id := fmt.Sprint(i)
			if !g.acquire(id, "test", "") {
				t.Errorf("lost request %s", id)
				return
			}
			if n.Add(1) > 10 {
				t.Error("oversubscribed")
			}
			if i%9 == 0 {
				g.snapshot()
			}
			n.Add(-1)
			g.complete(id)
		})
	}
	wg.Wait()
	s := g.snapshot()
	if len(s.Active)+len(s.Queue) != 0 || s.Daily.Admitted != 400 || s.Daily.Peak > 10 {
		t.Fatalf("concurrency accounting: %+v", s.Daily)
	}
}
func BenchmarkAdmit(b *testing.B) {
	g := newGate()
	for b.Loop() {
		g.acquire("one", "model", "")
		g.complete("one")
	}
}

func assertGateClean(t *testing.T, g *gate) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.active) != 0 || len(g.pending) != 0 || g.queue.Len() != 0 ||
		len(g.deadlines) != 0 || len(g.byAccount) != 0 || len(g.ready) != 0 ||
		len(g.counts) != 0 || len(g.hints) != 0 || len(g.hintLoads) != 0 {
		t.Fatalf("leaked gate state: active=%d pending=%d queue=%d deadlines=%d byAccount=%d ready=%d counts=%d hints=%d hintLoads=%d",
			len(g.active), len(g.pending), g.queue.Len(),
			len(g.deadlines), len(g.byAccount), len(g.ready),
			len(g.counts), len(g.hints), len(g.hintLoads))
	}
}

func TestDrainCrossAccountFIFOAndRequeue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 2, 1, 10, 5*time.Second)
		acctA, acctB, acctC := authKey("A"), authKey("B"), authKey("C")

		// Fill both global slots: activeA holds A, activeUnbound is unpinned (number 2).
		if !g.admit("activeA", "m", "", acctA) {
			t.Fatal("admit activeA")
		}
		if !g.acquire("activeUnbound", "m", "") {
			t.Fatal("acquire activeUnbound")
		}

		// Queue waiters in order: wB (3, B), wC (4, C), wA2 (5, A).
		// Global slots are full so none can start yet.
		wB := make(chan bool, 1)
		go func() { wB <- g.admit("wB", "m", "", acctB) }()
		synctest.Wait()

		wC := make(chan bool, 1)
		go func() { wC <- g.admit("wC", "m", "", acctC) }()
		synctest.Wait()

		wA2 := make(chan bool, 1)
		go func() { wA2 <- g.admit("wA2", "m", "", acctA) }()
		synctest.Wait()

		// Requeue activeUnbound (number 2) onto saturated acctA via selectAccount.
		// This frees a global slot (which admits wB, number 3) and places
		// activeUnbound ahead of wA2 (number 5) in acctA's queue.
		requeuedA := make(chan bool, 1)
		go func() { requeuedA <- g.selectAccount("activeUnbound", acctA) }()
		synctest.Wait()

		if len(wB) == 0 || !<-wB {
			t.Fatal("expected wB to take freed global slot in FIFO order")
		}
		if len(wC) != 0 || len(requeuedA) != 0 || len(wA2) != 0 {
			t.Fatal("unexpected premature admission")
		}

		// Completing activeA frees both a global slot and acctA.
		// requeuedA (number 2) must be admitted ahead of wC (number 4) and wA2 (number 5).
		g.complete("activeA")
		synctest.Wait()
		if len(requeuedA) == 0 || !<-requeuedA {
			t.Fatal("requeued older request was not admitted ahead of newer waiters")
		}
		if len(wC) != 0 || len(wA2) != 0 {
			t.Fatal("extra waiter admitted while at global max")
		}

		// Completing wB frees a global slot; acctA is still full, so wC (number 4) starts.
		g.complete("wB")
		synctest.Wait()
		if len(wC) == 0 || !<-wC {
			t.Fatal("expected wC to start when acctA is full")
		}

		// Completing activeUnbound frees acctA and a global slot; wA2 starts.
		g.complete("activeUnbound")
		synctest.Wait()
		if len(wA2) == 0 || !<-wA2 {
			t.Fatal("expected wA2 to start")
		}

		g.complete("wC")
		g.complete("wA2")
		assertGateClean(t, g)
	})
}

func TestDrainOutOfOrderDeadlinesAtCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := configured(t, 1, 5, 5*time.Second)
		if !g.acquire("active", "m", "") {
			t.Fatal("admit active")
		}
		wLong := enqueue(g, "long") // deadline +5s

		g.reload([]byte("max_concurrency: 1\nmax_queue: 5\nwait_timeout: 200ms"))
		wMed := enqueue(g, "med") // deadline +200ms

		g.reload([]byte("max_concurrency: 1\nmax_queue: 5\nwait_timeout: 100ms"))
		wShort1 := enqueue(g, "short1") // deadline +100ms
		wShort2 := enqueue(g, "short2") // deadline +100ms (same deadline, higher number)

		// Stop timers to force drain() to evict out-of-order deadlines at capacity.
		g.mu.Lock()
		for _, id := range []string{"med", "short1", "short2"} {
			g.pending[id].Value.(*waiter).timer.Stop()
		}
		g.mu.Unlock()

		time.Sleep(150 * time.Millisecond)
		g.mu.Lock()
		g.drain(time.Now())
		g.mu.Unlock()
		synctest.Wait()

		if len(wShort1) != 1 || <-wShort1 || len(wShort2) != 1 || <-wShort2 {
			t.Fatal("expected both short waiters to expire at capacity")
		}
		if len(wLong) != 0 || len(wMed) != 0 || g.queue.Len() != 2 {
			t.Fatal("live waiters were evicted early")
		}

		time.Sleep(50 * time.Millisecond)
		g.mu.Lock()
		g.drain(time.Now())
		g.mu.Unlock()
		synctest.Wait()

		if len(wMed) != 1 || <-wMed || len(wLong) != 0 || g.queue.Len() != 1 {
			t.Fatal("expected med waiter to expire while long stays queued")
		}

		g.complete("active")
		synctest.Wait()
		if !<-wLong {
			t.Fatal("expected long waiter to be admitted")
		}
		g.complete("long")
		assertGateClean(t, g)
	})
}

func TestHotReloadPerAccountRebuildsReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 5, 1, 5, 5*time.Second)
		acctA, acctB := authKey("A"), authKey("B")
		if !g.admit("a1", "m", "", acctA) || !g.admit("b1", "m", "", acctB) {
			t.Fatal("initial admit")
		}
		wA := make(chan bool, 1)
		go func() { wA <- g.admit("a2", "m", "", acctA) }()
		synctest.Wait()
		wB := make(chan bool, 1)
		go func() { wB <- g.admit("b2", "m", "", acctB) }()
		synctest.Wait()

		// Raise PerAccount to 2 with Max=3: only 1 global slot is free, so wA (earlier) starts.
		g.reload([]byte("max_concurrency: 3\nmax_account_concurrency: 2\nmax_queue: 5\nwait_timeout: 5s"))
		synctest.Wait()
		if len(wA) == 0 || !<-wA || len(wB) != 0 {
			t.Fatal("expected wA to be admitted first on PerAccount increase")
		}

		// Disable PerAccount and raise Max: wB starts.
		g.reload([]byte("max_concurrency: 4\nmax_account_concurrency: 0\nmax_queue: 5\nwait_timeout: 5s"))
		synctest.Wait()
		if len(wB) == 0 || !<-wB {
			t.Fatal("expected wB to be admitted when PerAccount disabled")
		}

		for _, id := range []string{"a1", "b1", "a2", "b2"} {
			g.complete(id)
		}
		assertGateClean(t, g)
	})
}

func setupQueuedWaiters(b *testing.B, queued int, maxConc, perAcct, maxQueue int) (*gate, func()) {
	b.Helper()
	g := newGate()
	if err := g.configure(config{
		Max:        maxConc,
		PerAccount: perAcct,
		Queue:      maxQueue,
		Wait:       30 * time.Second,
		Timezone:   "UTC",
	}); err != nil {
		b.Fatal(err)
	}
	acctA := authKey("saturated-A")
	for i := 0; i < perAcct; i++ {
		if !g.admit(fmt.Sprintf("hold-%d", i), "m", "", acctA) {
			b.Fatal("setup active")
		}
	}
	var wg sync.WaitGroup
	ready := make(chan struct{}, queued)
	for i := 0; i < queued; i++ {
		id := fmt.Sprintf("wait-%d", i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			ready <- struct{}{}
			g.admit(id, "m", "", acctA)
		}()
	}
	for i := 0; i < queued; i++ {
		<-ready
	}
	for {
		g.mu.Lock()
		n := g.queue.Len()
		g.mu.Unlock()
		if n == queued {
			break
		}
		time.Sleep(time.Millisecond)
	}
	cleanup := func() {
		for i := 0; i < queued; i++ {
			g.complete(fmt.Sprintf("wait-%d", i))
		}
		wg.Wait()
		for i := 0; i < perAcct; i++ {
			g.complete(fmt.Sprintf("hold-%d", i))
		}
	}
	return g, cleanup
}

func BenchmarkDrainUnrelatedAccountCycle(b *testing.B) {
	acctB := authKey("unrelated-B")
	for _, queued := range []int{10, 100, 500, 1000} {
		b.Run(fmt.Sprintf("waiters=%d", queued), func(b *testing.B) {
			g, cleanup := setupQueuedWaiters(b, queued, 10, 1, queued)
			defer cleanup()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				g.admit("fast", "m", "", acctB)
				g.complete("fast")
			}
			b.StopTimer()
		})
	}
}

func BenchmarkDrainOverflowAdmit(b *testing.B) {
	acctA := authKey("saturated-A")
	for _, queued := range []int{10, 100, 500, 1000} {
		b.Run(fmt.Sprintf("waiters=%d", queued), func(b *testing.B) {
			g, cleanup := setupQueuedWaiters(b, queued, 1, 1, queued)
			defer cleanup()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				g.admit("overflow", "m", "", acctA)
			}
			b.StopTimer()
		})
	}
}
