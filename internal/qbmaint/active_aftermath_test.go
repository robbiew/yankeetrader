package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

var aftermathDigests = map[string]string{
	"s2":   "c94d69d7165489cafa38b4cc4f229f68515e93d112865fcd51c7b4f33900aadc",
	"p2":   "28e6f173c328812e8b62d93979746f36433fa0a5f440010174dca42a29ad0d81",
	"s501": "63c8495df6706e70b6f8dffb8576443da96740dccebaa7dfba82c81426901310",
	"c501": "64b4ae21c7316980d0878a91cf97ec4e93b50f62fb135de0536d1d7a72e5448e",
	"p501": "a8c8722fd7b26627e4b10e2acb1c85b8ae75d465f8af15448c85ac5a8b2779c8",
}

func checkAftermath(t *testing.T, name string, rows []ActiveDay) {
	t.Helper()
	old, w := rows[0].Files["YTDATA.DAT"], rows[1].Files["YTDATA.DAT"]
	at := 4114 * RecordSize
	if !bytes.Equal(rows[0].Files["YTRMSG.DAT"], rows[1].Files["YTRMSG.DAT"]) {
		t.Fatal("lost combat mail")
	}
	if name == "s2" || name == "p2" {
		if !bytes.Equal(old[at:at+RecordSize], w[at:at+RecordSize]) || portSingleValue(activeRaw(w[2609*RecordSize:], 93)) != 0 {
			t.Fatal("destroyed planet changed")
		}
		return
	}
	value := func(b []byte, o int) float64 { return portSingleValue(activeRaw(b[at:], o)) }
	if value(w, 41) != 310 || value(w, 73) != 0 || value(w, 85) != 11 || portSingleValue(activeRaw(w[2609*RecordSize:], 93)) != 64 {
		t.Fatal("neutral title or link")
	}
	for _, o := range []int{45, 49, 53, 57, 61, 65} {
		if value(w, o) <= value(old, o) {
			t.Fatal("missing production", o)
		}
	}
	if name == "p501" && (value(w, 77) != 34 || value(w, 117) != 352603) {
		t.Fatal("funded neutral growth")
	}
}

func TestActiveLaterClock(t *testing.T) {
	for _, tc := range []struct{ name, first, second string }{
		{"s2", "47d59240ddd9d8a660b78dda1cbfa46095204f02c1ee3e1e669c405d61aeff60", "080575f7cc1a9022d270d721f7822a53e43104f3ebe53b0b8efdb54a16d3608e"},
		{"s501", "c01ac014719b322bf16019a3bcb33598beb837664a9be7055e8623efb0e1d03e", "a2dfca13bf9806233598bfb7e795bafd5afd7787938c85fbeff6adccbba4d905"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := readObservations(t, "lifecycle_"+tc.name, tc.first)["309"]
			d := readObservations(t, "aftermath_late"+tc.name, tc.second)["310"]
			rows, err := ReplayActiveLateChain(start.Before)
			if err != nil || len(rows) != 2 {
				t.Fatal(err)
			}
			if !maps.EqualFunc(rows[0].Files, d.Before, bytes.Equal) {
				t.Fatal("late start discontinuity")
			}
			row := rows[1]
			for k, b := range d.After {
				exactActive(t, k, row.Files[k], b)
			}
			d.check(t, "85", 5)
			rng := qbrng.New(5)
			rng.RandomizeMBF([4]byte(d.sample(t, "85")))
			if rng.State() != row.Startup {
				t.Fatal("late timer")
			}
			d.check(t, "8d", row.Startup)
			d.check(t, "3c0e", row.BeforeScan)
			d.check(t, "46af", row.BeforeDesertion)
			d.check(t, "537e", row.BeforeLottery)
			lottery := qbrng.New(row.BeforeLottery)
			lottery.Float32()
			d.check(t, "5386", lottery.State())
			verifyHelpers(t, d, row)
			stops := readCheckpoint(t, "late", tc.name, "5544457fb180901c005d18167299da6358d4a775a4b55d1303de8cfb1931fc8c")
			for i := 1; i <= 4; i++ {
				if tc.name == "s2" && i == 4 {
					break
				}
				if rng.State() != binary.LittleEndian.Uint32(stops.sample(t, fmt.Sprintf("16a9-%d-564", i))) {
					t.Fatal("planet event state", i)
				}
				for range 3 {
					rng.Float32()
				}
				if tc.name == "s501" && i == 3 {
					for _, site := range []string{"1719", "173a", "1758", "17a1", "17b2"} {
						stops.check(t, site, rng.State())
						rng.Float32()
					}
				}
			}
			if tc.name == "s2" {
				stops.check(t, "61b2", row.BeforeGround)
			}
			if out, err := ReplayActiveLateChain(d.Before); err == nil || out != nil {
				t.Fatal("accepted intermediate world")
			}
		})
	}
}

func TestActiveStockMatrix(t *testing.T) {
	raw, err := os.ReadFile("testdata/active_stock_matrix.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "2e26d740793b9dc6ce2483cbeda381083646b5f033c3116ab3e027218acd436e" {
		t.Fatal("stock matrix integrity", err)
	}
	var matrix []struct {
		Stock [3]int
		Days  []map[string]string
	}
	if err := json.Unmarshal(raw, &matrix); err != nil || len(matrix) != 27 {
		t.Fatal(err, len(matrix))
	}
	base := readObservations(t, "lifecycle_s501", "c01ac014719b322bf16019a3bcb33598beb837664a9be7055e8623efb0e1d03e")["309"].Before
	seen := map[[3]int]bool{}
	for _, tc := range matrix {
		if seen[tc.Stock] || len(tc.Days) != 2 {
			t.Fatal(tc.Stock)
		}
		seen[tc.Stock] = true
		before := maps.Clone(base)
		w := bytes.Clone(before["YTDATA.DAT"])
		before["YTDATA.DAT"] = w
		for i, n := range tc.Stock {
			if n != 0 {
				v := encode(n)
				copy(w[4114*RecordSize+57+4*i:], v[:])
			}
		}
		rows, err := ReplayActiveChain(before)
		if err != nil || len(rows) != 2 {
			t.Fatal(tc.Stock, err)
		}
		for i, row := range rows {
			if len(row.Files) != 6 || len(tc.Days[i]) != 6 {
				t.Fatal("incomplete day")
			}
			for name, data := range row.Files {
				if fmt.Sprintf("%x", sha256.Sum256(data)) != tc.Days[i][name] {
					t.Fatalf("%v day %d %s", tc.Stock, row.Day, name)
				}
			}
		}
	}
}

func TestActiveVariableStock(t *testing.T) {
	first := readObservations(t, "aftermath_var0", "9334dc80d1ffb4a4eb45ee6e8a1caaa2c5a6279566630ac14177bea6dfcfbc36")["309"]
	next := readObservations(t, "aftermath_var1", "43b5f1d59db760582c3a4eb2946cd12cb2d71df3b2ab8a1a1071b41ef126e729")["310"]
	rows, err := ReplayActiveChain(first.Before)
	if err != nil || len(rows) != 2 {
		t.Fatal(err)
	}
	if !maps.EqualFunc(rows[0].Files, next.Before, bytes.Equal) {
		t.Fatal("stock discontinuity")
	}
	for i, d := range []observation{first, next} {
		row := rows[i]
		for k, v := range d.After {
			exactActive(t, k, row.Files[k], v)
		}
		verifyHelpers(t, d, row)
		d.check(t, "8d", row.Startup)
		d.check(t, "3c0e", row.BeforeScan)
		d.check(t, "46af", row.BeforeDesertion)
		d.check(t, "537e", row.BeforeLottery)
		rng := qbrng.New(row.BeforeLottery)
		rng.Float32()
		d.check(t, "5386", rng.State())
	}
	first.check(t, "5a25", rows[0].BeforeFighters)
	first.check(t, "61b2", rows[0].BeforeGround)
	for _, offset := range []int{57, 61, 65, 73, 77, 117} {
		bad := maps.Clone(first.Before)
		w := bytes.Clone(bad["YTDATA.DAT"])
		bad["YTDATA.DAT"] = w
		w[4114*RecordSize+offset] ^= 1
		if out, err := ReplayActiveChain(bad); err == nil || out != nil {
			t.Fatal("unverified field", offset)
		}
	}
	if out, err := ReplayActiveLateChain(first.Before); err == nil || out != nil {
		t.Fatal("unverified timing")
	}
}
