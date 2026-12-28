package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"testing"
)

func thresholdRuns(t *testing.T) map[string]irqRun {
	return loadIRQArchive(t, "threshold", "a0285ab3f83fc7e66d883c8a9f6c5f591758d2b645f450e961fde861bcc09c90", 14)
}

// Build the three adjacent inventories independently of Python's MBF edits.
func thresholdWorld(base []byte, step int) []byte {
	b := bytes.Clone(base)
	for i := 0; i < PortCount; i++ {
		at := PortStart + i*RecordSize
		prior := float32(portSingleValue([4]byte(base[at+101:])))
		elapsed := float32(1) + float32(float32(1439.97998046875-prior)/1440)
		for j := 0; j < 3; j++ {
			a := at + 49 + 4*j
			rate := portSingleValue([4]byte(base[a+12:]))
			target := float32(10*rate - float64(float32(rate)*elapsed))
			stock := portSingleBytes(math.Float32frombits(uint32(int(math.Float32bits(target)) + step)))
			copy(b[a:], stock[:])
		}
	}
	return b
}

func TestNovemberThreshold(t *testing.T) {
	runs := thresholdRuns(t)
	base, _ := ordinaryBase(t)
	for _, n := range []int{10000, 11010, 14750, 14600, 14700, 14800, 14900, 15000} {
		cases := []string{"below", "nearest", "above"}
		if n >= 14600 && n != 14750 {
			cases = []string{"empty"}
		}
		for k, name := range cases {
			key := fmt.Sprintf("%d-%s", n, name)
			r := runs[key]
			before := partialWorld(t, base, "empty")
			if name != "empty" {
				before = thresholdWorld(base, k-1)
			}
			if fmt.Sprintf("%x", sha256.Sum256(before)) != r.Before || len(r.Files) != 6 {
				t.Fatal(key, "input or files")
			}
			p := r.Positions
			if _, err := IsolateNovemberIRQs(n, p, r.Markers); err != nil {
				t.Fatal(key, err)
			}
			clocks := []int64{p[122], p[131], p[657], p[658]}
			for j := 884; j < len(p); j += 6 {
				clocks = append(clocks, p[j], p[j+1])
			}
			block, stats, err := ReplayNovemberPartialPorts(before, n, clocks)
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(block)) != r.Scan.Ports {
				t.Fatal(key, "post-tax block", err)
			}
			if name == "empty" {
				if stats.RatePromotions != 0 {
					t.Fatal(key)
				}
				continue
			}
			want := map[int][3]int{10000: {2910, 2978, 3000}, 11010: {2889, 2975, 2997}, 14750: {2833, 2956, 3000}}
			if stats.RatePromotions != want[n][k] {
				t.Fatal(key, stats)
			}
			// Port 2, commodity 3 has a representable tie at the opening minute.
			a := RecordSize + 57
			stock := portSingleValue([4]byte(before[PortStart+a:]))
			rate := portSingleValue([4]byte(before[PortStart+a+12:]))
			delta := stock + float64(float32(rate)*1.9999632835388184) - 10*rate
			if delta != float64(k-1)/32 || portSingleValue([4]byte(block[a+12:])) != [3]float64{40891.06640625, 40891.06640625, 40891.0703125}[k] {
				t.Fatal(key, delta)
			}
			if _, err := EstimateNovemberInventory(n, before[PortStart:PortStart+len(block)]); err == nil {
				t.Fatal(key, "forecast admitted")
			}
			before[PortStart+49] ^= 1
			if b, _, err := ReplayNovemberPartialPorts(before, n, clocks); err == nil || b != nil {
				t.Fatal(key, "altered input")
			}
		}
	}
}

func TestNovemberClipping(t *testing.T) {
	b, err := os.ReadFile("testdata/transfer.json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "7a2afe00d08eb9edc33ebf50160bd57b10faa6208a3fefd66cc0f18cca27efa1" {
		t.Fatal("transfer archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var rows map[int]struct {
		Events [][]int64
		Files  map[string]string
	}
	if err = json.NewDecoder(z).Decode(&rows); err != nil || len(rows) != 3 {
		t.Fatal(err)
	}
	runs := thresholdRuns(t)
	runs["14750-empty"] = loadIRQArchive(t, "partial_ports", "1d60b234e4845c6345e7a0a984dab09f6142b92b45b14f70035f2f8b0baf8473", 28)["14750-empty"]
	for n, want := range map[int]NovemberClipping{14600: {67, 5, 71, 7}, 14750: {210, 206, 675, 214}, 14900: {6, 2, 845, 225}} {
		r := runs[fmt.Sprintf("%d-empty", n)]
		e := rows[n].Events
		got, err := MeasureNovemberClipping(n, r.Positions, e)
		if err != nil || got != want || !maps.Equal(rows[n].Files, r.Files) {
			t.Fatal(n, got, err)
		}
		for _, i := range []int{0, 2, 5, 6, 7, 8, 9} {
			e[889][i]++
			if v, err := MeasureNovemberClipping(n, r.Positions, e); err == nil || v != (NovemberClipping{}) {
				t.Fatal("changed read accepted", i)
			}
			e[889][i]--
		}
		if _, err := MeasureNovemberClipping(n, r.Positions, e[:6879]); err == nil {
			t.Fatal("short trace")
		}
	}
}
