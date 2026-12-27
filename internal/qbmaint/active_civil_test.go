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

func TestActiveCivilWar(t *testing.T) {
	for i, hash := range []string{
		"91c236b04c86ebc7e10022c5eefe699c9390e4ddf8662d1c6dedfbe90a63e64c",
		"a4b15c5db7b398e4be40fe8d3508bbfc9f6c0d00105095583c7189e622d44584",
		"7ade1f3720f77ef66958bc5b443486d6d5db563e77651f6df366f6b6e22221e8",
	} {
		key := fmt.Sprint(i + 2)
		t.Run(key, func(t *testing.T) {
			d := readObservations(t, "civil_"+key, hash)["310"]
			row, err := ReplayCivilMaintenance(d.Before, i+2, 2000000)
			if err != nil {
				t.Fatal(err)
			}
			for k, b := range d.After {
				exactActive(t, k, row.Files[k], b)
			}
			verifyCivil(t, d, row)
			stops := readCheckpoint(t, "civil", key, "7db35f168b00481a83e10bc729352782cbeacc19a4c986b2fb895d932296131c")
			verifyEvent(t, stops, row)
			checkPopulation(t, d, key, i+2, 2000000)
			if i < 2 {
				checkAwardDraws(t, stops, row)
			}
			if out, err := ReplayCivilMaintenance(d.Before, 5, 2000000); err == nil || out.Files != nil {
				t.Fatal("accepted unmeasured time")
			}
			d.Before["YTDATA.DAT"][4149*RecordSize+77] ^= 1
			if out, err := ReplayCivilMaintenance(d.Before, i+2, 2000000); err == nil || out.Files != nil {
				t.Fatal("accepted altered ground")
			}
		})
	}
}

func verifyCivil(t *testing.T, d observation, row ActiveDay) {
	t.Helper()
	base := readObservations(t, "lifecycle_s501", "c01ac014719b322bf16019a3bcb33598beb837664a9be7055e8623efb0e1d03e")["309"].After
	ground := encode(5000000)
	copy(base["YTDATA.DAT"][4149*RecordSize+77:], ground[:])
	if !maps.EqualFunc(base, d.Before, bytes.Equal) || len(row.Files) != 6 || len(d.After) != 6 {
		t.Fatal("predecessor, input mutation or file set")
	}
	if !bytes.Contains(row.Files["YTNEWS.DAT"], []byte("CIVIL WAR")) {
		t.Fatal("missing event")
	}
	verifyCivilPhases(t, d, row)
}
func verifyCivilPhases(t *testing.T, d observation, row ActiveDay) {
	t.Helper()
	d.check(t, "85", 5)
	rng := qbrng.New(5)
	rng.RandomizeMBF([4]byte(d.sample(t, "85")))
	if rng.State() != row.Startup {
		t.Fatal("startup timer")
	}
	d.check(t, "8d", row.Startup)
	d.check(t, "3c0e", row.BeforeScan)
	d.check(t, "46af", row.BeforeDesertion)
	d.check(t, "537e", row.BeforeLottery)
	lottery := qbrng.New(row.BeforeLottery)
	lottery.Float32()
	d.check(t, "5386", lottery.State())
	verifyHelpers(t, d, row)
}

func TestActiveCivilSlow(t *testing.T) {
	for speed, digest := range map[int]string{
		100000: "0987af09b1b775bcacca5909e67aa6f2cae1bc7b09d48ff132198d400c39f7d9",
		200000: "a1bf8ed5d95d8e790c6e0bf2631491ea674d84450e1e51a31b704f1394310402",
		400000: "9228e7fa935f3b95e9978fc6df98dee2e48ba818ce1a8849c72fa86588f84876",
	} {
		key := fmt.Sprint(speed)
		t.Run(key, func(t *testing.T) {
			d := readObservations(t, "civil_"+key, digest)["310"]
			row, err := ReplayCivilMaintenance(d.Before, 3, speed)
			if err != nil {
				t.Fatal(err)
			}
			for k, b := range d.After {
				exactActive(t, k, row.Files[k], b)
			}
			verifyCivil(t, d, row)
			if out, err := ReplayCivilMaintenance(d.Before, 4, speed); err == nil || out.Files != nil {
				t.Fatal("accepted unknown clock pair")
			}
			checkPopulation(t, d, key, 3, speed)
			stops := readCheckpoint(t, "civil_slow", key, "f1dc0cc1771666bfe3403c935ce6496ffa0709358dd0346fe8071680385c8f26")
			verifyEvent(t, stops, row)
			// Counting every update moves one boundary by a single port. Preserve
			// both observations, including the disagreeing instrumented timestamp.
			for k := range stops.Traces {
				var i int
				if _, err := fmt.Sscanf(k, "934-%d-26", &i); err != nil {
					continue
				}
				got := [4]byte(stops.sample(t, k))
				off := (3050+i)*RecordSize + 101
				clean := [4]byte(d.After["YTDATA.DAT"][off:])
				if speed == 200000 && i == 542 {
					if got != portSingleBytes(float32(3.02)/60) || clean != portSingleBytes(float32(2.96)/60) {
						t.Fatal("changed probe perturbation")
					}
				} else if got != clean {
					t.Fatal("port clock", i, got, clean)
				}
			}
		})
	}
}

func verifyEvent(t *testing.T, stops observation, row ActiveDay) {
	t.Helper()
	rng := qbrng.New(row.Startup)
	for planet := 1; planet <= 4; planet++ {
		if rng.State() != binary.LittleEndian.Uint32(stops.sample(t, fmt.Sprintf("16a9-%d-564", planet))) {
			t.Fatal("event gate", planet)
		}
		for range 3 {
			rng.Float32()
		}
		if planet == 3 {
			for _, site := range []string{"1719", "173a", "1758", "17a1", "17b2", "18cc"} {
				stops.check(t, site, rng.State())
				rng.Float32()
			}
		}
	}
}

func checkPopulation(t *testing.T, d observation, key string, second, cycles int) {
	t.Helper()
	checkPopulationFile(t, d, key, second, cycles, "civil", "963d90e773609e2bb6c5df875f68dd30ba89479b3d2a15a761913ae66adcb676")
}

func checkPopulationFile(t *testing.T, d observation, key string, second, cycles int, name, digest string) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + "_population.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
		t.Fatal("population controls", err)
	}
	var cases map[string]map[string]string
	if json.Unmarshal(b, &cases) != nil || len(cases[key]) != 6 {
		t.Fatal("missing population case")
	}
	d.Before = maps.Clone(d.Before)
	d.Before["YTDATA.DAT"] = bytes.Clone(d.Before["YTDATA.DAT"])
	ground := encode(5100000)
	copy(d.Before["YTDATA.DAT"][4149*RecordSize+77:], ground[:])
	row, err := ReplayCivilMaintenance(d.Before, second, cycles)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range cases[key] {
		if fmt.Sprintf("%x", sha256.Sum256(row.Files[name])) != want {
			t.Error("population", name)
		}
	}
}
