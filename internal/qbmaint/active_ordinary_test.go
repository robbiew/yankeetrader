package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func ordinaryBase(t *testing.T) ([]byte, []byte) {
	t.Helper()
	before := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")["14000"].Before["YTDATA.DAT"]
	ports := before[PortStart : PortStart+RecordSize*PortCount]
	return before, ports
}

// Frozen before collecting the 20 midpoint pairs.
func TestNovemberOrdinaryPredictions(t *testing.T) {
	_, ports := ordinaryBase(t)
	var predictions []NovemberEstimate
	for n := 10125; n < 15000; n += 250 {
		v, err := EstimateNovemberBase(n, ports)
		if err != nil {
			t.Fatal(err)
		}
		predictions = append(predictions, v)
	}
	b, _ := json.Marshal(predictions)
	if hash := fmt.Sprintf("%x", sha256.Sum256(b)); hash != "d5ca8dcb64973a2366d72880afe5c3fe35b4374de22bce1baa0c3388e404a573" {
		t.Fatal(hash)
	}
}

type ordinaryTrace struct {
	Positions []int64
	Files     map[string]string
	Scan      struct {
		Ports   string
		Changes map[int]string
	}
}

func TestNovemberOrdinaryBounds(t *testing.T) {
	_, ports := ordinaryBase(t)
	damaged := bytes.Clone(ports)
	damaged[49] ^= 1
	for _, tc := range []struct {
		rate  int
		block []byte
	}{{9999, ports}, {15001, ports}, {11000, ports[1:]}, {11000, damaged}} {
		if got, err := EstimateNovemberBase(tc.rate, tc.block); err == nil || got != (NovemberEstimate{}) {
			t.Fatal("invalid estimate", tc.rate)
		}
	}
}

func ordinaryControls(t *testing.T) map[int]ordinaryTrace {
	t.Helper()
	b, err := os.ReadFile("testdata/ordinary_costs.json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "cbc89113a82171d0b2f486389991769e267387253fcce63ed14f668a36e311ac" {
		t.Fatal("ordinary archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var controls map[int]ordinaryTrace
	if err = json.NewDecoder(z).Decode(&controls); err != nil || len(controls) != 41 {
		t.Fatal("controls", err)
	}
	// Reuse the six full-length 60-byte launches from the earlier grid.
	launch := launchControls(t)
	for key, control := range novemberControls(t) {
		var n, length int
		if _, err := fmt.Sscanf(key, "%d-%d", &n, &length); err != nil {
			t.Fatal(err)
		}
		if length != 60 {
			continue
		}
		if _, ok := controls[n]; ok {
			t.Fatal("duplicate rate", n)
		}
		row := ordinaryTrace{Files: control.Files, Scan: control.Scan}
		for _, call := range launch.Rows[key] {
			row.Positions = append(row.Positions, call.position())
		}
		controls[n] = row
	}
	return controls
}

func TestNovemberOrdinaryDOS(t *testing.T) {
	controls := ordinaryControls(t)
	var grid []int
	for n := 10000; n <= 15000; n += 125 {
		grid = append(grid, n)
	}
	got := compareNovemberRates(t, controls, grid)
	// Exact loader seeks and startups, worst startup error, TIMER/DATE
	// misses (new then previous), and total absolute stage errors in cycles.
	want := [12]int64{20, 12, 72, 71, 4, 160, 10, 1134205, 2043420, 103226, 640899, 90546}
	if got != want {
		t.Fatalf("held-out timing metrics %v, want %v", got, want)
	}
	edge := compareNovemberRates(t, controls, []int{10999, 11001, 11005, 11010, 11025, 11050})
	// One missed loader boundary at 11,010. Keep this error visible.
	want = [12]int64{5, 5, 11010, 49, 2, 79, 4, 346127, 667225, 34411, 194162, 27268}
	if edge != want {
		t.Fatalf("edge timing metrics %v, want %v", edge, want)
	}
	_, startup, _ := novemberGrid(11010)
	if controls[11010].Positions[122]-startup != 11010 {
		t.Fatal("changed edge miss")
	}
}

func compareNovemberRates(t *testing.T, controls map[int]ordinaryTrace, rates []int) [12]int64 {
	t.Helper()
	before, ports := ordinaryBase(t)
	abs := func(v int64) int64 { return max(v, -v) }
	var phase, exact, worst, wrongTimer, wrongDate, oldTimer, oldDate, stock, flat, ioCost, flatIO, lead int64
	for _, n := range rates {
		row, ok := controls[n]
		if !ok {
			t.Fatal("missing rate", n)
		}
		p := row.Positions
		rate := int64(n)
		if len(p) != 6880 || len(row.Files) != 6 || p[24] != (p[23]/rate+1)*rate+31 || p[25] != (p[23]/rate+2)*rate+23 {
			t.Fatal("loader", n)
		}
		for j := 1; j < len(p); j++ {
			if p[j] <= p[j-1] {
				t.Fatal("call order", n, j)
			}
		}
		// Preserve the original interpolation benchmark, including its
		// documented miss. The refined model is checked independently.
		_, start, date := novemberGrid(rate)
		got := estimatePortPositions(rate, start, date, ports)
		delta := abs(got.Startup - p[122])
		validation := n%250 != 0
		if !validation && (delta != 0 || got.Date[0] != p[884]) {
			t.Fatal("calibration", n)
		}
		if validation {
			if seek, _, _ := novemberGrid(rate); seek == p[25] {
				phase++
			}
			if delta == 0 {
				exact++
			}
			worst = max(worst, delta)
		}
		tick := func(at int64) int64 { return at * 1193182 / (65536000 * rate) }
		old, err := EstimatePortClocks(n)
		if err != nil {
			t.Fatal(err)
		}
		clocks := []int64{p[122], p[131], p[657], p[658]}
		wrap, change, previous := 0, 0, 0
		for i := 0; i < PortCount; i++ {
			j := 884 + 6*i
			clocks = append(clocks, p[j], p[j+1])
			if wrap == 0 && tick(p[j+1]) >= 19 {
				wrap = i + 1
			}
			if change == 0 && tick(p[j]) >= 19 {
				change = i + 1
			}
			if !validation {
				continue
			}
			if tick(p[j+1]) != tick(got.Timer[i]) {
				wrongTimer++
			}
			if (tick(p[j]) >= 19) != (tick(got.Date[i]) >= 19) {
				wrongDate++
			}
			if previous+1 < len(old.Timers) && old.Timers[previous+1].First == i+1 {
				previous++
			}
			if int64(previous) != tick(p[j+1]) {
				oldTimer++
			}
			if (tick(p[j]) >= 19) != (i+1 >= old.FirstNextDay) {
				oldDate++
			}
			lead += abs((p[j+1] - p[j]) - (got.Timer[i] - got.Date[i]))
			if i == PortCount-1 {
				continue
			}
			// Supply the measured start of each stage only to isolate local error.
			cost := p[j+2] - p[j+1]
			if novemberHeap[i].beforeSeek > 0 {
				cost -= 34550
			}
			stock += abs(cost - stockCost(ports[i*RecordSize:], i, tick(p[j+1]), rate))
			flat += abs(cost - 9646)
			ioCost += abs(p[j+6] - novemberIO(p[j+2], rate))
			flatIO += abs(p[j+6] - p[j+2] - 3288)
		}
		scan, err := ReconstructNovemberScan(n, clocks)
		if err != nil {
			t.Fatal(n, err)
		}
		stamp := ""
		for i := 0; i < PortCount; i++ {
			if v, ok := row.Scan.Changes[i+1]; ok {
				stamp = v
			}
			if stamp != fmt.Sprintf("%x%x", encode(scan.Ports.Days[i]), scan.Ports.TimerMinutes[i]) {
				t.Fatal("stamp", n, i+1)
			}
		}
		checkNovemberBlock(t, before, scan.Ports, wrap, change, row.Scan.Ports)
	}
	return [12]int64{phase, exact, worst, wrongTimer, wrongDate, oldTimer, oldDate, stock, flat, ioCost, flatIO, lead}
}
