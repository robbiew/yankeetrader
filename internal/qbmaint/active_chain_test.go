package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"
)

type observation struct {
	Before, After, Control, Repeat map[string][]byte
	Traces                         map[string]map[string][]byte
}

func observations(t *testing.T) map[string]observation {
	return readObservations(t, "active_native", "9a453d05b9cbe4ca242eb7feed845d7ba9a108ca360b273db78496ef638ef405")
}
func readObservations(t *testing.T, name, digest string) map[string]observation {
	t.Helper()
	raw, e := os.ReadFile("testdata/" + name + ".json.gz")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		t.Fatal("active observation archive changed")
	}
	z, e := gzip.NewReader(bytes.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	var data map[string]observation
	if e = json.NewDecoder(z).Decode(&data); e != nil {
		t.Fatal(e)
	}
	for k, d := range data {
		if !maps.EqualFunc(d.Control, d.Repeat, bytes.Equal) || !bytes.HasSuffix(d.Control["TRACE.BIN"], []byte("Daily Maintenance Completed OK\r\n")) {
			t.Fatal("incomplete control", k)
		}
	}
	return data
}

func (d observation) sample(t *testing.T, k string) []byte {
	t.Helper()
	b := d.Traces[k]["TRACE.BIN"]
	if len(b) < 4 {
		t.Fatal("missing sample", k)
	}
	return b[len(b)-4:]
}

func (d observation) check(t *testing.T, k string, v uint32) {
	t.Helper()
	b := d.Traces[k]["TRACE.BIN"]
	if len(b) < 12 || string(b[len(b)-12:len(b)-8]) != "MSP1" {
		t.Fatal("missing first hit", k)
	}
	if want := binary.LittleEndian.Uint32(b[len(b)-8:]); v != want {
		t.Errorf("site %s got %06x want %06x", k, v, want)
	}
}

func TestActiveChain(t *testing.T) {
	checkChain(t, observations(t), "")
}
func checkChain(t *testing.T, data map[string]observation, profile string) {
	before := data[profile+"309"].Before
	rows, e := ReplayActiveChain(before)
	if e != nil || len(rows) != 2 {
		t.Fatal(e)
	}
	for i, row := range rows {
		d := data[profile+fmt.Sprint(309+i)]
		if row.Day != 309+i || len(row.Files) != 6 || len(d.After) != 6 {
			t.Fatal("incomplete day")
		}
		if i > 0 && !maps.EqualFunc(rows[i-1].Files, d.Before, bytes.Equal) {
			t.Fatal("discontinuous input")
		}
		for k, b := range d.After {
			got, ok := row.Files[k]
			if !ok {
				t.Fatal("absent", k)
			}
			exactActive(t, k, got, b)
		}
		if profile == "" {
			d.check(t, "85", 5)
			if [4]byte(d.sample(t, "85")) != portSingleBytes(-1.97) {
				t.Fatal("unexpected startup TIMER")
			}
		} else if i == 0 && profile != "teams" {
			d.check(t, "5a25", row.BeforeFighters)
		}
		d.check(t, "8d", row.Startup)
		if profile != "solo" || i == 0 {
			d.check(t, "25a0", row.BeforeTop)
		} else if row.BeforeTop != 0 {
			t.Fatal("dead player detection")
		}
		d.check(t, "3c0e", row.BeforeScan)
		d.check(t, "537e", row.BeforeLottery)
		d.check(t, "5386", row.FinalState)
		count := checkSeeds(t, d, row)
		want := 45
		if profile != "" && profile != "teams" {
			want = 47 - i*3
		}
		second := 3 - 2*i
		if profile == "estate" {
			want, second = 46+2*i, 3-i
		}
		if count[1] != want || count[2] != second {
			t.Fatal(count)
		}
		for _, k := range []string{"7900-end", "7946-end"} {
			exactActive(t, k, d.sample(t, k), []byte{1, 0, 'C', '!'})
		}
	}
	if _, e := ReplayActiveChain(before); e != nil {
		t.Fatal("mutated initial files", e)
	}
	for k, b := range before {
		bad := maps.Clone(before)
		bad[k] = append(bytes.Clone(b), 0)
		if got, e := ReplayActiveChain(bad); e == nil || got != nil {
			t.Fatal("accepted changed", k)
		}
		delete(bad, k)
		if got, e := ReplayActiveChain(bad); e == nil || got != nil {
			t.Fatal("accepted missing", k)
		}
	}
}

func TestActiveIndependentStops(t *testing.T) {
	data := observations(t)
	for _, entry := range []struct{ kind, name string }{{"xannor-ships", "strong-ship"}, {"maintenance-lottery", "lottery-all-clock-0"}} {
		d := data[entry.name]
		b, a, f := activeCapture(t, entry.kind, entry.name)
		exactActive(t, "before", d.Before["YTDATA.DAT"], b)
		for k, v := range f {
			exactActive(t, k, d.After[k], v)
		}
		w := d.After["YTDATA.DAT"]
		if entry.name == "strong-ship" {
			exactActive(t, "after", w, a)
			const arrival = 0x460899
			d.check(t, "3c0e", arrival)
			r, e := ReplayShipRoute(b, arrival, portSingleBytes(.21))
			if e != nil {
				t.Fatal(e)
			}
			d.check(t, "5a25", r.BeforeFighters)
		} else {
			// Preserve the observed timing discrepancy against the earlier DOS build.
			if len(a) != len(w) {
				t.Fatal("lottery extent")
			}
			diffs := 0
			for i, v := range w {
				if v != a[i] {
					diffs++
					if r := 1 + i/RecordSize; r < 3592 || r > 3603 {
						t.Fatal("lottery drift outside port window", r)
					}
				}
			}
			if diffs != 103 {
				t.Fatal("unexpected lottery drift", diffs)
			}
			r, e := ReplayPlayerLottery(b, LotterySchedule{Low: 67, Top: portSingleBytes(.05), First: portSingleBytes(.05), Remaining: portSingleBytes(.10), Selection: portSingleBytes(.16), NewsClock: "00:00:00", ScoreClock: "00:00:00"})
			if e != nil {
				t.Fatal(e)
			}
			d.check(t, "537e", r.BeforeLottery)
			d.check(t, "5513", r.BeforeProduction)
		}
	}
}

func checkSeeds(t *testing.T, d observation, row ActiveDay) map[int]int {
	t.Helper()
	count := map[int]int{}
	for _, s := range row.Seeds {
		family := s.Clock.Family
		count[family]++
		key := fmt.Sprintf("%x-%d-", map[int]int{1: 0x7900, 2: 0x7946}[family], count[family])
		if s.OldState != binary.LittleEndian.Uint32(d.sample(t, key+"state")) || s.Clock.Caller != binary.LittleEndian.Uint16(d.sample(t, key+"caller")) || s.Clock.Timer != [4]byte(d.sample(t, key+"timer")) {
			t.Errorf("%d %s divergent seed %+v", row.Day, key, s)
		}
	}
	return count
}
