package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
)

func resumeWorld(t *testing.T, name string) []byte {
	base, _ := ordinaryBase(t)
	if name != "quarter" {
		return partialWorld(t, base, name)
	}
	b := bytes.Clone(base)
	for i := 0; i < PortCount; i++ {
		for j := 0; j < 3; j++ {
			b[PortStart+i*RecordSize+52+j*4] -= 2
		}
	}
	return b
}

func resumeEstimate(t *testing.T, n int, name string) NovemberEstimate {
	b := resumeWorld(t, name)
	return inventoryEstimate(int64(n), b[PortStart:PortStart+PortCount*RecordSize], 85)
}

func TestResumeForecast(t *testing.T) {
	// Frozen before the four new launch observations. Exercise the
	// internal fit only, without admitting quarter stock to the public API.
	b, err := json.Marshal([]NovemberEstimate{
		resumeEstimate(t, 14950, "empty"), resumeEstimate(t, 14625, "quarter"),
		resumeEstimate(t, 11750, "quarter"), resumeEstimate(t, 14875, "mixed"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if h := fmt.Sprintf("%x", sha256.Sum256(b)); h != "e96250c0454251c4c7022c1c92477996581affd1e0b98a0c877366c51843438d" {
		t.Fatal(h)
	}
}

func TestNovemberResumeBoundary(t *testing.T) {
	for _, read := range []bool{true, false} {
		charge := int64(548)
		if read {
			charge += 5
		}
		for _, delta := range []int64{-1, 0, 1} {
			pic, budget, err := NovemberResume(10000, 4, 5, charge-5+delta, read)
			if err != nil || (delta <= 0 && (pic != 5 || budget != 10000)) || (delta > 0 && (pic != 4 || budget != 1)) {
				t.Fatal(read, delta, pic, budget, err)
			}
		}
	}
	for _, v := range [][4]int64{{9999, 0, 1, 1}, {15001, 0, 1, 1}, {14000, 2000, 0, 0}, {14000, 0, -1, 1}, {14000, 1, 4, 13997}, {14000, 1, 1, -1}} {
		if p, b, err := NovemberResume(v[0], v[1], v[2], v[3], true); err == nil || p != 0 || b != 0 {
			t.Fatal(v)
		}
	}
}

// A depleted queue can be polled repeatedly before TIMER_AddTick.
// Check every poll, without assuming a fixed number or host wait time.
func checkDispatch(t *testing.T, e []int64) {
	t.Helper()
	pic, budget, err := NovemberResume(e[4], e[1], e[2], e[3], e[0] == 63)
	if err != nil {
		t.Fatal(err)
	}
	tail := e[10:]
	entry := e[6:9]
	if pic != e[1] {
		exhausted := []int64{e[1], 0, e[7] + e[8]}
		polls := 0
		for len(tail) >= 7 && tail[3] == 0 {
			if !slices.Equal(entry, tail[:3]) || !slices.Equal(exhausted, tail[4:7]) {
				t.Fatal("queue poll", e)
			}
			entry = exhausted
			tail = tail[7:]
			polls++
		}
		if polls == 0 || len(tail) != 13 || !slices.Equal(tail[:3], exhausted) || !slices.Equal(tail[3:6], []int64{pic, 0, budget}) {
			t.Fatal("tick", e)
		}
		entry = tail[3:6]
		tail = tail[6:]
	}
	if len(tail) != 7 || !slices.Equal(tail[:3], entry) || tail[3] != 1 || tail[4] != pic || tail[5] <= 0 || tail[6] < 0 || tail[5]+tail[6] != budget {
		t.Fatal("dispatch", e)
	}
}

type resumeRun struct {
	Events        [][]int64
	Files         map[string]string
	Before, Ports string
}

func resumeControls(t *testing.T) map[string]resumeRun {
	t.Helper()
	b, err := os.ReadFile("testdata/resume.json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "e9b554fc972a21c34ed625dd8a7d1ae736bcb2739c80a24b25646a38f454c568" {
		t.Fatal("resume archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var runs map[string]resumeRun
	if err = json.NewDecoder(z).Decode(&runs); err != nil || len(runs) != 12 {
		t.Fatal(err)
	}
	return runs
}

func TestNovemberResumeDOS(t *testing.T) {
	runs := resumeControls(t)
	prior := thresholdRuns(t)
	prior["14750-empty"] = loadIRQArchive(t, "partial_ports", "1d60b234e4845c6345e7a0a984dab09f6142b92b45b14f70035f2f8b0baf8473", 28)["14750-empty"]
	expected := map[string]drift{
		"14950-64-empty":   {376062, 0, 0},
		"14625-55-quarter": {9773935, 11, 1},
		"11750-40-quarter": {4575067, 3, 0},
		"14875-48-mixed":   {13802104, 15, 1},
		"10000-37-half":    {3058195, 4, 0},
		"12999-65-quarter": {5597991, 9, 0},
		"13000-58-quarter": {5432984, 9, 0},
		"15000-52-empty":   {14578117, 17, 0},
		"13311-54-quarter": {10347795, 14, 1},
		"13312-54-quarter": {9629020, 14, 1},
	}
	controls := []string{
		"14750-60-empty", "14600-60-empty", "14950-64-empty", "14625-55-quarter",
		"11750-40-quarter", "14875-48-mixed", "10000-37-half", "12999-65-quarter",
		"13000-58-quarter", "15000-52-empty", "13311-54-quarter", "13312-54-quarter",
	}
	for _, key := range controls {
		r := runs[key]
		var n, length int
		var name string
		if _, err := fmt.Sscanf(key, "%d-%d-%s", &n, &length, &name); err != nil {
			t.Fatal(err)
		}
		before := resumeWorld(t, name)
		if fmt.Sprintf("%x", sha256.Sum256(before)) != r.Before || len(r.Files) != 6 || len(r.Events) != 6880 {
			t.Fatal(key)
		}
		p := make([]int64, len(r.Events))
		calls := make([][]int64, len(p))
		for i, e := range r.Events {
			if len(e) < 5 {
				t.Fatal(key, i)
			}
			p[i] = (e[1]+1)*int64(n) - e[2] - e[3]
			calls[i] = e
			if i >= 884 && ((i-884)%6 == 3 || (i-884)%6 == 5) {
				if len(e) < 17 {
					t.Fatal(key, i)
				}
				calls[i] = e[:10]
				checkDispatch(t, e)
			}
		}
		if _, err := MeasureNovemberClipping(n, p, calls); err != nil {
			t.Fatal(key, err)
		}
		if length == 60 {
			old := prior[fmt.Sprintf("%d-empty", n)]
			if !slices.Equal(old.Positions, p) || !maps.Equal(old.Files, r.Files) || old.Scan.Ports != r.Ports {
				t.Fatal(key, "changed baseline")
			}
		} else {
			var d drift
			d.add(n, p, resumeEstimate(t, n, name))
			if want, ok := expected[key]; !ok || want != d {
				t.Fatal(key, d)
			}
		}
		clocks := []int64{p[122], p[131], p[657], p[658]}
		for j := 884; j < len(p); j += 6 {
			clocks = append(clocks, p[j], p[j+1])
		}
		if name == "quarter" {
			if _, err := EstimateNovemberInventory(n, before[PortStart:PortStart+PortCount*RecordSize]); err == nil {
				t.Fatal(key, "forecast admitted")
			}
			damaged := bytes.Clone(before)
			damaged[PortStart+49] ^= 1
			if b, _, err := ReplayNovemberPartialPorts(damaged, n, clocks); err == nil || b != nil {
				t.Fatal(key, "changed stock accepted")
			}
		}
		block, _, err := ReplayNovemberPartialPorts(before, n, clocks)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(block)) != r.Ports {
			t.Fatal("block", key, err)
		}
	}
}
