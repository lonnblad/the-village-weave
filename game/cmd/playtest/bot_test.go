package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// A short batch: every bot plays a few games with every discard rule,
// with the game checked deeply after every move, and none breaks a rule.
// The sensible bots score.
func TestAShortBatchBreaksNoRule(t *testing.T) {
	// Tests run alongside others, so a move may be slow for no fault of
	// its own: only a hang counts.
	slowMove = 30 * time.Second
	var specs []spec
	for _, b := range botKinds {
		for _, d := range discardRules {
			for seed := range uint64(2) {
				specs = append(specs, spec{seed: seed + 1, bot: b, discard: d})
			}
		}
	}
	results := runBatch(specs, 15, 1, 0, nil)
	for _, r := range results {
		if r.err != nil {
			t.Errorf("%v broke a rule in round %d: %v", r.spec, len(r.rows)+1, r.err)
			continue
		}
		if r.bot != "random" && r.last().score == 0 {
			t.Errorf("%v scored nothing in %d rounds", r.spec, len(r.rows))
		}
	}
	var sum bytes.Buffer
	summarize(&sum, results, 15)
	if !strings.Contains(sum.String(), "0 of 18 games broke a rule") {
		t.Log(sum.String())
	}
	if err := writeData(t.TempDir(), results); err != nil {
		t.Fatal(err)
	}
}
