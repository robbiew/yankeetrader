package qbmaint

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestNovemberDateDOS(t *testing.T) {
	for _, runs := range []map[string]irqRun{irqControls(t), thresholdRuns(t), loadIRQArchive(t, "partial_ports", "1d60b234e4845c6345e7a0a984dab09f6142b92b45b14f70035f2f8b0baf8473", 28)} {
		for k, v := range runs {
			var n int64
			if _, err := fmt.Sscanf(k, "%d-", &n); err != nil {
				t.Fatal(err)
			}
			p := initialNovemberPIC()
			for j := 0; j < 1000; j++ {
				i := firstDateCall + 6*j
				used, _ := p.enter(n, v.Positions[i])
				if got, want := p.runDate(n, used, j+1), v.Positions[i+1]; got != want {
					t.Fatal(k, j+1, got, want)
				}
			}
		}
	}
}

func clockControls(t *testing.T) map[string]callbackRun {
	return loadCallbacks(t, "clock_paths", 8, "89fee8b270584961a10ebdc4700abfce01ec8552a158f2603ea1a7a2074c22a1")
}

func clockInputs(t *testing.T, controls map[string]callbackRun, key string) clockProfile {
	t.Helper()
	template := controls["14750-60-empty"]
	var profile clockProfile
	paths := guestPaths(t)["14750-60-empty"].Footprints
	profile.setup = make(map[int]instructionPath)
	profile.ports = resumeWorld(t, strings.Split(key, "-")[2])[PortStart : PortStart+PortCount*RecordSize]
	row := controls[key]
	if len(row.Work) != 2761 {
		t.Fatal(key)
	}
	for j, x := range row.Work {
		if j < 762 {
			if len(x) != 1 || x[0] != template.Work[j][0] {
				t.Fatal(key, j, x)
			}
			if loop := setupLoop(firstTimerCall + j); loop.Core != 0 {
				if x[0] != loop.Core {
					t.Fatal(key, j+firstTimerCall, "loop", x, loop)
				}
			} else {
				i := firstTimerCall + j
				path := paths[i]
				if path.cost() != x[0] {
					t.Fatal(key, i, path, x)
				}
				profile.setup[i] = path
			}
		} else if j%2 == 1 {
			if key == "13312-54-quarter" && !slices.Equal(x, controls["13311-54-quarter"].Work[j]) {
				t.Fatal(key, j, "boundary normalization", x)
			}
			if len(x) < 15 {
				t.Fatal(key, j, x)
			}
		} else {
			cost, offsets := datePath((j-762)/2 + 1)
			if len(x) != 4 || cost != x[0] || !slices.Equal(offsets[:], x[1:]) {
				t.Fatal(key, j, x)
			}
		}
	}
	return profile
}

// The cursor hook is independent of the normal-core counters. Check the
// actual four OUTs, including clipping at a short grant and the return tail.
func TestNovemberSetupCursorDOS(t *testing.T) {
	const key = "14750-60-empty"
	const n = 14750
	writes := clockControls(t)[key].Writes
	events := resumeControls(t)[key].Events
	count := 0
	for i := firstTimerCall; i < firstDateCall; i++ {
		tail := cursorTail(i)
		if tail == 0 {
			continue
		}
		for j := 0; j < 4; j++ {
			w := writes[count]
			count++
			if len(w) != 6 || w[0] != int64(i) || w[1] != int64(980+j%2) || w[5] != max(0, w[3]-n/1365) {
				t.Fatal(i, w)
			}
			if j == 3 {
				e := events[i+1]
				elapsed := (e[1]-w[2])*n + w[5] + w[4] - e[2] - e[3]
				if elapsed != tail && elapsed != tail+1 {
					t.Fatal(i, elapsed, tail)
				}
			}
		}
	}
	if count != len(writes) {
		t.Fatal(count)
	}
}

func TestNovemberFractionalCursorGrant(t *testing.T) {
	p := novemberPIC{nodes: []NovemberEvent{{drawLine, 0.00005}}}
	if delay, _ := p.cursorDelay(10000, 0, 63, 62); delay != 0 {
		t.Fatal(delay)
	}
}

func TestNovemberCursorRestart(t *testing.T) {
	// Call 696 at 6500 cycles/ms, after the four-cycle transfer.
	const n, used = 6500, 6359
	p := novemberPIC{nodes: []NovemberEvent{{drawLine, 6499.5 / n}, {verticalTimer, 5}}}
	delay, restart := p.cursorDelay(n, used, 190, 62)
	at, _, _ := p.runBursts(n, used, transferPath{cost: 190 + delay}, restart, nil, nil)
	if delay != 12 || at != n+61 {
		t.Fatal(delay, restart, at)
	}
}

func TestNovemberConsumedSitesBeforeIRQ(t *testing.T) {
	const n = 14750
	// The second grant ends at 5353 total cycles, 5328 after deducting
	// service. Foreground work had already reached 5332 before IRQ0.
	for _, site := range []struct{ copies, refunds []int64 }{
		{nil, []int64{5328}},
		{[]int64{5328}, nil},
	} {
		p := novemberPIC{nodes: []NovemberEvent{{pitTimer, 5332.25 / n}, {0x2463bc, 5354.25 / n}}}
		at, irq, service := p.runBursts(n, 0, transferPath{cost: 5400}, site.copies, nil, site.refunds)
		if at != 5400+25+2 || irq != 5333 || service != 25 {
			t.Errorf("at %d IRQ %d service %d", at, irq, service)
		}
	}
}

func TestNovemberComparisonGrant(t *testing.T) {
	const n = 14750
	// Both one and two cycles of overrun occur on two-byte comparisons.
	// At either boundary, IRQ0 waits for completion and the failed check.
	for _, grant := range []int{100, 101, 102} {
		p := novemberPIC{nodes: []NovemberEvent{{pitTimer, (float64(grant) + 0.25) / n}, {0x2463bc, 0.5}}}
		_, irq, _ := p.runBursts(n, 0, transferPath{cost: 200}, []int64{100}, []int64{2}, nil)
		if irq != 103 {
			t.Fatal(grant, irq)
		}
	}
}
