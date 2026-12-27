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

func TestActivePairedOutbreaks(t *testing.T) {
	base := readObservations(t, "lifecycle_s501", "c01ac014719b322bf16019a3bcb33598beb837664a9be7055e8623efb0e1d03e")["309"].After
	hashes, err := os.ReadFile("testdata/outbreaks_hashes.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(hashes)) != "59001502e6b6607a7ccdc2ae85c72935ff1a4807c9d721b677d9f0ed32ff7a09" {
		t.Fatal("changed controls", err)
	}
	var expected map[string]map[string]string
	if json.Unmarshal(hashes, &expected) != nil || len(expected) != 5 {
		t.Fatal("missing cases")
	}
	for i, digest := range []string{
		"7ace46e6025a41c085d0052f72a8f1caa68309846f6a93b057c12b9753d07aa4",
		"7df90e950fb055115e81617cd311c466aa7fb684d84aeb5764112a25734a8af0",
		"ee3e60cceb7011ca57859dc497fdb5570b68c5d2e9bcccace4f118786597e072",
	} {
		second := i + 2
		wanderer := readObservations(t, fmt.Sprintf("outbreaks_%d", second), digest)["310"]
		for _, record := range []int{4052, 4115, 4151} {
			key := fmt.Sprintf("%d-%d", record, second)
			t.Run(key, func(t *testing.T) {
				f := maps.Clone(base)
				w := bytes.Clone(base["YTDATA.DAT"])
				f["YTDATA.DAT"] = w
				ground := encode(5000000)
				for _, r := range []int{record, 4150} {
					copy(w[(r-1)*RecordSize+77:], ground[:])
				}
				before, _ := activeFingerprint(f)
				row, err := ReplayPairedOutbreaks(f, second)
				if err != nil {
					t.Fatal(err)
				}
				after, _ := activeFingerprint(f)
				if before != after || len(row.Files) != 6 {
					t.Fatal("partial result or input mutation")
				}
				if record == 4052 || key == "4115-2" {
					d := wanderer
					if key == "4115-2" {
						d = readObservations(t, "outbreaks_4115-2", "5f1f7774d900a774e8052c768d469fafa56aac361e08e8ed6e59ed25b9fe89d3")["310"]
					}
					if !maps.EqualFunc(f, d.Before, bytes.Equal) {
						t.Fatal("input mismatch")
					}
					for name, b := range row.Files {
						exactActive(t, name, b, d.After[name])
					}
					verifyCivilPhases(t, d, row)
				} else {
					for name, b := range row.Files {
						if fmt.Sprintf("%x", sha256.Sum256(b)) != expected[key][name] {
							t.Error(name)
						}
					}
				}
				stops := readCheckpoint(t, "outbreaks", key, "adc7a1bc2ac7e8d6527ebdc8f15f90db42ba69c0e03cbaacfd3720be4d2f47bf")
				check := func(site string, n int, state uint32) {
					if binary.LittleEndian.Uint32(stops.sample(t, fmt.Sprintf("%s-%d-564", site, n))) != state {
						t.Fatalf("%s draw %d", site, n)
					}
				}
				rng := qbrng.New(row.Startup)
				count := 0
				for j, r := range []int{4052, 4115, 4150, 4151} {
					check("16a9", j+1, rng.State())
					for range 3 {
						rng.Float32()
					}
					if r == 4150 || r == record && !(record == 4115 && second == 4) {
						count++
						for _, site := range []string{"1719", "173a", "1758", "17a1", "17b2", "18cc"} {
							check(site, count, rng.State())
							rng.Float32()
						}
					}
				}
				if bytes.Count(row.Files["YTNEWS.DAT"], []byte("CIVIL WAR")) != count {
					t.Fatal("missing or repeated report")
				}
				w[0] ^= 1
				if out, e := ReplayPairedOutbreaks(f, second); e == nil || out.Files != nil {
					t.Fatal("accepted changed world")
				}
			})
		}
	}
}
