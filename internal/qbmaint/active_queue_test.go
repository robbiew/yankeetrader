package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"testing"
)

type queueRun struct {
	Before    string
	Files     map[string]string
	Heads     [][]string
	Positions []int64
}

func queueControls(t *testing.T) map[string]queueRun {
	t.Helper()
	b, err := os.ReadFile("testdata/queue.json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "d72489d30428154f2781c9107981775a5c377ec37eebfeffb5e56cf07ad23c0e" {
		t.Fatal("queue archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var runs map[string]queueRun
	if err = json.NewDecoder(z).Decode(&runs); err != nil || len(runs) != 34 {
		t.Fatal("queue controls", err, len(runs))
	}
	return runs
}

func TestNovemberQueueSplit(t *testing.T) {
	for _, v := range []float64{0.5, -1, math.Inf(1), math.NaN()} {
		if a, b, err := NovemberQueueSplit(10000, 5000, v); err == nil || a != 0 || b != 0 {
			t.Fatal(v)
		}
	}
	for _, v := range []struct {
		deadline float64
		want     int64
	}{{0.50001, 1}, {0.51234, 123}, {1, 5000}, {1.25, 5000}} {
		if a, b, err := NovemberQueueSplit(10000, 5000, v.deadline); err != nil || a != v.want || b != 5000-v.want {
			t.Fatal(v, a, b, err)
		}
	}
	if _, _, err := NovemberQueueSplit(10000, 10001, 1); err == nil {
		t.Fatal("excess budget")
	}
}

func queueTime(t *testing.T, raw string) float64 {
	t.Helper()
	b, err := hex.DecodeString(raw)
	if err != nil || len(b) != 8 {
		t.Fatal(raw)
	}
	return math.Float64frombits(binary.LittleEndian.Uint64(b))
}

func TestNovemberQueueDOS(t *testing.T) {
	runs := queueControls(t)
	prior := resumeControls(t)
	for key, want := range map[string]int{"14750-60-empty": 1258, "13311-54-quarter": 1780, "13312-54-quarter": 1780, "10000-37-half": 1721} {
		r, old := runs[key], prior[key]
		if len(r.Heads) != 1998 || r.Before != old.Before || !maps.Equal(r.Files, old.Files) {
			t.Fatal(key)
		}
		due := 0
		for i, h := range r.Heads {
			if len(h) != 2 {
				t.Fatal(key, i)
			}
			e := old.Events[887+6*(i/2)+2*(i%2)]
			_, budget, err := NovemberResume(e[4], e[1], e[2], e[3], e[0] == 63)
			if err != nil {
				t.Fatal(err)
			}
			// The original observer supplies the reference CPU split. Neither
			// output counter is used to reconstruct the post-transfer budget.
			first, last := queueTime(t, h[0]), queueTime(t, h[1])
			if first*float64(e[4]) <= float64(e[4]-budget) {
				due++
				if first >= last {
					t.Fatal("stale deadline", key, i)
				}
			} else if first != last {
				t.Fatal("future head changed", key, i)
			}
			cycles, left, err := NovemberQueueSplit(e[4], budget, last)
			if err != nil || cycles != e[len(e)-2] || left != e[len(e)-1] {
				t.Fatal(key, i, first, last, cycles, left, err)
			}
		}
		if due != want {
			t.Fatal(key, due)
		}
	}
}

func TestNovemberMountPrior(t *testing.T) {
	old := launchControls(t)
	ref := old.Rows["14750-60"]
	for l := 36; l <= 60; l++ {
		got, err := EstimateNovemberMountStartup(14750, 60, l, ref[13].position(), ref[23].position(), ref[122].position())
		corrected, e := EstimateNovemberMountIO(14750, 60, l, ref[8].position(), ref[13].position(), ref[23].position(), ref[122].position())
		if e != nil || corrected != got {
			t.Fatal(l, corrected, e)
		}
		if err != nil || got != old.Rows[fmt.Sprintf("14750-%d", l)][122].position() {
			t.Fatal(l, got, err)
		}
	}
	for _, v := range [][3]int{{10000, 35, 60}, {10000, 60, 68}, {9999, 60, 48}} {
		if _, err := EstimateNovemberMountStartup(v[0], v[1], v[2], 82030, 86009, 153100); err == nil {
			t.Fatal(v)
		}
	}
}

func TestNovemberMountDOS(t *testing.T) {
	runs := queueControls(t)
	prior := resumeControls(t)
	for key, lengths := range map[string][]int{
		"11750-40-quarter": {36, 65}, "12999-65-quarter": {36}, "13000-58-quarter": {36},
		"10000-37-half": {58, 59, 66, 67}, "13311-54-quarter": {36, 37, 38, 39},
		"13312-54-quarter": {36, 37, 38}, "14600-60-empty": {38, 39, 43, 44, 54, 55},
		"14625-55-quarter": {39, 40}, "14875-48-mixed": {49, 50},
		"14950-64-empty": {52, 53}, "15000-52-empty": {53, 54, 55},
	} {
		var n, length int
		var name string
		if _, err := fmt.Sscanf(key, "%d-%d-%s", &n, &length, &name); err != nil {
			t.Fatal(err)
		}
		old := prior[key]
		ref := make([]int64, len(old.Events))
		for i, e := range old.Events {
			ref[i] = (e[1]+1)*e[4] - e[2] - e[3]
		}
		for _, target := range lengths {
			k := fmt.Sprintf("%d-%d-%s", n, target, name)
			r := runs[k]
			p := r.Positions
			if len(p) != 6880 || r.Before != old.Before || len(r.Files) != 6 || !slices.Equal(p[:6], ref[:6]) {
				t.Fatal(k)
			}
			got, err := EstimateNovemberMountStartup(n, length, target, ref[13], ref[23], ref[122])
			corrected, e := EstimateNovemberMountIO(n, length, target, ref[8], ref[13], ref[23], ref[122])
			if e != nil || corrected != p[122] || novemberDateCall(int64(n), p[8]) != p[9] {
				t.Error(k, corrected, p[122], e)
			}
			// Keep the observed miss for the older estimator. The two-byte increase adds
			// 368 cycles by call 8, but only 364 by the next DATE.
			want := p[122]
			if k == "15000-54-empty" {
				if p[8]-ref[8] != 368 || p[9]-ref[9] != 364 || p[23] != 119998 || p[122] != 188683 {
					t.Fatal(k, "phase drift")
				}
				want += 15000
			}
			if err != nil || got != want {
				t.Error(k, got, p[122], err)
			}
			// Independent phase check using the target EXEC time.
			rate := int64(n)
			if p[14] != novemberAfterExec(rate, p[13]) || novemberLoaderRead(rate, p[13])/rate != p[23]/rate || p[25] != loaderStartup(p[23], rate, 0) || p[122]-p[25] != ref[122]-ref[25] {
				t.Error(k, "loader alignment", p[13:26])
			}
			if p[122] == ref[122] && (!slices.Equal(p[25:], ref[25:]) || !maps.Equal(r.Files, old.Files)) {
				t.Error(k, "changed tail")
			}
		}
	}
}
