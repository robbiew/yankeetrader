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
	var scan timerScan
	for j, x := range work {
		i := 884 + 6*j
		w, err := scan.novemberTimer(j+1, ports[j*RecordSize:(j+1)*RecordSize], n, positions[i], positions[i+1])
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

func forecastInputs(t *testing.T, controls map[string]callbackRun) (clockProfile, []guestWork) {
	t.Helper()
	profile := clockInputs(t, controls, "14750-60-empty")
	ref := loadCallbacks(t, "guest_cost", 8, "4a6c086ad5e28bab15856d36f6a43ade4e47e342a026f2d04782ff05fadac0fe")["14750-60-empty"]
	calls := make([]guestWork, len(ref.Work))
	for j, w := range ref.Work {
		calls[j] = guestWork{Function: w[0], Bytes: w[1]}
	}
	return profile, calls
}

func TestNovemberForecastScan(t *testing.T) {
	controls := clockControls(t)
	profile, calls := forecastInputs(t, controls)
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
			b = thresholdWorld(base, map[string]int{"below": -1, "above": 1}[mode])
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
		checkForecastPorts(t, k, b, n, out.positions, row.Scan.Ports, "")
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
	if count != 125 || timers != 16 || setups != 5 {
		t.Fatal(count, timers, setups)
	}
}

func TestNovemberTimerBounds(t *testing.T) {
	var scan timerScan
	_, ports := ordinaryBase(t)
	for _, tc := range []struct {
		port   int
		record []byte
		at     int64
	}{
		{1000, nil, 100}, {1, nil, 100}, {1, ports[:RecordSize], 19_000_000}, {1, make([]byte, RecordSize), 100},
	} {
		if _, err := scan.novemberTimer(tc.port, tc.record, 10000, 50, tc.at); err == nil {
			t.Fatal(tc)
		}
	}
}

// Compare each decoder pass with the original IRQ archive before using
// its offsets. The forecast above only uses inputs available at boot.
func TestNovemberThresholdPaths(t *testing.T) {
	repeats := loadCallbacks(t, "threshold_paths", 9, "6d5fab1a769d4a991e6c2533d66475887a62cc2e7093d529bcaf55242428a995")
	runs := thresholdRuns(t)
	base, _ := ordinaryBase(t)
	seen := map[int64]bool{}
	widths := map[int64]int{}
	crossings := 0
	for _, n := range []int64{10000, 11010, 14750} {
		for step, mode := range []string{"below", "nearest", "above"} {
			key := fmt.Sprintf("%d-%s", n, mode)
			r, old := repeats[key], runs[key]
			if len(r.Work) != 999 || len(r.Files) != 6 || !maps.Equal(r.Files, old.Files) || !slices.Equal(r.Positions, old.Positions) {
				t.Fatal(key, "changed threshold observation")
			}
			ports := thresholdWorld(base, step-1)[PortStart : PortStart+PortCount*RecordSize]
			var scan timerScan
			for j, x := range r.Work {
				i := 884 + 6*j
				w, err := scan.novemberTimer(j+1, ports[j*RecordSize:(j+1)*RecordSize], n, r.Positions[i], r.Positions[i+1])
				if err != nil || len(x) != 13+2*len(w.copies) || w.cost != x[0] || !slices.Equal(w.refunds, x[1:13]) {
					t.Fatalf("%s port %d got %v want %v (%v)", key, j+1, w, x, err)
				}
				for k, start := range w.copies {
					off, width := x[13+2*k], x[14+2*k]
					if width != w.widths[k] || start != off {
						t.Fatalf("%s port %d copy %d got %v want %v", key, j+1, k, w, x)
					}
					widths[width]++
				}
			}
			tick := func(i int64) int64 { return setTicks(86399) + r.Positions[i]*1193182/(65536000*n) }
			for _, s := range r.Sites {
				if len(s) != 6 || s[0] < 891 || s[0] > 6873 || (s[0]-885)%6 != 0 {
					t.Fatal(key, s)
				}
				i := s[0]
				at := tick(i)
				crossed := tick(i-1) < biosDayTicks && at >= biosDayTicks
				if crossed {
					crossings++
				} else {
					seen[at-setTicks(86399)] = true
				}
				prior := portSingleValue([4]byte(ports[(i-885)/6*RecordSize+101:]))
				got := clockSites(at%biosDayTicks, prior, crossed)
				if !slices.Equal(got[:], s[1:]) {
					t.Fatal(key, i, at, got, s)
				}
			}
		}
	}
	t.Log("clock states", len(seen), "crossings", crossings, "widths", widths)
	for i := int64(0); i <= 30; i++ {
		if !seen[i] {
			t.Fatal("missing tick", i)
		}
	}
	if crossings == 0 || widths[1] == 0 || widths[2] == 0 || widths[3] == 0 {
		t.Fatal(crossings, widths)
	}
}
