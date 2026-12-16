package qbmaint

import (
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"
)

func TestPlayerMaintenanceControls(t *testing.T) {
	const root = "../../research/yt-maintenance-lottery/dos/"
	var recipe struct {
		Scenarios []struct {
			Name, Date string
			Cleanup    bool
		}
	}
	raw, e := os.ReadFile(root + "recipe.json")
	if e != nil || json.Unmarshal(raw, &recipe) != nil || len(recipe.Scenarios) != 41 {
		t.Fatal("control inventory", e)
	}
	for _, c := range recipe.Scenarios {
		t.Run(c.Name, func(t *testing.T) {
			load := func(part string) []byte {
				f, e := os.Open(root + c.Name + "/" + part + ".dat.gz")
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				z, e := gzip.NewReader(f)
				if e != nil {
					t.Fatal(e)
				}
				defer z.Close()
				b, e := io.ReadAll(z)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			day := 298
			if c.Date != "" {
				d, err := time.Parse("01/02/2006", c.Date)
				if err != nil {
					t.Fatal(err)
				}
				day = 1 + int(d.Sub(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)).Hours()/24)
			}
			before := load("before")
			saved := bytes.Clone(before)
			got, err := ReplayPlayerRecords(before, day)
			if err != nil || len(got) != 50*RecordSize || !bytes.Equal(before, saved) {
				t.Fatal(err)
			}
			want := load("after")[RecordSize : 51*RecordSize]
			for i, b := range want {
				if got[i] != b {
					t.Fatalf("record %d offset %d: got %x want %x", i/RecordSize+2, i%RecordSize, got[i:i+min(4, len(got)-i)], want[i:i+min(4, len(want)-i)])
				}
			}
			if c.Cleanup {
				var sides map[string]string
				var changed map[string]struct{ Hex string }
				read := func(name string, target any) {
					b, e := os.ReadFile(root + c.Name + "/" + name + ".json")
					if e != nil || json.Unmarshal(b, target) != nil {
						t.Fatal("side files", e)
					}
				}
				read("side-before", &sides)
				names, err := hex.DecodeString(sides["YTNAME.DAT"])
				if err != nil {
					t.Fatal(err)
				}
				radio, err := hex.DecodeString(sides["YTRMSG.DAT"])
				if err != nil {
					t.Fatal(err)
				}
				players, dir, msg, e := ReplayPlayerCleanup(before, names, radio, day)
				if e != nil || !bytes.Equal(players, want) {
					t.Fatal("cleanup", e)
				}
				read("sidefiles", &changed)
				for k, v := range changed {
					sides[k] = v.Hex
				}
				for n, v := range map[string][]byte{"YTNAME.DAT": dir, "YTRMSG.DAT": msg} {
					if hex.EncodeToString(v) != sides[n] {
						t.Fatal(n, "mismatch")
					}
				}
				radio[0] ^= 1
				if a, b, c, e := ReplayPlayerCleanup(before, names, radio, day); e == nil || a != nil || b != nil || c != nil {
					t.Fatal("changed input admitted")
				}
			}
			before[0] ^= 1
			if out, e := ReplayPlayerRecords(before, day); e == nil || out != nil {
				t.Fatal("unknown world")
			}
		})
	}
}
