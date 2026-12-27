package qbmaint

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestGatewayChains(t *testing.T) {
	prefix := occupiedChainLoad(t)
	var d struct {
		Schedules map[string]occupiedChainDay
		Cases     []struct {
			Case, Observation string
			Days              []struct {
				Schedule string
				Draws    int
				Final    uint32            `json:"final_state"`
				Files    map[string]string `json:"expected_files"`
			}
		}
	}
	raw, e := os.ReadFile("testdata/gateway_chains.json")
	if e != nil || json.Unmarshal(raw, &d) != nil || len(d.Cases) != 132 {
		t.Fatal("inventory", e)
	}
	seen := map[string]bool{}
	selected, skipped := 0, 0
	for _, c := range d.Cases {
		key := c.Case + "/" + c.Observation
		t.Run(key, func(t *testing.T) {
			if seen[key] {
				t.Fatal("duplicate")
			}
			seen[key] = true
			i := slices.IndexFunc(prefix.Cases, func(p occupiedChainCase) bool { return p.Name == "route-mercenary-100000/"+c.Observation })
			if i < 0 {
				t.Fatal("missing original")
			}
			p := prefix.Cases[i]
			p.Days = slices.Clone(p.Days)
			for _, v := range c.Days {
				p.Days = append(p.Days, d.Schedules[v.Schedule])
			}
			before, days := occupiedChainInputs(t, prefix, p)
			rows, err := ReplayGatewayChain(before, c.Case, days)
			if err != nil || len(rows) != len(days) {
				t.Fatal(err)
			}
			if c.Observation == "observed-a" {
				// A late error cannot leak even the three already-computed days.
				bad := slices.Clone(days)
				bad[len(bad)-1].Reports.ScoreClock = "00:00:59"
				if out, e := ReplayGatewayChain(before, c.Case, bad); e == nil || out != nil {
					t.Fatal("partial chain")
				}
				for n, h := range p.Initial {
					if digest(before[n]) != h {
						t.Fatal("input mutation")
					}
				}
			}
			for j, row := range rows {
				want := p.Days[j].Expected
				if j >= 3 {
					v := c.Days[j-3]
					want = v.Files
					if row.LotteryCandidate != 0 {
						selected++
					} else {
						skipped++
					}
					conditional := slices.ContainsFunc(p.Days[j].Tail, func(h occupiedChainClock) bool { return h.Caller == 0x53b4 })
					if conditional != (row.LotteryCandidate != 0) {
						t.Fatal("conditional lottery call")
					}
					if row.FinalState != v.Final || row.Draws != v.Draws {
						t.Errorf("day %d state %x/%x draws %d/%d", row.Day, row.FinalState, v.Final, row.Draws, v.Draws)
					}
				}
				if len(row.Files) != 6 || len(want) != 6 {
					t.Fatal("six files required")
				}
				for n, b := range row.Files {
					if digest(b) != want[n] {
						t.Errorf("day %d %s mismatch", row.Day, n)
					}
				}
			}
			// Journal rotation must copy into independent output slices.
			rows[2].Files["YTNEWS.DAT"][0] ^= 1
			if digest(rows[3].Files["YTYNEWS.DAT"]) != c.Days[0].Files["YTYNEWS.DAT"] {
				t.Fatal("shared journal storage")
			}
		})
	}
	if selected != 57 || skipped != 105 {
		t.Fatal("child lottery inventory", selected, skipped)
	}
	if len(seen) != len(gatewayCases)*3 {
		t.Fatal("scenario coverage")
	}
}

func TestGatewayLotteryClockConsumption(t *testing.T) {
	h := []ContinuationClock{{Family: 1, Caller: 0x53b4, Timer: encode(2)}}
	selected, skipped := false, false
	for state := uint32(0); state < 64; state++ {
		_, draws, candidate, e := gatewayLottery(state, nil)
		if e == nil {
			skipped = true
			if draws != 1 || candidate != 0 {
				t.Fatal("skipped selection")
			}
			if _, _, _, err := gatewayLottery(state, h); err == nil {
				t.Fatal("accepted surplus clock")
			}
			continue
		}
		selected = true
		_, draws, candidate, e = gatewayLottery(state, h)
		if e != nil || draws != 2 || candidate < 2 || candidate > 51 {
			t.Fatal("conditional selection", e)
		}
		for _, bad := range []ContinuationClock{{Family: 2, Caller: 0x53b4}, {Family: 1, Caller: 0x48cf}, {Family: 1, Caller: 0x53b4, Timer: encode(60)}} {
			if _, _, _, err := gatewayLottery(state, []ContinuationClock{bad}); err == nil {
				t.Fatal("bad clock")
			}
		}
	}
	if !selected || !skipped {
		t.Fatal("missing lottery branch")
	}
}
