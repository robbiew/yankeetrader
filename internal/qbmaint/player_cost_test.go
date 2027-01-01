package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"testing"
)

type playerTrace struct {
	deletionTrace
	Start   int64
	Slots   []int64
	Cleanup []int64
}

func checkPlayerScan(t *testing.T, key string, trace playerTrace, before map[string][]byte, p playerScanCost) {
	t.Helper()
	if len(before) != 6 || len(trace.Before) != 6 {
		t.Fatal(key, "incomplete input")
	}
	for name, v := range before {
		if fmt.Sprintf("%x", sha256.Sum256(v)) != trace.Before[name] {
			t.Fatalf("%s input %s", key, name)
		}
	}
	delta := func(a, b int64) int64 { return max(a-b, b-a) }
	if len(trace.Slots) != 50 || delta(p.start, trace.Start) > 100 {
		t.Fatalf("%s scan start %d want %d", key, p.start, trace.Start)
	}
	var worst int64
	end := trace.Start
	for i, d := range trace.Slots {
		end += d
		drift := delta(p.slots[i], d)
		worst = max(worst, drift)
		if drift > 3500 || (d < 1_000_000 && drift > 800) {
			t.Errorf("%s slot %d drift %d", key, i+2, drift)
		}
	}
	if delta(end, p.firstPort()) > 4000 {
		t.Errorf("%s first port drift %d", key, delta(end, p.firstPort()))
	}
	t.Log(key, "slot", worst, "first port", delta(end, p.firstPort()))
	o := p.cleanup
	if len(trace.Cleanup) == 0 {
		if o != (ownershipCost{}) {
			t.Fatal(key, "unexpected deletion")
		}
		return
	}
	if len(trace.Cleanup) != 7 {
		t.Fatal(key, "ownership interval count")
	}
	for i, c := range []int64{o.planets, o.sectors, o.mail, o.references} {
		if delta(c, trace.Cleanup[i]) > [4]int64{5, 3500, 100, 30}[i] {
			t.Errorf("%s cleanup %d drift %d", key, i, delta(c, trace.Cleanup[i]))
		}
	}
	for i, n := range o.writes {
		if int64(n) != trace.Cleanup[4+i] {
			t.Errorf("%s cleanup %d writes %d want %d", key, i, n, trace.Cleanup[4+i])
		}
	}
}

func checkPlayerVariants(t *testing.T, traces map[string]playerTrace, base, award map[string][]byte) {
	t.Helper()
	for _, key := range []string{"planet", "sector", "both", "other", "killer", "live", "dead", "exp", "empty", "mixed"} {
		b := maps.Clone(base)
		w := bytes.Clone(base["YTDATA.DAT"])
		b["YTDATA.DAT"] = w
		put := func(r, offset, v int) { x := encode(v); copy(w[(r-1)*RecordSize+offset:], x[:]) }
		if key == "planet" || key == "both" {
			put(4052, 73, 4)
		}
		count := map[string]int{"sector": 1, "both": 6, "other": 6, "mixed": 13}[key]
		for j := 0; j < count; j++ {
			put(152+j, 81, 75)
			owner := 4
			if key == "other" {
				owner = 3
			}
			put(152+j, 85, owner)
		}
		switch key {
		case "killer", "mixed":
			put(3, 45, 4)
		case "live":
			put(4, 45, 0)
		case "dead":
			put(4, 41, 308)
		case "exp":
			x := portSingleBytes(.05)
			copy(w[3*RecordSize+125:], x[:])
		case "empty":
			copy(w[3*RecordSize:4*RecordSize], w[4*RecordSize:])
		}
		if _, err := ReplayDeletionChain(b); err == nil {
			t.Fatal(key, "admitted diagnostic input")
		}
		next, deleted, err := preparePlayers(w, 309, false)
		if err != nil {
			t.Fatal(key, err)
		}
		checkPlayerScan(t, key, traces[key], b, estimatePlayers(w, b["YTRMSG.DAT"], next, deleted))
		delete(traces, key)
	}
	// One-based calls on which the linear estimate is early. Keep these
	// discrepancies explicit even when the final six files agree.
	misses := map[int][]int{24: {95}, 25: {94}, 26: {94}, 27: {94}, 40: {90}}
	for _, count := range []int{10, 20, 21, 22, 23, 24, 25, 26, 27, 30, 40, 50} {
		key := fmt.Sprintf("mail%d", count)
		b := maps.Clone(award)
		mail := b["YTRMSG.DAT"]
		b["YTRMSG.DAT"] = append(bytes.Clone(mail), bytes.Repeat(mail[3*86:4*86], count)...)
		if _, err := ReplayDeletionChain(b); err == nil {
			t.Fatal(key, "admitted boundary input")
		}
		day, err := activeDay(b, 309, activeDeleteAward)
		if err != nil {
			t.Fatal(key, err)
		}
		trace := traces[key]
		checkPlayerScan(t, key, trace, b, day.forecast.players)
		delete(traces, key)
		if len(day.Files) != 6 || len(day.Seeds) != 338 || len(trace.Samples) != len(day.Seeds) {
			t.Fatal(key, "incomplete replay")
		}
		for name, v := range day.Files {
			if fmt.Sprintf("%x", sha256.Sum256(v)) != trace.After[name] {
				t.Errorf("%s changed %s", key, name)
			}
		}
		// A wrong tick far from rollover would be a new failure even at
		// the same ordinal. Check estimated and observed distance.
		const rollover = 109_850_803
		var wrong []int
		for i, s := range trace.Samples {
			c := day.Seeds[i].Clock
			if int64(c.Family) != s[0] {
				t.Fatal(key, "helper family", i+1)
			}
			if c.Timer != portSingleBytes(tickSeconds(s[2])) {
				if i >= len(day.forecast.positions) || day.forecast.positions[i] < rollover-25_000 ||
					s[1] < rollover || s[1] > rollover+25_000 ||
					s[2] != 37 || c.Timer != portSingleBytes(1.97) {
					t.Fatal(key, "unexpected transition", i+1)
				}
				wrong = append(wrong, i+1)
			}
		}
		if !slices.Equal(wrong, misses[count]) {
			t.Errorf("%s clock differences %v want %v", key, wrong, misses[count])
		}
	}
	if len(traces) != 0 {
		t.Fatal("unverified scan controls")
	}
}
