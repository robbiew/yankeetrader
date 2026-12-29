package qbmaint

import (
	"fmt"
	"slices"
	"testing"
)

// Anchor at each write seek. Predict all four following calls without
// taking intermediate positions, IRQ markers or path costs as inputs.
func checkTransferPaths(t *testing.T, key string, pos []int64, obs *callbackRun, markers [][3]int64) int {
	t.Helper()
	var n int64
	if _, err := fmt.Sscanf(key, "%d-", &n); err != nil || len(pos) != 6880 {
		t.Fatal(key, err)
	}
	irqs := map[int]int64{}
	for _, m := range markers {
		if m[1] == 264 {
			irqs[int(m[0])-1] = m[2]
		}
	}
	p := initialNovemberPIC()
	count := 0
	for port := 1; port <= 999; port++ {
		seek := 886 + (port-1)*6
		at := pos[seek]
		for phase := 0; phase < 4; phase++ {
			i := seek + phase
			used, avail := p.enter(n, at)
			if phase == 1 || phase == 3 {
				used += novemberTransferDebit(n, avail, phase == 3)
				if used >= n {
					p.roll()
					used = 0
				}
			}
			path := novemberPath(port, phase)
			next, irq, service := p.runPath(n, used, path)
			if next != pos[i+1] {
				t.Fatal(key, port, phase, next, pos[i+1])
			}
			if irq != 0 {
				count++
			}
			if obs != nil {
				v := obs.Paths[(port-1)*4+phase]
				var want int64
				if len(v.IRQ) > 0 {
					want = v.IRQ[0]
				}
				if want != irq {
					t.Fatal(key, i, want, irq)
				}
				if path.cost+service != v.Cost {
					t.Fatal(key, i, v.Cost, path.cost+service)
				}
				if phase == 1 && (n == 14750 || n == 10000 || n == 11011) && irq == 0 {
					if !slices.Equal(v.Spans, []int64{path.first, path.first + 474, path.first + 945}) {
						t.Fatal(key, i, v.Spans)
					}
				}
			} else if markers != nil && irqs[i] != irq {
				t.Error(key, i, irqs[i], irq)
			}
			at = next
		}
	}
	return count
}

func TestNovemberTransferPaths(t *testing.T) {
	runs := loadCallbacks(t, "transfer_paths", 5, "bd3445e4441689cce141838b3c703d081cd414467740c0d74ee841f486d4ab1c")
	count := 0
	for key, r := range runs {
		if len(r.Paths) != 3996 || len(r.Files) != 6 {
			t.Fatal(key)
		}
		count += checkTransferPaths(t, key, r.Positions, &r, nil)
	}
	if count != 25 {
		t.Fatal(count)
	}
}

func TestNovemberTransferArchives(t *testing.T) {
	count := 0
	for _, runs := range []map[string]irqRun{irqControls(t), thresholdRuns(t), loadIRQArchive(t, "partial_ports", "1d60b234e4845c6345e7a0a984dab09f6142b92b45b14f70035f2f8b0baf8473", 28)} {
		for key, r := range runs {
			count += checkTransferPaths(t, key, r.Positions, nil, r.Markers)
		}
	}
	if count != 423 {
		t.Fatal(count, "IRQ entries")
	}
}
