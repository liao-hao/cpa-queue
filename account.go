package main

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

// Keep the full digest for accounting. Only a short label goes to the
// authenticated dashboard. Raw credential IDs may contain email addresses.
type accountID [sha256.Size]byte

var noAccount accountID

func authKey(id string) accountID {
	if id == "" {
		return noAccount
	}
	return sha256.Sum256([]byte("cpa-queue:account:v1\x00" + id))
}

func (a accountID) code() string {
	if a == noAccount {
		return ""
	}
	return hex.EncodeToString(a[:6])
}

func (g *gate) use(a accountID) {
	g.counts[a]++
	g.history.peakFor(a, g.counts[a])
}

func (g *gate) release(a accountID) {
	if a == noAccount {
		return
	}
	if g.counts[a] <= 1 {
		delete(g.counts, a)
	} else {
		g.counts[a]--
	}
}

// selectAccount is the authoritative check on every upstream attempt.
// Switching after an upstream error releases the old credential under the
// same lock. The retry never holds two slots and gets no new wait budget.
func (g *gate) selectAccount(id string, a accountID) bool {
	g.mu.Lock()
	r := g.active[id]
	if r == nil || a == noAccount {
		// Never pass a request that cannot be accounted for when the
		// credential limit is active. Surface it separately from overflow.
		if g.cfg.PerAccount == 0 {
			g.mu.Unlock()
			return true
		}
		now := time.Now()
		g.observe(now)
		g.history.day.Unavailable++
		if r != nil {
			g.history.record(r, now, "unavailable")
			g.release(r.account)
			delete(g.active, id)
			g.drain(now)
		}
		g.mu.Unlock()
		return false
	}
	if r.account == a {
		g.mu.Unlock()
		return true
	}
	now := time.Now()
	g.observe(now)
	if r.account == noAccount {
		g.consumeHint(a)
	} else {
		g.release(r.account)
	}
	r.account = a
	if g.available(a) {
		g.use(a)
		g.confirm(r, now)
		g.drain(now)
		g.mu.Unlock()
		return true
	}
	// A full account is local backpressure, not a failed credential. Do
	// not force CPA to rebind or consume a credential retry on this path.
	delete(g.active, id)
	g.drain(now)
	return g.enqueue(r, now)
}

// CPA offers only eligible IDs, providers and priorities to its native
// binding advisor. It does not include a request ID. Keep short-lived hints
// for overlapping decisions so a burst can use the secondary account before
// the first after-auth callbacks arrive. Hints never grant capacity.
type bindingHint struct {
	key   accountID
	until time.Time
}

func (g *gate) consumeHint(a accountID) {
	for i, h := range g.hints {
		if h.key == a {
			g.hints = append(g.hints[:i], g.hints[i+1:]...)
			return
		}
	}
}

func (g *gate) advise(candidates []pluginapi.SchedulerAuthCandidate) pluginapi.SchedulerPickResponse {
	var pass pluginapi.SchedulerPickResponse
	if len(candidates) < 2 {
		return pass
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	cap := g.cfg.PerAccount
	if cap == 0 || cap >= g.cfg.Max {
		return pass
	}
	unbound := len(g.active)
	for _, n := range g.counts {
		unbound -= n
	}
	if unbound <= 0 {
		g.hints = nil
		return pass
	}

	now := time.Now()
	pending := g.hints[:0]
	for _, h := range g.hints {
		if now.Before(h.until) {
			pending = append(pending, h)
		}
	}
	if len(pending) >= unbound {
		pending = pending[len(pending)-unbound+1:]
	}
	g.hints = pending
	loads := make(map[accountID]int, len(pending))
	for _, h := range pending {
		loads[h.key]++
	}

	// CPA's fallback sees the original top tier, including locally full
	// credentials. Preserve its weights only while that tier has no full peer.
	top := candidates[0].Priority
	var choices []int
	bestPriority, bestLoad, freeAtBest := 0, cap, 0
	topFull := false
	for i := range candidates {
		c := &candidates[i]
		if c.Provider != "codex" || c.ID == "" {
			return pass
		}
		if c.Priority > top {
			top = c.Priority
			topFull = false
		}
		a := authKey(c.ID)
		load := g.counts[a] + loads[a]
		if load >= cap {
			if c.Priority == top {
				topFull = true
			}
			continue
		}
		if freeAtBest == 0 || c.Priority > bestPriority {
			bestPriority, bestLoad, freeAtBest = c.Priority, cap, 0
		}
		if c.Priority != bestPriority {
			continue
		}
		freeAtBest++
		if load < bestLoad {
			bestLoad, choices = load, choices[:0]
		}
		if load == bestLoad {
			choices = append(choices, i)
		}
	}
	if freeAtBest == 0 || (!topFull && freeAtBest > 1) {
		return pass
	}
	// Rotate equal loads using the admission sequence, without extra state.
	best := &candidates[choices[g.sequence%uint64(len(choices))]]
	chosen := authKey(best.ID)
	// Bound speculative state by the number of unassigned requests. Never
	// keep a hint after the final request has completed.
	g.hints = append(g.hints, bindingHint{chosen, now.Add(15 * time.Second)})
	if !topFull {
		return pass
	}
	return pluginapi.SchedulerPickResponse{Handled: true, AuthID: best.ID}
}
