package qbmaint

import (
	"bytes"
	"encoding/binary"
	"maps"
	"math"
	"strings"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func limitsFixture(t *testing.T, key, day string) observation {
	t.Helper()
	hashes := map[string]string{
		"cp":       "867488aa7e113b1c6b9ee0b790286257a511c42bda6999ccb566a05f69e9e249",
		"pc":       "f5689d7dbdfafda04579f2df72eaebbaec012321c7d8d69dec30e2db0cd783e3",
		"pair2":    "85b051e8e30e0c482c8937cf3ed30f870e0365d971a828abf36f5c25c7570ea6",
		"pair3":    "2dce83fff31e01bceffdce3a462ff7136c44167d8205d9d35c04ad1c4179036b",
		"pair4":    "8b992e8f024a096e1b0102957c08b3b430aad41c0fbe961e6c376959442c93eb",
		"s2500000": "ba378af7dcf38d9064c7e23c7254920fd813f8bafacac16c89d81905ca11d665",
		"s2500001": "1ab7b4acb82bdbde0ad11d0c9dd628706866e1f2147d4a23fc4437d6de9d665b",
		"v66":      "9cda3cae620ef9d8b3aef3805227ee7eeb6cf9ed7b2121c203dd8ae6bfb6ea18",
		"v89":      "2a21acbc7fef4a6fb9fe7f0629876556c2d006ab1a47ed67f0065e5856026031",
		"visible":  "3e68f83b5be1e43f4a8fe505165b7f86d7449d95089061c13695db30a47d4c0d",
		"s2499999": "0111152ea617363bad82983b2e7d50d2d5adcf099b7ea2a5a4f3ecac0522316c",
		"v90":      "8df0bcb63d1a965fd112561739e46f3d02139d2e08e3a0c71752cd36523b497f",
		"v100":     "18c0f451934e85c79d3d2dad24e1c12095567db6265d723555ed0eedb454ae4d",
		"v150":     "70f95b7d6e2cbb8b7d23cb77f85b15841c740e6c136664f8a603cc712ed125fa",
		"hidden":   "5e7d10d632b24db9f86da525247482741d06c9475c6e5ebc138a46fe044e5a6c",
		"g18":      "c370aa66ee6a9a3df494a6ef8d510e3279e83e5c77c2e2d63536e74c47288a7b",
		"g19":      "99a4a0089cb7a778ab7850bb879d640f7bcdc6c64b3ad0b48d643fb01f633346",
	}
	return readObservations(t, "limits_"+key, hashes[key])[day]
}

func checkLimits(t *testing.T, key string, d observation, row ActiveDay) observation {
	t.Helper()
	if len(d.After) != 6 || len(row.Files) != 6 {
		t.Fatal("incomplete files")
	}
	for name, want := range d.After {
		exactActive(t, name, row.Files[name], want)
	}
	verifyCivilPhases(t, d, row)
	return readCheckpoint(t, "limits", key, "4c259670df420aaafdcff4dd18ec74444aaccef0fad9bc6d57442948cfa5ad00")
}

func checkDay312(t *testing.T, key string, second int, start map[string][]byte, prior []ActiveDay) {
	t.Helper()
	d := limitsFixture(t, key, "312")
	digest, _ := activeFingerprint(start)
	rows, err := ReplayOutbreakThrough312(start, second)
	if err != nil || len(rows) != 3 {
		t.Fatal("three-day chain", err)
	}
	if got, _ := activeFingerprint(start); got != digest {
		t.Fatal("mutated starting files")
	}
	for i, day := range prior {
		if !maps.EqualFunc(day.Files, rows[i].Files, bytes.Equal) {
			t.Fatal("changed earlier day", day.Day)
		}
	}
	if !maps.EqualFunc(rows[1].Files, d.Before, bytes.Equal) {
		t.Fatal("day 311 discontinuity")
	}
	stops := checkLimits(t, key, d, rows[2])
	planets := 4
	if key == "cp" {
		planets++
	}
	var events map[int]string
	if strings.HasPrefix(key, "pair") {
		events = map[int]string{1: "civil"}
	}
	checkPlanetStops(t, stops, rows[2].Startup, planets, events)
	if partial, e := ReplayOutbreakThrough312(d.Before, second); e == nil || partial != nil {
		t.Fatal("accepted intermediate files")
	}
	if partial, e := ReplayOutbreakThrough312(start, 5); e == nil || partial != nil {
		t.Fatal("accepted unknown clock")
	}
}

func TestActivePursuitLimits(t *testing.T) {
	// Number of calls to the fighter-loop draw, independently counted in DOS.
	for key, fighters := range map[string]int{
		"s2499999": 0, "s2500000": 33, "s2500001": 33,
		"v66": 33, "v89": 33, "v90": 0, "v100": 0, "v150": 0,
		"visible": 33, "hidden": 0, "g18": 39, "g19": 35,
	} {
		t.Run(key, func(t *testing.T) {
			d := limitsFixture(t, key, "310")
			digest, _ := activeFingerprint(d.Before)
			row, err := ReplayLeaderPursuit(d.Before)
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := activeFingerprint(d.Before); got != digest {
				t.Fatal("mutated leader input")
			}
			stops := checkLimits(t, key, d, row)
			stops.check(t, "25a0", row.BeforeTop)
			next := qbrng.New(row.BeforeTop)
			roll := next.Float32()
			checks := 0
			if fighters > 0 {
				checks = 1
				stops.check(t, "260e", next.State())
				stops.check(t, "5a25", row.BeforeFighters)
			} else if row.BeforeFighters != 0 {
				t.Fatal("unexpected combat")
			}
			for site, want := range map[string]int{"260e": checks, "5a25": fighters} {
				got := 65535 - int(binary.LittleEndian.Uint16(stops.sample(t, site+"-65535-564")))
				if got != want {
					t.Errorf("%s calls %d want %d", site, got, want)
				}
			}
			if key == "visible" || key == "hidden" {
				cloak := float32(portSingleValue(activeRaw(row.Files["YTDATA.DAT"][2*RecordSize:], 125)))
				if (key == "visible" && (cloak-.33 >= roll || math.Nextafter32(cloak, 1)-.33 <= roll)) || (key == "hidden" && cloak-.33 <= roll) {
					t.Fatal("cloak boundary", cloak, roll)
				}
			}
			d.Before["YTDATA.DAT"][2*RecordSize+109] ^= 128
			if partial, e := ReplayLeaderPursuit(d.Before); e == nil || partial.Files != nil {
				t.Fatal("unqualified score")
			}
		})
	}
}
