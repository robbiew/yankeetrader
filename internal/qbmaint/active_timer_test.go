package qbmaint

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

func checkTimerArithmetic(t *testing.T, key string, n int64, ports []byte, positions []int64, work [][]int64) {
	t.Helper()
	if len(work) != 999 || len(positions) != 6880 {
		t.Fatal(key, len(work), len(positions))
	}
	for j, x := range work {
		i := 884 + 6*j
		w, err := novemberTimer(j+1, ports[j*RecordSize:(j+1)*RecordSize], n, positions[i], positions[i+1])
		if err != nil || len(x) < 15 || w.cost != x[0] || !slices.Equal(w.refunds, x[1:13]) || !slices.Equal(w.copies, x[13:]) {
			t.Fatalf("%s port %d got %v want %v (%v)", key, j+1, w, x, err)
		}
	}
}

func TestNovemberTimerArithmetic(t *testing.T) {
	r := resumeControls(t)
	controls := clockControls(t)
	for k, row := range controls {
		var n int64
		if _, err := fmt.Sscanf(k, "%d-", &n); err != nil {
			t.Fatal(err)
		}
		profile := clockInputs(t, controls, k)
		var positions []int64
		for _, e := range r[k].Events {
			positions = append(positions, (e[1]+1)*n-e[2]-e[3])
		}
		var work [][]int64
		for i := 763; i < len(row.Work); i += 2 {
			work = append(work, row.Work[i])
		}
		checkTimerArithmetic(t, k, n, profile.ports, positions, work)
	}
}

func checkSetupRefunds(t *testing.T, key string, work, template [][]int64) {
	t.Helper()
	for j, x := range work {
		call := []int{275, 352, 356}[j]
		offsets := setupRefunds(call)
		if len(x) != 2+2*len(offsets) || int(x[0]) != call {
			t.Fatal(key, x)
		}
		var lost int64
		for k, off := range offsets {
			pos, delta := x[2+2*k], x[3+2*k]
			if pos != off+lost || delta != 0 && delta != -1 {
				t.Fatal(key, call, pos, delta)
			}
			lost += delta + 1
		}
		if x[1] != template[call-122][0]+lost {
			t.Fatal(key, call, x, lost)
		}
	}
}

func TestNovemberForecastScan(t *testing.T) {
	controls := clockControls(t)
	profile := clockInputs(t, controls, "14750-60-empty")
	ref := loadCallbacks(t, "guest_cost", 8, "4a6c086ad5e28bab15856d36f6a43ade4e47e342a026f2d04782ff05fadac0fe")["14750-60-empty"]
	calls := make([]guestWork, len(ref.Work))
	for j, w := range ref.Work {
		calls[j] = guestWork{Function: w[0], Bytes: w[1]}
	}
	fresh := loadCallbacks(t, "timer_arithmetic", 21, "a7ff045cc4fff40463779a58eff5e02ba3e272ef4b04c634a4a6b647ce370765")
	base, _ := ordinaryBase(t)
	prior := map[string]ordinaryTrace{}
	for n, row := range ordinaryControls(t) {
		prior[fmt.Sprintf("%d-base", n)] = row
	}
	for _, runs := range []map[string]irqRun{irqControls(t), thresholdRuns(t), loadIRQArchive(t, "partial_ports", "1d60b234e4845c6345e7a0a984dab09f6142b92b45b14f70035f2f8b0baf8473", 28)} {
		for k, row := range runs {
			if old, ok := prior[k]; ok && (!maps.Equal(old.Files, row.Files) || !slices.Equal(old.Positions, row.Positions)) {
				t.Fatal(k, "conflicting archives")
			}
			prior[k] = row.ordinaryTrace
		}
	}
	count, timers, setups := 0, 0, 0
	for k, row := range prior {
		var n int64
		var mode string
		if _, err := fmt.Sscanf(k, "%d-%s", &n, &mode); err != nil {
			t.Fatal(err)
		}
		var b []byte
		switch mode {
		case "base", "rotate", "reverse":
			b = stockLayout(t, base, mode)
		case "empty", "half", "eight", "mixed":
			b = partialWorld(t, base, mode)
		case "below", "above", "nearest":
			continue
		default:
			t.Fatal(k)
		}
		count++
		profile.ports = b[PortStart : PortStart+PortCount*RecordSize]
		if len(row.Positions) != 6880 {
			t.Fatal(k, len(row.Positions))
		}
		out, err := predictNovemberGuest(n, 60, calls, profile)
		if err != nil {
			t.Fatal(k, err)
		}
		for j, x := range out.positions {
			if x != row.Positions[j+122] {
				t.Errorf("%s call %d drift %d", k, j+122, x-row.Positions[j+122])
				break
			}
		}
		if f, ok := fresh[k]; ok {
			if len(f.Files) != 6 || !maps.Equal(f.Files, row.Files) || !slices.Equal(f.Positions, row.Positions) {
				t.Fatal(k, "repeat differs")
			}
			if len(f.Work) == 3 {
				checkSetupRefunds(t, k, f.Work, controls["14750-60-empty"].Work)
				setups++
			} else {
				checkTimerArithmetic(t, k, n, profile.ports, f.Positions, f.Work)
				timers++
			}
		}
	}
	if count != 116 || timers != 16 || setups != 5 {
		t.Fatal(count, timers, setups)
	}
}

func TestNovemberTimerBounds(t *testing.T) {
	_, ports := ordinaryBase(t)
	for _, tc := range []struct {
		port   int
		record []byte
		at     int64
	}{
		{1000, nil, 100}, {1, nil, 100}, {1, ports[:RecordSize], 19_000_000}, {1, make([]byte, RecordSize), 100},
	} {
		if _, err := novemberTimer(tc.port, tc.record, 10000, 50, tc.at); err == nil {
			t.Fatal(tc)
		}
	}
}
