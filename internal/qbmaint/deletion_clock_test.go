package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"testing"
)

type deletionTrace struct {
	FirstPort     int64 `json:"first_port"`
	Samples       [][3]int64
	Before, After map[string]string
}

func deletionTraces[T any](t *testing.T, name, digest string, count int) map[string]T {
	t.Helper()
	f, err := os.Open("testdata/" + name + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	raw, err := io.ReadAll(z)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		t.Fatal("changed DOS timing archive", err)
	}
	var traces map[string]T
	if err := json.Unmarshal(raw, &traces); err != nil || len(traces) != count {
		t.Fatal("incomplete DOS timing archive", err)
	}
	return traces
}

func TestDeletionClockDOS(t *testing.T) {
	traces := deletionTraces[deletionTrace](t, "deletion_clock", "40191773ef95638b6025566d05c75f14f478b0596e6ea6e039325dece5893fb6", 24)
	scans := deletionTraces[playerTrace](t, "player_cost", "0b5e39aef5246d25683d39c01fcd6a8654301d07268c0ec90d6be1ae04d0c200", 40)
	var base, award map[string][]byte
	check := func(key string, before map[string][]byte, row ActiveDay) {
		t.Helper()
		d, ok := traces[key]
		if !ok || row.forecast == nil || len(row.Seeds) != len(d.Samples) {
			t.Fatalf("%s: missing prediction or wrong call count %d/%d", key, len(row.Seeds), len(d.Samples))
		}
		mobile := 0
		for _, seed := range row.Seeds {
			if seed.Clock.Caller == 0x4546 || seed.Clock.Caller == 0x48cf {
				break
			}
			mobile++
		}
		if mobile == 0 || mobile == len(row.Seeds) || mobile != len(row.forecast.positions) {
			t.Fatalf("%s: forecast covers %d of %d mobile calls", key, len(row.forecast.positions), mobile)
		}
		delete(traces, key)
		for i, files := range []map[string][]byte{before, row.Files} {
			want := []map[string]string{d.Before, d.After}[i]
			if len(files) != 6 || len(want) != 6 {
				t.Fatal(key, "incomplete world")
			}
			for n, b := range files {
				if fmt.Sprintf("%x", sha256.Sum256(b)) != want[n] {
					t.Errorf("%s: file %d %s", key, i, n)
				}
			}
		}
		delta := func(a, b int64) int64 { return max(a-b, b-a) }
		startupError := delta(row.forecast.players.firstPort(), d.FirstPort)
		var worst int64
		for i, v := range d.Samples {
			seed := row.Seeds[i].Clock
			if int64(seed.Family) != v[0] || seed.Timer != portSingleBytes(tickSeconds(v[2])) {
				t.Errorf("%s: clock disagreement at %d", key, i+1)
				break
			}
			if i < len(row.forecast.positions) {
				worst = max(worst, delta(row.forecast.positions[i], v[1]))
			}
		}
		t.Log(key, len(row.forecast.positions), len(d.Samples), startupError, worst)
		if startupError > 4000 || worst > 500000 {
			t.Errorf("%s: first port drift %d, pursuit drift %d", key, startupError, worst)
		}
	}
	for name, digest := range map[string]string{
		"deletion_base":  "f027e5088b45ba625982d4a453895ffad6e8f0a2f6723adf2140dc963704bc3d",
		"deletion_short": "e317b3225a6a7587ac1c554cd3ce78dcf2e15fa42a6742c738af2b42ff5b8f08",
		"deletion_long":  "e9664967bc1ec22d5dc32afec8f07f76934286acab2ca9dbd79352f8d9c1f620",
		"events_short":   "9e38da8559917c98c05b44c39e7e23e89fb48d402ac5f40817544c1ca85982be",
		"events_long":    "dfac36dfdfe48421d7c106681a5235653b42d1966476ed0365abc7445e98915b",
		"events_pair":    "c496dfdcc2093878f66b8b43f5d0316aecc46528d0413587907b0e88f9f744d9",
		"events_jackpot": "7ad094a6e872e2eff1ba7bb071f11ff39845287d4551b2448dae68795fe2ac9f",
		"award_309":      "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a",
	} {
		data := readObservations(t, name, digest)
		before := data["309"].Before
		if before == nil {
			before = data["310"].Before
		}
		if name == "award_309" {
			award = before
		}
		if name == "events_jackpot" {
			base = before
		}
		rows, err := ReplayDeletionChain(before)
		if err != nil {
			t.Fatal(name, err)
		}
		for _, row := range rows {
			key := fmt.Sprintf("%s-%d", name, row.Day)
			if row.Day == 312 {
				key = "purge_" + name[len("events_"):] + "-312"
			}
			if name == "award_309" && row.Day == 310 {
				key = "award_310-310"
			}
			scan := scans[key]
			old := traces[key]
			if !maps.Equal(scan.After, old.After) || !slices.Equal(scan.Samples, old.Samples) {
				t.Fatal(key, "new observer disagrees with prior DOS evidence")
			}
			check(key, before, row)
			checkPlayerScan(t, key, scan, before, row.forecast.players)
			delete(scans, key)
			before = row.Files
		}
		if name != "events_jackpot" {
			continue
		}
		// All holdouts use the same fleet profile. The experimental inputs
		// remain outside the public replay's fingerprint allowlist.
		for _, strength := range []int{25, 2000, 3500, 5000, 5100, 5200} {
			files := maps.Clone(data["309"].Before)
			world := bytes.Clone(files["YTDATA.DAT"])
			force := encode(strength)
			copy(world[198:], force[:])
			switch strength {
			case 5000:
				cloak := portSingleBytes(.01)
				copy(world[399:], cloak[:])
			case 5100:
				files["YTRMSG.DAT"] = []byte{}
			case 5200:
				mail := files["YTRMSG.DAT"]
				files["YTRMSG.DAT"] = append(bytes.Clone(mail), mail[:258]...)
			}
			files["YTDATA.DAT"] = world
			if _, err := ReplayDeletionChain(files); err == nil {
				t.Fatal("admitted forecast-only world")
			}
			row, err := activeDay(files, 309, activeDeleteFleet)
			if err != nil {
				t.Fatal(strength, err)
			}
			check(fmt.Sprintf("fleet-%d", strength), files, row)
		}
	}
	checkPlayerVariants(t, scans, base, award)
	if len(traces) != 0 {
		t.Fatal("unchecked observations")
	}
}

func TestDeletionClockBoundary(t *testing.T) {
	c := deletionClock{cycles: 109_850_802}
	if c.read() != portSingleBytes(1.97) {
		t.Fatal("early PIT rollover")
	}
	c.cycles++
	if c.read() != portSingleBytes(2.03) {
		t.Fatal("missed PIT rollover")
	}
}
