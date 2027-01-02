package qbmaint

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"strings"

	"github.com/robbiew/yankeetrader/internal/qbrng"
	"testing"
)

func TestActiveFollow(t *testing.T) {
	hashes := map[string]string{
		"cp":       "c7d6609363c9f35e9f64e6f20f81ddd148798eb669ff2406db7d0ff6c243f949",
		"cpn":      "8a609c3fe546abee38eaedbec9709a95039c24b8d8525a237f7a8e2e3455bb03",
		"hunt2321": "9038b1a429fae29b9b783c56bafbfb21a508c9542240128ecb574ec4b89f4ccd",
		"hunt2559": "22c7636c3fd063d5bc7d54b57f31e706dee9db2841388c5bb09ecea0c53f8a91",
		"hunt7":    "cabdfd20542d1e7fd8b818cf07ec24252c32eca501ca5daf3c98455f8ee60832",
		"pair2n":   "502f1b224702a751cc182e7325afc7c3a60cb9e2571071dd785962a8c509d61e",
		"pair3n":   "922415adc78c1a082b9c725855af4a27c7acf7e79b8df4ccd3b7a6ad602117fe",
		"pair4n":   "2f0fbd2a3637b22ea6d95a1871afe7c38dc7976c7c0d758718488757a4166a20",
		"pc":       "49b97e226b6502ba138c00ab3b9a25a786e8f223497f955c396713d8dd68982d",
		"pcn":      "f6d2b6e7df5e5b57f0018d68322786811ef96c72cc0ec2680b91c5963a1fbe47",
		"top2321":  "44297e86cce9bd1ee44ff5bec66f20c45e66a1a584b8af47d6ca53c34fbf80ef",
		"top854":   "0d21b1ad23fd0bf8510ca7f04320c7a68a22355cf0d863f0cf36fa2da90a40b1",
	}
	read := func(key, day string) observation {
		return readObservations(t, "follow_"+key, hashes[key])[day]
	}
	for _, key := range []string{"top2321", "top854", "hunt7", "hunt2321", "hunt2559"} {
		t.Run(key, func(t *testing.T) {
			d := read(key, "310")
			row, err := ReplayLeaderPursuit(d.Before)
			if err != nil {
				t.Fatal(err)
			}
			checkFollow(t, key, d, row)
			d.Before["YTDATA.DAT"][2*RecordSize+57] ^= 1
			if partial, e := ReplayLeaderPursuit(d.Before); e == nil || partial.Files != nil {
				t.Fatal("unqualified leader input")
			}
		})
	}
	for _, tc := range []struct {
		key    string
		second int
	}{{"cp", 4}, {"pc", 3}, {"pair2", 2}, {"pair3", 3}, {"pair4", 4}} {
		t.Run(tc.key, func(t *testing.T) {
			var start observation
			if strings.HasPrefix(tc.key, "pair") {
				start = readObservations(t, "outbreaks_2", "7ace46e6025a41c085d0052f72a8f1caa68309846f6a93b057c12b9753d07aa4")["310"]
			} else {
				start = read(tc.key, "310")
			}
			next := read(tc.key+"n", "311")
			original, _ := activeFingerprint(start.Before)
			rows, err := ReplayOutbreakChain(start.Before, tc.second)
			if err != nil || len(rows) != 2 {
				t.Fatal(err)
			}
			if digest, _ := activeFingerprint(start.Before); digest != original || !maps.EqualFunc(rows[0].Files, next.Before, bytes.Equal) {
				t.Fatal("mutation or discontinuity")
			}
			if !strings.HasPrefix(tc.key, "pair") {
				checkFollow(t, tc.key, start, rows[0])
			}
			checkFollow(t, tc.key+"n", next, rows[1])
			checkDay312(t, tc.key, tc.second, start.Before, rows)
			if partial, e := ReplayOutbreakChain(start.Before, 5); e == nil || partial != nil {
				t.Fatal("unqualified clock")
			}
			if partial, e := ReplayOutbreakChain(next.Before, tc.second); e == nil || partial != nil {
				t.Fatal("accepted intermediate input")
			}
		})
	}
}

func checkFollow(t *testing.T, key string, d observation, row ActiveDay) {
	t.Helper()
	if len(row.Files) != 6 || len(d.After) != 6 {
		t.Fatal("file set")
	}
	for k, b := range d.After {
		exactActive(t, k, row.Files[k], b)
	}
	verifyCivilPhases(t, d, row)
	stops := readCheckpoint(t, "follow", key, "6f4f78bca8d63b797dc3a93172ebe292d2d17669fb2a8e2040b32621f8050631")
	leader := strings.HasPrefix(key, "hunt") || strings.HasPrefix(key, "top")
	planets := 4
	if leader {
		planets = 3
		stops.check(t, "25a0", row.BeforeTop)
		target := qbrng.New(row.BeforeTop)
		target.Float32()
		stops.check(t, "260e", target.State())
		if key == "top854" || key == "hunt2321" || key == "hunt2559" {
			stops.check(t, "5a25", row.BeforeFighters)
		}
		if key == "hunt2321" || key == "hunt2559" {
			// Arrival at the selected sector uses 50 checks for every
			// traversed sector after the final candidate's own 50 checks.
			var seed uint32
			for _, s := range row.Seeds {
				if s.Clock.Caller == 0x3284 {
					seed = s.SeededState
				}
			}
			steps := map[string]int{"hunt2321": 1, "hunt2559": 12}[key]
			stream := qbrng.New(seed)
			for range 1 + 50*(1+steps) {
				stream.Float32()
			}
			target := map[string]int{"hunt2321": 2321, "hunt2559": 2559}[key]
			if row.arrival != (leaderArrival{id: 3, target: target, current: target, state: stream.State()}) {
				t.Fatalf("live strike arrival %+v", row.arrival)
			}
			stops.check(t, "5a25", row.arrival.state)
			checkLiveStrike(t, key, d.Before["YTDATA.DAT"], row.arrival, row.Seeds)
			if stream.State() != row.BeforeFighters {
				t.Fatal("leader strike order")
			}
		}
	}
	events := map[string]map[int]string{
		"cp": {3: "civil", 4: "plague"}, "pc": {3: "plague", 4: "civil"}, "cpn": {3: "civil"},
	}
	sequence := events[key]
	if strings.HasPrefix(key, "pair") {
		sequence = map[int]string{1: "civil", 3: "civil"}
	}
	checkPlanetStops(t, stops, row.Startup, planets, sequence)
}

func checkPlanetStops(t *testing.T, stops observation, startup uint32, planets int, sequence map[int]string) {
	t.Helper()
	rng := qbrng.New(startup)
	ordinal := func(site string, index int) {
		if binary.LittleEndian.Uint32(stops.sample(t, fmt.Sprintf("%s-%d-564", site, index))) != rng.State() {
			t.Fatal("state", site, index)
		}
	}
	count := map[string]int{}
	for i := 1; i <= planets; i++ {
		ordinal("16a9", i)
		for range 3 {
			rng.Float32()
		}
		if sequence[i] == "" {
			continue
		}
		for _, site := range []string{"1719", "173a", "1758", "17a1", "17b2", "18cc"} {
			if site == "18cc" && sequence[i] == "plague" {
				continue
			}
			count[site]++
			ordinal(site, count[site])
			rng.Float32()
		}
	}
	for _, site := range []string{"1719", "173a", "1758", "17a1", "17b2", "18cc"} {
		b := stops.sample(t, site+"-65535-564")
		if 65535-int(binary.LittleEndian.Uint16(b)) != count[site] {
			t.Fatal("unexpected draw count", site)
		}
	}
}
