package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"strconv"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func TestActiveCivilChain(t *testing.T) {
	checkCivilChain(t, "civil_next", "ad94498dc0c951aeada85fa533ab5867a8346f9db50d3106454cf4a72ff95660", "1a9322e758cf368e14871dd2262c9e77196485d80b8d0cd5af0776aa1a1d4966", map[string]string{
		"100000": "5ed5095db817e14e2262a1d27258583586127996749d73fa39790ce33614aa33",
		"2":      "32dde16c5e62e43ad3228b3d310cdc6330f2406d71f62839a1c51c48830865e6",
		"200000": "8ebc0b1fac03e88c04d241e61d1d2a6c451f8e45965445341e4d757b1d55d0e7",
		"3":      "2dff986c6c40d6e061e364d9e4da0a3be25f27c50d0373ff99704c486f8268b4",
		"4":      "fab9a39aa7569cf02f17271894eb3c8c899e8fa00b950f14c4b0dc7fab7194fa",
		"400000": "63636526d20756b2fadc57716245c30881c6e89344bbde84e6ae7d24044bdb8e",
	})
}

func checkCivilChain(t *testing.T, suite, populationHash, checkpointHash string, archives map[string]string) {
	t.Helper()
	original := readObservations(t, "lifecycle_s501", "c01ac014719b322bf16019a3bcb33598beb837664a9be7055e8623efb0e1d03e")["309"].After
	raw, err := os.ReadFile("testdata/" + suite + "_population.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != populationHash {
		t.Fatal("population archive", err)
	}
	var hashes map[string]map[string]string
	if json.Unmarshal(raw, &hashes) != nil || len(hashes) != len(archives) {
		t.Fatal("population cases")
	}
	for key, digest := range archives {
		t.Run(key, func(t *testing.T) {
			second, cycles := 3, 2000000
			n, err := strconv.Atoi(key)
			if err != nil {
				t.Fatal(err)
			}
			if n < 5 {
				second = n
			} else {
				cycles = n
			}
			archiveKey := key
			if cycles == 374500 {
				archiveKey = "375000"
			}
			d := readObservations(t, suite+"_"+archiveKey, digest)["311"]
			if len(hashes[key]) != 6 {
				t.Fatal("missing secondary outputs")
			}
			for _, population := range []int{5000000, 5100000} {
				input := maps.Clone(original)
				input["YTDATA.DAT"] = bytes.Clone(original["YTDATA.DAT"])
				ground := encode(population)
				copy(input["YTDATA.DAT"][4149*RecordSize+77:], ground[:])
				prior, _ := activeFingerprint(input)
				days, err := ReplayCivilChain(input, second, cycles)
				if err != nil || len(days) != 2 {
					t.Fatal(err)
				}
				after, _ := activeFingerprint(input)
				if after != prior || days[0].Day != 310 || days[1].Day != 311 || len(days[1].Files) != 6 {
					t.Fatal("mutation or incomplete chain")
				}
				row := days[1]
				if population == 5100000 {
					for name, b := range row.Files {
						if fmt.Sprintf("%x", sha256.Sum256(b)) != hashes[key][name] {
							t.Error("second population", name)
						}
					}
					continue
				}
				if !maps.EqualFunc(days[0].Files, d.Before, bytes.Equal) || len(d.After) != 6 {
					t.Fatal("discontinuous day")
				}
				for name, b := range d.After {
					exactActive(t, name, row.Files[name], b)
				}
				verifyCivilPhases(t, d, row)
				stops := readCheckpoint(t, suite, key, checkpointHash)
				if key == "2" || key == "3" {
					rng := qbrng.New(row.Startup)
					for planet := 1; planet <= 5; planet++ {
						if rng.State() != binary.LittleEndian.Uint32(stops.sample(t, fmt.Sprintf("16a9-%d-564", planet))) {
							t.Fatal("planet gate", planet)
						}
						for range 3 {
							rng.Float32()
						}
					}
				} else {
					verifyEvent(t, stops, row)
				}
				if cycles != 2000000 {
					stops.check(t, "632e", row.BeforePlanetGate)
					r := qbrng.New(row.BeforePlanetDamage)
					for _, site := range []string{"6351", "6383", "63ae"} {
						stops.check(t, site, r.State())
						r.Float32()
					}
					for _, site := range []string{"632e", "6351", "6383", "63ae"} {
						want := row.DamageRounds
						if site == "632e" {
							want = row.PlanetRounds
						}
						b := stops.sample(t, site+"-65535-564")
						if 65535-int(binary.LittleEndian.Uint16(b)) != want {
							t.Fatal("rounds", site, want)
						}
					}
				}
			}
			if days, err := ReplayCivilChain(d.Before, second, cycles); err == nil || days != nil {
				t.Fatal("accepted intermediate input")
			}
		})
	}
}
