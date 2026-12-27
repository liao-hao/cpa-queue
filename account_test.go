package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

func withAccountLimit(t *testing.T, max, account, q int, wait time.Duration) *gate {
	t.Helper()
	g := newGate()
	if err := g.configure(config{Max: max, PerAccount: account, Queue: q, Wait: wait, Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	return g
}

func trySelected(g *gate, id, acct string) bool {
	return g.selectAccount(id, authKey(acct))
}

func TestQueuedDoesNotBlockOtherCredential(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 20, 10, 10, 15*time.Second)
		for i := 0; i < 10; i++ {
			id := fmt.Sprintf("a%d", i)
			if !g.acquire(id, "m", "") || !trySelected(g, id, "A") {
				t.Fatal("acquire")
			}
		}
		var wait [10]chan bool
		for i := 0; i < 10; i++ {
			id := fmt.Sprintf("wait%d", i)
			if !g.acquire(id, "m", "") {
				t.Fatal("global")
			}
			wait[i] = make(chan bool, 1)
			go func() { wait[i] <- trySelected(g, id, "A") }()
			synctest.Wait()
		}
		if len(g.active) != 10 || g.queue.Len() != 10 {
			t.Fatal("seats")
		}
		for i := 0; i < 10; i++ {
			id := fmt.Sprintf("b%d", i)
			if !g.acquire(id, "m", "") || !trySelected(g, id, "B") {
				t.Fatal("blocked B")
			}
		}
		if g.acquire("overflow", "m", "") {
			t.Fatal("overflow")
		}
		g.complete("wait6")
		synctest.Wait()
		if <-wait[6] {
			t.Fatal("canceled waiter admitted")
		}
		g.complete("b0")
		synctest.Wait()
		if g.queue.Len() != 9 {
			t.Fatal("wrong credential woken")
		}
		g.complete("a3")
		synctest.Wait()
		if len(wait[0]) == 0 || !<-wait[0] {
			t.Fatal("not first eligible")
		}
		time.Sleep(15 * time.Second)
		synctest.Wait()
		if len(g.active) != 19 || g.queue.Len() != 0 {
			t.Fatal("timeout leak")
		}
	})
}

func TestFailoverNoDoubleHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 20, 10, 10, 15*time.Second)
		for i := 0; i < 10; i++ {
			id := fmt.Sprintf("a%d", i)
			if !g.admit(id, "m", "", authKey("A")) {
				t.Fatal("pin")
			}
		}
		ready := make(chan bool, 1)
		go func() { ready <- g.admit("pending", "m", "", authKey("A")) }()
		synctest.Wait()
		if len(ready) > 0 {
			t.Fatal("slot overrun")
		}
		if !trySelected(g, "a2", "B") || !trySelected(g, "a2", "B") {
			t.Fatal("retry")
		}
		synctest.Wait()
		if len(ready) == 0 || !<-ready || g.available(authKey("A")) || len(g.active) != 11 || !g.available(authKey("B")) {
			t.Fatal("lease")
		}
		g.complete("a2")
		g.complete("a2")
		if len(g.active) != 10 || g.queue.Len() != 0 {
			t.Fatal("duplicate release")
		}
	})
}

func TestBoundedConcurrentSelection(t *testing.T) {
	g := withAccountLimit(t, 20, 10, 10, 2*time.Second)
	var wg sync.WaitGroup
	for i := 0; i < 300; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("x%d", i)
			if !g.acquire(id, "m", "") {
				return
			}
			defer g.complete(id)
			g.advise(twoCandidates())
			if !trySelected(g, id, []string{"A", "B"}[i%2]) {
				return
			}
			g.mu.Lock()
			defer g.mu.Unlock()
			counts := map[accountID]int{}
			for _, r := range g.active {
				counts[r.account]++
			}
			if len(g.active) > 20 || g.queue.Len() > 10 || counts[authKey("A")] > 10 || counts[authKey("B")] > 10 {
				t.Error("cap exceeded")
			}
		}()
	}
	wg.Wait()
	if len(g.active)+len(g.pending)+len(g.hints)+len(g.counts) != 0 || g.queue.Len() != 0 {
		t.Fatal("leak")
	}
}

func twoCandidates() []pluginapi.SchedulerAuthCandidate {
	return []pluginapi.SchedulerAuthCandidate{{ID: "A", Provider: "codex", Priority: 9}, {ID: "B", Provider: "codex", Priority: 5}}
}

func TestAdvisorRetryConsumesHint(t *testing.T) {
	g := withAccountLimit(t, 3, 1, 1, time.Second)
	if !g.admit("retry", "m", "", authKey("A")) {
		t.Fatal("setup")
	}
	// No unbound requests remain, but CPA can still replace this binding.
	if got := g.advise(twoCandidates()); !got.Handled || got.AuthID != "B" || len(g.hints) != 1 {
		t.Fatalf("retry advice: %+v", got)
	}
	if !trySelected(g, "retry", "B") || len(g.hints) != 0 || len(g.active) != 1 ||
		g.counts[authKey("A")] != 0 || g.counts[authKey("B")] != 1 {
		t.Fatal("retry left a hint or held the wrong credential")
	}
}

func TestAdvisorOnlyTrimsWhenWriting(t *testing.T) {
	g := withAccountLimit(t, 3, 1, 1, time.Second)
	g.acquire("one", "m", "")
	now := time.Now()
	g.hints = []bindingHint{{authKey("A"), now.Add(-time.Second)}, {authKey("B"), now.Add(time.Minute)}}
	before := slices.Clone(g.hints)
	mixed := twoCandidates()
	mixed[1].Provider = "other"
	tied := twoCandidates()
	tied[1].ID, tied[1].Priority = "C", tied[0].Priority
	for _, candidates := range [][]pluginapi.SchedulerAuthCandidate{mixed, tied} {
		if g.advise(candidates).Handled || !slices.Equal(g.hints, before) {
			t.Fatal("pass changed pending hints")
		}
	}
	if g.advise(twoCandidates()).Handled || len(g.hints) != 1 || g.hints[0].key != authKey("A") {
		t.Fatal("expected only the new top-tier hint")
	}
	g.complete("one")
	g.hints = before
	if g.advise(twoCandidates()).Handled || g.hints != nil {
		t.Fatal("idle gate retained hints")
	}
}

func TestNativeRoutingAndBurst(t *testing.T) {
	g := withAccountLimit(t, 20, 10, 10, 15*time.Second)
	// Simulate a burst where every binding is proposed before the first
	// after-auth callback. CPA chooses A whenever it receives no advice.
	for i := 0; i < 20; i++ {
		if !g.acquire(fmt.Sprint(i), "m", "") {
			t.Fatal("admit")
		}
		resp := g.advise(twoCandidates())
		if (i < 10 && resp.Handled) || (i >= 10 && (!resp.Handled || resp.AuthID != "B")) {
			t.Fatalf("unexpected decision %d %+v", i, resp)
		}
	}
	for i := 19; i >= 0; i-- {
		if !trySelected(g, fmt.Sprint(i), []string{"A", "B"}[i/10]) {
			t.Fatal("reservation failed")
		}
	}
	if len(g.hints) != 0 || g.counts[authKey("A")] != 10 || g.counts[authKey("B")] != 10 {
		t.Fatal("incorrect account totals")
	}
	for i := 0; i < 20; i++ {
		g.complete(fmt.Sprint(i))
	}
	if len(g.hints)+len(g.counts) != 0 {
		t.Fatal("stale hints")
	}
}

func TestAdvisorAvoidsFullTierAndRespectsNativeWeights(t *testing.T) {
	for _, priorities := range [][3]int{{9, 5, 5}, {9, 9, 9}} {
		t.Run(fmt.Sprint(priorities), func(t *testing.T) {
			g := withAccountLimit(t, 8, 2, 2, time.Second)
			candidates := []pluginapi.SchedulerAuthCandidate{
				{Provider: "codex", ID: "D", Priority: 1},
				{Provider: "codex", ID: "B", Priority: priorities[1]},
				{Provider: "codex", ID: "A", Priority: priorities[0]},
				{Provider: "codex", ID: "C", Priority: priorities[2]},
			}
			if !g.admit("a1", "m", "", authKey("A")) || !g.acquire("a2", "m", "") {
				t.Fatal("setup")
			}
			if g.advise(candidates).Handled {
				t.Fatal("a non-full top tier must retain native weighting")
			}
			if !trySelected(g, "a2", "A") || !g.admit("b", "m", "", authKey("B")) {
				t.Fatal("setup")
			}
			// A is full, B has one request and C is idle. Delay all
			// after-auth callbacks to exercise speculative binding hints.
			picks := make(map[string]int)
			for i := 0; i < 4; i++ {
				if !g.acquire(fmt.Sprint(i), "m", "") {
					t.Fatal("global admission")
				}
				got := g.advise(candidates)
				if !got.Handled || (i == 0 && got.AuthID != "C") || (i == 3 && got.AuthID != "D") {
					t.Fatalf("choice %d: %+v", i, got)
				}
				picks[got.AuthID]++
			}
			if picks["B"] != 1 || picks["C"] != 2 || picks["D"] != 1 {
				t.Fatalf("wrong distribution: %v", picks)
			}
			if !g.acquire("last", "m", "") || g.advise(candidates[1:]).Handled {
				t.Fatal("all candidates full: leave selection to CPA and enforce the queue")
			}
		})
	}
}

func TestAdvisorDoesNotForceIneligibleAccounts(t *testing.T) {
	g := withAccountLimit(t, 5, 1, 1, 0)
	candidates := twoCandidates()
	if !g.admit("one", "m", "", authKey("A")) || !g.acquire("two", "m", "") {
		t.Fatal("admit")
	}
	if g.advise(candidates[:1]).Handled {
		t.Fatal("ignored eligible pool")
	}
	other := twoCandidates()
	other[1].Provider = "other"
	if g.advise(other).Handled {
		t.Fatal("mixed providers")
	}
	if got := g.advise(candidates); !got.Handled || got.AuthID != "B" {
		t.Fatal("no available secondary")
	}
	if trySelected(g, "two", "A") {
		t.Fatal("advice must never bypass a hard cap")
	}
	if g.snapshot().Daily.Full != 1 {
		t.Fatal("failure count")
	}
	if g.selectAccount("unknown", authKey("A")) {
		t.Fatal("missing request")
	}
	if !g.acquire("missing", "m", "") || g.selectAccount("missing", noAccount) {
		t.Fatal("missing account")
	}
	if s := g.snapshot(); s.Daily.Unavailable != 2 || len(s.Active) != 1 || s.Recent[0].Outcome != "unavailable" {
		t.Fatal("missing credential not reported or slot retained")
	}
	g.complete("missing")
	g.reload(nil)
	if !g.acquire("off", "m", "") || !g.selectAccount("off", noAccount) || g.advise(candidates).Handled {
		t.Fatal("off mode")
	}
}

func TestOneWaitBudgetAcrossBothLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 2, 1, 2, 1500*time.Millisecond)
		if !g.admit("a", "m", "", authKey("A")) || !g.admit("b", "m", "", authKey("B")) {
			t.Fatal("initial")
		}
		first := enqueue(g, "next")
		time.Sleep(time.Second)
		g.complete("b")
		if !<-first {
			t.Fatal("global release")
		}
		done := make(chan bool, 1)
		go func() { done <- trySelected(g, "next", "A") }()
		synctest.Wait()
		s := g.snapshot()
		if len(s.Active) != 1 || len(s.Queue) != 1 || s.Queue[0].Deadline-s.Now != 500 || s.Daily.Queued != 1 || s.Daily.Admitted != 2 {
			t.Fatal("second gate reset budget or counts")
		}
		time.Sleep(501 * time.Millisecond)
		synctest.Wait()
		if <-done {
			t.Fatal("timed out request admitted")
		}
		s = g.snapshot()
		if s.Daily.TimedOut != 1 || s.Daily.WaitCount != 0 || len(s.Recent) != 1 || s.Recent[0].WaitMS != 1500 {
			t.Fatal("incorrect wait metrics")
		}
	})
}

func TestHotReloadKeepsRunningAndReleasesEligible(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 4, 2, 3, 2*time.Second)
		for _, id := range []string{"a", "b"} {
			if !g.admit(id, "m", "", authKey("A")) {
				t.Fatal("admit")
			}
		}
		g.reload([]byte("max_account_concurrency: 1"))
		done := make(chan bool, 1)
		go func() { done <- g.admit("c", "m", "", authKey("A")) }()
		synctest.Wait()
		if len(g.snapshot().Active) != 2 || len(done) > 0 {
			t.Fatal("limit reduction")
		}
		g.complete("a")
		synctest.Wait()
		if len(done) > 0 {
			t.Fatal("premature admission")
		}
		g.reload([]byte("max_account_concurrency: 2"))
		synctest.Wait()
		if !<-done || g.snapshot().Daily.WaitCount != 1 {
			t.Fatal("limit increase")
		}
		g.reload([]byte("max_account_concurrency: -1"))
		if s := g.snapshot(); s.Warning == "" || s.AccountLimit != 2 {
			t.Fatal("invalid negative")
		}
		g.reload([]byte("max_account_concurrency: 1001"))
		if s := g.snapshot(); s.Warning == "" || s.AccountLimit != 2 {
			t.Fatal("invalid large")
		}
	})
}

func TestAccountPrivacyAndHistoryBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := withAccountLimit(t, 2, 1, 1, time.Second)
		id := "sensitive-name@example.invalid"
		a := authKey(id)
		g.admit("one", "m", "", a)
		done := make(chan bool, 1)
		go func() { done <- g.admit("two", "m", "", a) }()
		synctest.Wait()
		s := g.snapshot()
		j, _ := json.Marshal(s)
		if strings.Contains(string(j), id) || strings.Contains(string(j), "sensitive-name") || len(s.Accounts) != 1 || s.Accounts[0].Running != 1 || s.Accounts[0].Waiting != 1 || s.Accounts[0].Peak != 1 || s.Active[0].Account != a.code() || s.Queue[0].Account != a.code() {
			t.Fatal("privacy or account counters")
		}
		g.complete("two")
		if <-done {
			t.Fatal("cancellation")
		}
		time.Sleep(time.Until(g.history.midnight))
		g.complete("one")
		if g.snapshot().Accounts[0].Peak != 1 {
			t.Fatal("lost overnight peak")
		}
		for i := 0; i < 300; i++ {
			key := authKey(fmt.Sprint(i))
			g.admit("x", "m", "", key)
			g.complete("x")
		}
		if len(g.history.peaks) > accountHistoryCap || len(g.counts) != 0 {
			t.Fatal("unbounded history")
		}
	})
}

func TestAuthKeyStackAndHeapFallback(t *testing.T) {
	if authKey("") != noAccount {
		t.Fatal("empty id should return noAccount")
	}
	for _, id := range []string{
		"A",
		"short-account-id@example.invalid",
		strings.Repeat("x", 128-len(authKeyPrefix)),
		strings.Repeat("y", 128-len(authKeyPrefix)+1),
		strings.Repeat("z", 512),
	} {
		want := sha256.Sum256([]byte(authKeyPrefix + id))
		if got := authKey(id); got != want {
			t.Fatalf("authKey mismatch for len=%d", len(id))
		}
	}
}

func TestAdviseConcurrentConfigureAndNoLeaks(t *testing.T) {
	g := withAccountLimit(t, 10, 2, 20, time.Second)
	candidates := make([]pluginapi.SchedulerAuthCandidate, 20)
	for i := range candidates {
		candidates[i] = pluginapi.SchedulerAuthCandidate{
			ID:       fmt.Sprintf("acct-%02d", i),
			Provider: "codex",
			Priority: 10 - i/4,
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		id := fmt.Sprintf("req-%d", i)
		acct := candidates[i%len(candidates)].ID
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !g.acquire(id, "m", "") {
				return
			}
			defer g.complete(id)
			g.advise(candidates)
			g.selectAccount(id, authKey(acct))
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, per := range []int{0, 2, 10, 3, 2} {
			_ = g.configure(config{Max: 10, PerAccount: per, Queue: 20, Wait: time.Second, Timezone: "UTC"})
		}
	}()
	wg.Wait()
	assertGateClean(t, g)
}

func BenchmarkAdvise(b *testing.B) {
	cases := []struct {
		name       string
		candidates int
		hints      int
	}{
		{"small_4c_10h", 4, 10},
		{"large_100c_1000h", 100, 1000},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			g := newGate()
			if err := g.configure(config{Max: 1000, PerAccount: 2, Queue: 100, Wait: time.Second, Timezone: "UTC"}); err != nil {
				b.Fatal(err)
			}
			candidates := make([]pluginapi.SchedulerAuthCandidate, tc.candidates)
			for i := range candidates {
				candidates[i] = pluginapi.SchedulerAuthCandidate{
					ID:       fmt.Sprintf("codex-account-%03d@example.invalid", i),
					Provider: "codex",
					Priority: 10 - (i / 2),
				}
			}
			// Saturate the top-tier candidate so advise actively picks a secondary.
			if !g.admit("hold-0", "m", "", authKey(candidates[0].ID)) ||
				!g.admit("hold-1", "m", "", authKey(candidates[0].ID)) {
				b.Fatal("setup active")
			}
			activeCount := min(tc.hints, 998)
			for i := 0; i < activeCount; i++ {
				if !g.acquire(fmt.Sprintf("active-%d", i), "m", "") {
					b.Fatal("setup active")
				}
			}
			now := time.Now()
			g.mu.Lock()
			g.hints = make([]bindingHint, tc.hints)
			for i := 0; i < tc.hints; i++ {
				g.hints[i] = bindingHint{
					key:   authKey(candidates[i%tc.candidates].ID),
					until: now.Add(time.Minute),
				}
			}
			g.mu.Unlock()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_ = g.advise(candidates)
			}
			b.StopTimer()
		})
	}
}
