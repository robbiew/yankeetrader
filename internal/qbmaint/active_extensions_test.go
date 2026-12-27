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

func checkpoint(t *testing.T, key string) observation {
	t.Helper()
	return readCheckpoint(t, "active", key, "223dc912a24dc531ac6b0f546ec24c8725bd0de91d739ecb7fcb75b4ca015ba7")
}
func readCheckpoint(t *testing.T, name, key, digest string) observation {
	t.Helper()
	raw, e := os.ReadFile("testdata/" + name + "_checkpoints.json")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		t.Fatal("checkpoint file changed")
	}
	var data map[string]map[string]map[string][]byte
	if e = json.Unmarshal(raw, &data); e != nil {
		t.Fatal(e)
	}
	return observation{Traces: data[key]}
}

func extensions(t *testing.T) map[string]observation {
	t.Helper()
	return readObservations(t, "active_extensions", "e02038401f35e0264fa3340fe066dc6363a03f675b074a4ac4c98eb6f4643f00")
}

func TestCombatChain(t *testing.T) {
	data := extensions(t)
	for _, k := range []string{"solo", "pair"} {
		t.Run(k, func(t *testing.T) { checkChain(t, data, k) })
	}
}

func TestLotteryTickBoundary(t *testing.T) {
	data := extensions(t)
	w, old, side := activeCapture(t, "maintenance-lottery", "lottery-all-clock-0")
	for cycles, tick := range map[int]int{195500: 3591, 195700: 3592, 196000: 3593, 200000: 3604} {
		d := data[fmt.Sprint(cycles)]
		exactActive(t, "input", w, d.Before["YTDATA.DAT"])
		block, err := ReplayLotteryPorts(w, tick)
		if err != nil {
			t.Fatal(err)
		}
		got := d.After["YTDATA.DAT"]
		exactActive(t, fmt.Sprint(cycles), block, got[PortStart:PortStart+PortCount*RecordSize])
		if tick == 3592 {
			exactActive(t, "historical world", got, old)
		}
		if tick == 3592 || tick == 3604 {
			stops := checkpoint(t, fmt.Sprint(cycles))
			first := portSingleBytes(.05)
			if tick == 3592 {
				first = portSingleBytes(.10)
			}
			if [4]byte(stops.sample(t, "7900-2-26")) != portSingleBytes(.05) {
				t.Fatal("top clock")
			}
			for _, key := range []string{"7946-1-26", "7900-3-26", "7900-4-26"} {
				exactActive(t, key, stops.sample(t, key), first[:])
			}
			schedule := midnightLottery()
			schedule.First = first
			replay, e := ReplayPlayerLottery(w, schedule)
			if e != nil {
				t.Fatal(e)
			}
			exactActive(t, "route report", replay.News, d.After["YTNEWS.DAT"])
			for k, b := range side {
				if k == "YTNEWS.DAT" && tick == 3592 {
					if bytes.Equal(b, d.After[k]) {
						t.Fatal("expected route timing difference")
					}
					continue
				}
				exactActive(t, k, d.After[k], b)
			}
		}
		if tick == 3604 {
			exactActive(t, "repeat", got, observations(t)["lottery-all-clock-0"].After["YTDATA.DAT"])
		}
	}
	for _, bad := range []int{3051, 4052} {
		if v, e := ReplayLotteryPorts(w, bad); v != nil || e == nil {
			t.Fatal("accepted tick", bad)
		}
	}
}

func TestLotteryGrowth(t *testing.T) {
	w, _, _ := activeCapture(t, "maintenance-lottery", "lottery-all-clock-0")
	original := bytes.Clone(w)
	d := extensions(t)["growth"]
	parent := observations(t)["lottery-all-clock-0"]
	if !maps.EqualFunc(parent.After, d.Before, bytes.Equal) {
		t.Fatal("lottery handoff")
	}
	g, e := ReplayLotteryGrowth(w)
	if e != nil {
		t.Fatal(e)
	}
	if g.Award.Slot != 45 || g.Award.Winner != 12 {
		t.Fatal("unexpected award", g.Award.Slot, g.Award.Winner)
	}
	at := 4095 * RecordSize
	exactActive(t, "inherited award", g.Award.Planet, d.Before["YTDATA.DAT"][at:at+RecordSize])
	exactActive(t, "day 299 growth", g.Next, d.After["YTDATA.DAT"][at:at+RecordSize])
	stops := checkpoint(t, "growth")
	if g.BeforeGrowth != binary.LittleEndian.Uint32(stops.sample(t, "16a9-3-564")) || g.AfterGrowth != binary.LittleEndian.Uint32(stops.sample(t, "16a9-4-564")) {
		t.Fatal("native award RNG mismatch")
	}
	d.check(t, "8d", 0xa90a05)
	// Three event draws on each of two earlier planets, the award, then both bases.
	rng := qbrng.New(0xa90a05)
	for i := 1; i <= 15; i++ {
		rng.Float32()
		if i == 6 && rng.State() != g.BeforeGrowth || i == 9 && rng.State() != g.AfterGrowth {
			t.Fatal("award RNG", i)
		}
	}
	d.check(t, "7900", rng.State())
	exactActive(t, "unchanged input", w, original)
	w[0] ^= 1
	if _, e := ReplayLotteryGrowth(w); e == nil {
		t.Fatal("unknown world")
	}
	if v, e := ReplayLotteryPorts(w, 3592); e == nil || v != nil {
		t.Fatal("unknown ports")
	}
}

func TestActiveEstate(t *testing.T) {
	d := readObservations(t, "active_estate", "1dbea5e34a185b16a97514cfc7f02b26f18f27c6a3afb0888e9853f299687052")
	checkChain(t, d, "estate")
}

func TestActiveTeams(t *testing.T) {
	d := readObservations(t, "active_teams", "57c627bda5dcd1d6dd4ce9a45a64a1cd218ba9310af472ce54d21b26f5c95e19")
	checkChain(t, d, "teams")
}
