package qbmaint

import (
	"bytes"
	"fmt"
	"math"
)

// ReplayEvolvedOccupiedPlanets derives the retained occupied-combat child economy
// on days 307/308, with three homes and optional neutral Route Haven. It accepts
// modeled bytes/state and explicit planet clocks, and ends before mobile routing.
// Existing convergence/initial admission stays strict. Unsupported and late event
// paths return nil world/zero statistics without modifying input storage.
func ReplayEvolvedOccupiedPlanets(before []byte, in EvolvedPlanetInputs) ([]byte, EvolvedPlanetStats, error) {
	return replayOccupiedChildPlanets(before, in, occupiedChild, nil)
}

// ReplayGatewayPlanets applies the four-planet economy after gateway ports
// and before mobile routing. It accepts only the retained day 309 and 310 layouts.
// Days 311 and 312 require the private active-world replay path.
func ReplayGatewayPlanets(before []byte, in EvolvedPlanetInputs) ([]byte, EvolvedPlanetStats, error) {
	return replayOccupiedChildPlanets(before, in, gatewayChild, nil)
}

func replayOccupiedChildPlanets(before []byte, in EvolvedPlanetInputs, mode childMode, profile *gatewayScenario) ([]byte, EvolvedPlanetStats, error) {
	return scheduledPlanets(before, in, mode, profile, nil)
}

func scheduledPlanets(before []byte, in EvolvedPlanetInputs, mode childMode, profile *gatewayScenario, midnight *midnightTiming) ([]byte, EvolvedPlanetStats, error) {
	gateway := mode == gatewayChild
	context := "evolved occupied planets"
	if gateway {
		context = "gateway planets"
	}
	fail := func(s string) ([]byte, EvolvedPlanetStats, error) {
		return nil, EvolvedPlanetStats{}, fmt.Errorf("%s: %s", context, s)
	}
	if len(before) != WorldRecords*RecordSize || in.State > 0xffffff {
		return fail("world/state extent")
	}
	raw := func(r, o int) [4]byte { a := (r-1)*RecordSize + o; return [4]byte(before[a : a+4]) }
	get := func(r, o int) float64 { return portSingleValue(raw(r, o)) }
	for o, v := range map[int]int{53: 51, 57: 3051, 61: 4051, 93: 4151} {
		if get(1, o) != float64(v) {
			return fail("default geometry")
		}
	}
	for r := 2; r <= 51; r++ {
		if get(r, 85) != 0 && !(mode == activeChild && (r <= 4 || r == 44)) {
			return fail("active human player")
		}
	}
	prior := get(1, 81)
	if mode != occupiedChild {
		if prior != 308 && prior != 309 && !(mode == activeChild && (prior == 310 || prior == 311)) {
			return fail("unqualified gateway day")
		}
	} else if prior != 306 && prior != 307 {
		return fail("only occupied child days 307/308")
	}
	day := int(prior) + 1
	active := []int{4052, 4150, 4151}
	award := mode == activeChild && get(4115, 85) != 0
	prize := 0
	if mode == activeChild && day == 310 && get(4070, 85) != 0 {
		prize = 4070
		active = []int{4052, 4070, 4150, 4151}
	} else if award {
		active = []int{4052}
		if day >= 311 {
			for _, r := range []int{4087, 4095, 4098} {
				if get(r, 85) != 0 {
					prize = r
					active = append(active, r)
				}
			}
		}
		active = append(active, 4115, 4150, 4151)
	} else if gateway {
		active = []int{4052, 4054, 4150, 4151}
	} else if get(4053, 85) != 0 {
		active = []int{4052, 4053, 4150, 4151}
	}
	actual := []int{}
	for r := 4052; r <= 4151; r++ {
		if get(r, 85) != 0 {
			actual = append(actual, r)
		}
	}
	if len(actual) != len(active) || len(in.Clocks) != len(active) {
		return fail("complete active planet inventory")
	}
	names := map[int]string{4070: "T 's Planet", 4052: "The Wanderer", 4053: "Route Haven", 4054: "Gateway Cache", 4150: "Mercenary Base", 4151: "Xannoron"}
	owners := map[int]int{4070: 44, 4052: 0, 4053: 0, 4054: 0, 4150: -2, 4151: -1}
	if award {
		names[4115], owners[4115] = "R 's Planet", 3
		if day == 312 {
			names[4087], owners[4087] = "R 's Planet", 3
		}
		if day == 311 {
			if get(4095, 85) != 0 {
				names[4095], owners[4095] = "Q 's Planet", 2
			}
			if get(4098, 85) != 0 {
				names[4098], owners[4098] = "R 's Planet", 3
			}
		}
		if day >= 310 && get(2610, 93) == 64 {
			owners[4115] = 0
		}
	}
	if mode == mineChild {
		names[4053] = "Convergence Haven"
		owners[4053] = -1
	}
	if profile != nil {
		owners[4054] = profile.governor
	}

	for i, r := range active {
		c := in.Clocks[i]
		minute := portSingleValue(c.TimerMinutes)
		if actual[i] != r || c.Record != r || c.Day != midnight.productionDay(day, PortCount+i+1) || !validEconomyMinute(minute, midnight.lateAt(PortCount+i+1)) {
			return fail("ordered record/day clocks")
		}
		at := (r - 1) * RecordSize
		name := names[r]
		if get(r, 85) != float64(len(name)) || !bytes.Equal(before[at:at+41], []byte(fmt.Sprintf("%-41s", name))) || get(r, 73) != float64(owners[r]) {
			return fail("named planet and owner context")
		}
		last := prior
		if r == 4115 && day == 309 && get(r, 41) == 309 && get(r, 89) == minute {
			last = 309
		}
		if r == prize || r == 4115 && day == 310 && owners[r] == 3 {
			// Only the prior lottery profile inherits the configuration day.
			last = 11
		}
		if prior == 306 && (r == 4052 || r == 4150) {
			last = 296
		}
		if get(r, 41) != last || get(r, 89) < 0 || get(r, 89) >= 1 {
			return fail("source prior date/minute")
		}
		for _, o := range []int{57, 61, 65, 69, 77, 113, 117, 125, 129} {
			v := get(r, o)
			if v != 0 && v < math.Ldexp(1, -24) {
				return fail("positive assets below bounded numeric scale")
			}
		}
		crowded := mode == activeChild && r == 4150 && (prior == 309 && (get(r, 77) == 5000000 || get(r, 77) == 5100000) || (prior == 310 || prior == 311) && get(r, 77) <= 4300000)
		paired := mode == activeChild && prior == 309 && (r == 4052 || r == 4115 || r == 4151) && get(r, 77) == 5000000
		continuing := mode == activeChild && (prior == 310 || prior == 311) && (r == 4052 || r == 4151) && get(r, 77) <= 5000000
		if get(r, 77) < 0 || get(r, 77) > 600000 && !crowded && !paired && !continuing || get(r, 117) < 0 || get(r, 117) > 30000000 {
			return fail("bounded ground/bank")
		}
		for _, o := range []int{45, 49, 53} {
			if r == 4054 {
				if get(r, o) != prior-308 {
					return fail("gateway starting rates")
				}
			} else if get(r, o) < 1 || get(r, o) > 200000 && !(mode == activeChild && r == 4151 && get(r, o) <= 340000) {
				return fail("bounded cargo rates")
			}
		}
		for _, o := range []int{57, 61, 65, 69, 113, 125, 129} {
			if get(r, o) < 0 || get(r, o) > 10000000 {
				return fail("bounded nonnegative stocks")
			}
		}
		inherited := map[int]int{81: 305, 93: 4151, 97: 0, 101: 5, 105: 300, 109: 0, 121: 1000, 133: 0}
		if r == 4054 {
			if get(3051, 93) != 3 || get(r, 117) != 0 || get(r, 77) != 500000+(prior-308)*5000 {
				return fail("gateway sector, bank or ground")
			}
			if profile != nil {
				if raw(r, 129) != portSingleBytes(profile.stock) {
					return fail("gateway scenario stock")
				}
			} else if v := get(r, 129); v != 0 && v != 37 {
				return fail("gateway starting fighters")
			}
			for _, o := range []int{57, 61, 65, 69, 113, 125} {
				if get(r, o) != 0 {
					return fail("gateway starting resources")
				}
			}
		}
		if r == 4053 || r == 4054 {
			for o := range inherited {
				inherited[o] = 0
			}
		}
		for o, v := range inherited {
			if get(r, o) != float64(v) {
				return fail("inherited reserved fields")
			}
		}
		links := 0
		for sector := 1; sector <= 3000; sector++ {
			if get(51+sector, 93) == float64(r-4051) {
				links++
			}
		}
		if links != 1 {
			return fail("unique physical planet link")
		}
	}
	return runPlanetEconomy(before, in, context, mode == activeChild)
}
