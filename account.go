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

const authKeyPrefix = "cpa-queue:account:v1\x00"

func authKey(id string) accountID {
	if id == "" {
		return noAccount
	}
	var buf [128]byte
	n := len(authKeyPrefix) + len(id)
	if n <= len(buf) {
		copy(buf[:], authKeyPrefix)
		copy(buf[len(authKeyPrefix):], id)
		return sha256.Sum256(buf[:n])
	}
	b := make([]byte, n)
	copy(b, authKeyPrefix)
	copy(b[len(authKeyPrefix):], id)
	return sha256.Sum256(b)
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
	g.syncAccountReady(a)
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
	g.syncAccountReady(a)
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
	if r.account != noAccount {
		g.release(r.account)
	}
	g.consumeHint(a)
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
	if !g.advisorEnabled.Load() || len(candidates) < 2 {
		return pass
	}
	var keysBuf [16]accountID
	var keys []accountID
	if len(candidates) <= len(keysBuf) {
		keys = keysBuf[:len(candidates)]
	} else {
		keys = make([]accountID, len(candidates))
	}
	for i := range candidates {
		c := &candidates[i]
		if c.Provider != "codex" || c.ID == "" {
			return pass
		}
		keys[i] = authKey(c.ID)
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	// A retry can replace a binding while still holding the old credential.
	active := len(g.active)
	if active == 0 {
		g.hints = nil
		clear(g.hintLoads)
		return pass
	}
	cap := g.cfg.PerAccount
	if cap == 0 || cap >= g.cfg.Max {
		return pass
	}

	now := time.Now()
	clear(g.hintLoads)
	for _, h := range g.hints {
		if now.Before(h.until) {
			g.hintLoads[h.key]++
		}
	}

	// CPA's fallback sees the original top tier, including locally full
	// credentials. Preserve its weights only while that tier has no full peer.
	top := candidates[0].Priority
	var choicesBuf [16]int
	choices := choicesBuf[:0]
	bestPriority, bestLoad, freeAtBest := 0, cap, 0
	topFull := false
	for i := range candidates {
		c := &candidates[i]
		if c.Priority > top {
			top = c.Priority
			topFull = false
		}
		a := keys[i]
		load := g.counts[a] + g.hintLoads[a]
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
	choiceIdx := choices[g.sequence%uint64(len(choices))]
	best := &candidates[choiceIdx]
	chosen := keys[choiceIdx]
	// Only evict older hints when committing a new one.
	pending := g.hints[:0]
	for _, h := range g.hints {
		if now.Before(h.until) {
			pending = append(pending, h)
		}
	}
	if len(pending) >= active {
		pending = pending[len(pending)-active+1:]
	}
	g.hints = append(pending, bindingHint{chosen, now.Add(15 * time.Second)})
	if !topFull {
		return pass
	}
	return pluginapi.SchedulerPickResponse{Handled: true, AuthID: best.ID}
}
