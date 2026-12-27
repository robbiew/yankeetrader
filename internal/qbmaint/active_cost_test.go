package qbmaint

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
)

func TestPredictPortCostBounds(t *testing.T) {
	for _, rate := range []int{9999, 15001} {
		out, err := EstimatePortClocks(rate)
		if err == nil || out.Timers != nil || out.FirstNextDay != 0 {
			t.Fatal(rate)
		}
	}
	for rate := 10000; rate <= 15000; rate++ {
		out, err := EstimatePortClocks(rate)
		if err != nil || len(out.Timers) < 20 || out.Timers[0].First != 1 {
			t.Fatal(rate, err)
		}
		midnight := out.Timers[19]
		if midnight.Minutes != [4]byte{0, 0, 0x48, 0} || out.FirstNextDay < midnight.First || out.FirstNextDay > midnight.First+1 {
			t.Fatal(rate, midnight, out.FirstNextDay)
		}
		prev := 0
		for _, step := range out.Timers {
			if step.First <= prev || step.First > PortCount {
				t.Fatal(rate, step)
			}
			prev = step.First
		}
	}
}

func TestPredictPortCostDOS(t *testing.T) {
	var cases map[string]struct{ Changes map[int]string }
	readPrediction(t, "cost", "1b9a4f9943f7933175a90d71f84c003dad3ac64a2307ccc3da099b9352fe92cd", &cases)
	before := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")["14000"].Before
	if len(cases) != 12 {
		t.Fatal(len(cases))
	}
	var count, total, worst, baseline, extra, missed, wrapHits, dayHits, splits, detected, falseAlarms int
	distance := func(a, b int) int {
		if a < b {
			return b - a
		}
		return a - b
	}
	predictions := map[string][2]any{}
	for key, sample := range cases {
		rate, err := strconv.Atoi(key)
		if err != nil {
			t.Fatal(err)
		}
		if row, e := ReplayMidnightMaintenance(before, rate); e == nil || row.Files != nil {
			t.Fatal("estimate admitted to exact replay", key)
		}
		out, err := EstimatePortClocks(rate)
		if err != nil {
			t.Fatal(err)
		}
		old, err := EstimatePortTransitions(rate)
		if err != nil {
			t.Fatal(err)
		}
		positions := make([]int, len(out.Timers))
		for i, step := range out.Timers {
			positions[i] = step.First
		}
		predictions[key] = [2]any{positions, out.FirstNextDay}
		var ports []int
		var last string
		next := 0
		for i := 1; i <= PortCount; i++ {
			raw, ok := sample.Changes[i]
			if !ok {
				continue
			}
			if len(raw) != 16 {
				t.Fatal(key, i)
			}
			if raw[:8] == fmt.Sprintf("%x", encode(311)) && next == 0 {
				next = i
			}
			if raw[8:] != last {
				k := len(ports)
				if k >= len(out.Timers) || fmt.Sprintf("%x", out.Timers[k].Minutes) != raw[8:] {
					t.Fatal("timer", key, i, k)
				}
				ports = append(ports, i)
				last = raw[8:]
			}
		}
		if len(ports) < 20 || next == 0 || ports[0] != 1 {
			t.Fatal(key)
		}
		if len(ports) != len(out.Timers) {
			t.Fatal(key, "unexpected tick count", len(ports), len(out.Timers))
		}
		for k, i := range ports[1:] {
			count++
			delta := distance(out.Timers[k+1].First, i)
			total += delta
			worst = max(worst, delta)
			if k+1 < len(old) {
				baseline += distance(old[k+1].First, i)
			}
		}
		extra += max(0, len(old)-len(ports))
		missed += max(0, len(ports)-len(old))
		if distance(out.Timers[19].First, ports[19]) > 1 || distance(out.FirstNextDay, next) > 2 {
			t.Fatal(key, "midnight error")
		}
		if out.Timers[19].First == ports[19] {
			wrapHits++
		}
		if out.FirstNextDay == next {
			dayHits++
		}
		predicted := out.FirstNextDay != out.Timers[19].First
		if next != ports[19] {
			splits++
			if predicted {
				detected++
			}
		} else if predicted {
			falseAlarms++
		}
		t.Logf("%d predicted %d/%d DOS %d/%d", rate, out.Timers[19].First, out.FirstNextDay, ports[19], next)
	}
	// All predicted positions were frozen before acquisition.
	b, err := json.Marshal(predictions)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "0d9345e9dec44429bf43849b954728ff5e2c79a81f682ed4c81d45be43b8de28" {
		t.Fatal("changed predictions", err)
	}
	got := [...]int{count, total, worst, baseline, extra, missed, wrapHits, dayHits, splits, detected, falseAlarms}
	// Compare matched transitions, baseline counts and calendar outcomes separately.
	want := [...]int{294, 103, 2, 243, 0, 0, 6, 4, 4, 2, 5}
	if got != want {
		t.Fatal(got)
	}
}
