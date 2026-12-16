package qbmaint

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestSurvivorChains(t *testing.T) {
	var cases []struct {
		Profile, Prefix, Observation string
		Days                         []occupiedChainDay
		Hashes                       []map[string]string
		States                       []uint32
		Draws                        []int
	}
	b, err := os.ReadFile("testdata/survivor_chains.json")
	if err != nil || json.Unmarshal(b, &cases) != nil || len(cases) != 12 {
		t.Fatal("fixture", err)
	}
	prefix := occupiedChainLoad(t)
	seen := map[string]bool{}
	for _, c := range cases {
		key := c.Profile + "/" + c.Observation
		if seen[key] || len(c.States) != 5 || len(c.Draws) != 5 || len(c.Hashes) != 5 {
			t.Fatal("invalid chain inventory", key)
		}
		seen[key] = true
		t.Run(c.Profile+"/"+c.Observation, func(t *testing.T) {
			var before map[string][]byte
			var days []EvolvedOccupiedDayInputs
			if c.Profile == "mine-survivor" {
				orig, first, _ := convergenceRecipe(t, c.Observation)
				before = orig
				days = append(days, EvolvedOccupiedDayInputs(first[0]))
			} else {
				i := slices.IndexFunc(prefix.Cases, func(p occupiedChainCase) bool { return p.Name == c.Prefix+"/"+c.Observation })
				if i < 0 {
					t.Fatal("prefix")
				}
				before, days = occupiedChainInputs(t, prefix, prefix.Cases[i])
			}
			_, extra := occupiedChainInputs(t, prefix, occupiedChainCase{Days: c.Days})
			days = append(days, extra...)
			rows, err := ReplaySurvivorChain(before, days)
			if err != nil || len(rows) != 5 {
				t.Fatal(err)
			}
			for i, r := range rows {
				if r.Day != 306+i || r.FinalState != c.States[i] || r.Draws != c.Draws[i] || len(r.Files) != 6 {
					t.Errorf("day %d receipt", i+1)
				}
				for n, v := range r.Files {
					if digest(v) != c.Hashes[i][n] {
						t.Errorf("day %d %s", i+1, n)
					}
				}
			}
			if c.Profile == "mine-survivor" {
				bad := slices.Clone(days)
				bad[1].Reports.NewsClock = "00:00:00"
				if out, e := ReplaySurvivorChain(before, bad); e == nil || out != nil {
					t.Fatal("wrong mine prefix")
				}
				bad = slices.Clone(days)
				bad[2].HomeHelpers = slices.Clone(days[2].HomeHelpers)
				for j, h := range bad[2].HomeHelpers {
					if h.Caller == 0x7312 {
						bad[2].HomeHelpers[j].Caller++
					}
				}
				if out, e := ReplaySurvivorChain(before, bad); e == nil || out != nil {
					t.Fatal("wrong mine caller")
				}
			}
			days[4].Reports.ScoreClock = "00:00:01"
			if out, e := ReplaySurvivorChain(before, days); e == nil || out != nil {
				t.Fatal("late error returned partial output")
			}
		})
	}
}
