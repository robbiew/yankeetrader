package qbmaint

import (
	"bytes"
	"fmt"

	"github.com/robbiew/yankeetrader/internal/qbplayer"
	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// EvolvedOccupiedMobileStats describes calculated child routing, not native endpoints.
type EvolvedOccupiedMobileStats struct {
	arrival                                         leaderArrival
	firstGate, firstDamage                          uint32
	rounds, damageRounds                            int
	BeforeCandidate, BeforeGround, BeforeSecondShip uint32
	BeforeTop, BeforeScan, BeforeFighters           uint32

	ShipRadio                             []byte
	ShipLosses, EstateForce, Regeneration int
	ContinuationStats
	Entered                                [][]int
	Events                                 []OccupiedCombatEvent
	FatalMineSector, MineLosses, MineForce int
}

// ReplayEvolvedOccupiedHomeMobile admits the retained day-307/308 existing homes
// and optional Route Haven. Only measured fatal ordinary ground encounters are
// integrated; entered mines/foreign defenses and other assaults fail atomically.
// It ends before the Mercenary/lottery tail and accepts no captured endpoints.
func ReplayEvolvedOccupiedHomeMobile(before []byte, in ContinuationInputs) ([]byte, EvolvedOccupiedMobileStats, error) {
	return replayOccupiedHomeMobile(before, in, occupiedChild, nil)
}

// ReplayGatewayHomeMobile continues the day 309/310 gateway planet output up
// to Mercenary movement. A physical guard at the cache is outside the group
// pointers. Only fatal, unscreened Wanderer and Base assaults are modeled.
func ReplayGatewayHomeMobile(before []byte, in ContinuationInputs) ([]byte, EvolvedOccupiedMobileStats, error) {
	return replayOccupiedHomeMobile(before, in, gatewayChild, nil)
}

func replayOccupiedHomeMobile(before []byte, in ContinuationInputs, mode childMode, profile *gatewayScenario) ([]byte, EvolvedOccupiedMobileStats, error) {
	return replayScheduledMobile(before, in, mode, profile, mixedTiming{})
}

func replayScheduledMobile(before []byte, in ContinuationInputs, mode childMode, profile *gatewayScenario, timing mixedTiming) ([]byte, EvolvedOccupiedMobileStats, error) {
	gateway := mode == gatewayChild
	context, firstDay, ordinarySlot := "evolved occupied mobile", 307, 2
	if mode != occupiedChild {
		firstDay = 309
	}
	if gateway {
		context, firstDay, ordinarySlot = "gateway mobile", 309, 3
	}
	fail := func(s string) ([]byte, EvolvedOccupiedMobileStats, error) {
		return nil, EvolvedOccupiedMobileStats{}, fmt.Errorf("%s: %s", context, s)
	}
	budget := timing.budget
	aggregate := budget != nil && budget.award == nil
	mixed := mode == activeChild && (budget != nil || timing.firstLate > 0 || len(timing.helperTicks[0]) > 0)
	if len(before) != WorldRecords*RecordSize || in.State > 0xffffff || len(in.Helpers) > 256 || mixed != (len(in.Helpers) == 0) {
		return fail("world/state/clock extent")
	}
	work := bytes.Clone(before)
	raw := func(r, o int) [4]byte { a := (r-1)*RecordSize + o; return [4]byte(work[a : a+4]) }
	get := func(r, o int) int {
		n, ok := integer(raw(r, o))
		if !ok {
			return -999999
		}
		return n
	}
	number := func(r, o int) float64 { return portSingleValue(raw(r, o)) }
	putraw := func(r, o int, b [4]byte) { a := (r-1)*RecordSize + o; copy(work[a:a+4], b[:]) }
	put := func(r, o, n int) { putraw(r, o, encode(n)) }
	for o, n := range map[int]int{53: 51, 57: 3051, 61: 4051, 93: 4151} {
		if get(1, o) != n {
			return fail("default geometry")
		}
	}
	day := get(1, 81) + 1
	if day != firstDay && day != firstDay+1 && !(mode == mineChild && day == 308) && !(mixed && (day == 311 || day == 312)) {
		return fail("post-economy existing-home day")
	}
	for r := 2; r <= 51; r++ {
		if number(r, 85) != 0 && !(mode == activeChild && (r <= 4 || r == 44)) {
			return fail("active human player")
		}
	}
	for r := 3052; r <= 4051; r++ {
		if number(r, 89) != 0 && !((mode == hiringChild || mode == activeChild) && r == 3053 && validHiringBalance(day, number(r, 89))) {
			return fail("tax-funded hiring")
		}
	}
	revenge := mode == activeChild && get(72, 105) == 2 && get(2, 57) > 7
	if number(72, 105) != 0 && !revenge {
		return fail("pending revenge")
	}
	names := map[int]string{4052: "The Wanderer", 4150: "Mercenary Base", 4151: "Xannoron"}
	owners := map[int]int{4052: 0, 4150: -2, 4151: -1}
	if gateway {
		names[4054] = "Gateway Cache"
	} else {
		names[4053] = "Route Haven"
	}
	owners[4051+ordinarySlot] = 0
	award := mode == activeChild && get(4115, 85) != 0
	if mode == activeChild && day == 310 && get(4070, 85) != 0 {
		ordinarySlot = 19
		names[4070], owners[4070] = "T 's Planet", 44
	} else if award {
		ordinarySlot = 64
		names[4115], owners[4115] = "R 's Planet", 3
		if day == 312 && get(4087, 85) != 0 {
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
	physicalLimit, mercLimit := 110000, 100000
	largeGarrison := mixed && day == 312 && get(605, 81) == 218587 && get(605, 85) == -2 && get(605, 93) == 1
	if largeGarrison {
		physicalLimit += 218587
	}
	if mode == mineChild {
		names[4053] = "Convergence Haven"
		owners[4053] = -1
	}
	if profile != nil {
		owners[4054] = profile.governor
		physicalLimit, mercLimit = 410000, 400000
	}
	planetOrdinal := PortCount
	for r := 4052; r <= 4151; r++ {
		name, active := names[r]
		if r == 4053 && number(r, 85) == 0 {
			active = false
		}
		if !active {
			if number(r, 85) != 0 {
				return fail("unknown active planet")
			}
			continue
		}
		at := (r - 1) * RecordSize
		planetOrdinal++
		if get(r, 85) != len(name) || !bytes.Equal(work[at:at+41], append([]byte(name), bytes.Repeat([]byte{' '}, 41-len(name))...)) || get(r, 73) != owners[r] || get(r, 41) != timing.midnight.productionDay(day, planetOrdinal) {
			return fail("existing named post-economy homes required")
		}
		if number(r, 117) < 0 || number(r, 117) > 33000000 {
			return fail("bounded existing bank")
		}
	}
	ground := get(4151, 77)
	civilHome := mode == activeChild && (day >= 310 && day <= 312) && (ground < 0 || ground > 600000) && number(4151, 77) > 0 && number(4151, 77) <= 5100000
	if !civilHome && (ground < 0 || ground > 600000) {
		return fail("bounded whole Xannoron ground")
	}
	hq := get(1, 117)
	if hq < 8 || hq > 3000 || get(52, 105) != hq {
		return fail("tracked HQ")
	}
	var warps [3001][6]int
	links := map[int][]int{}
	total := 0
	physicalTotal, mercenaries := 0, 0
	for s := 1; s <= 3000; s++ {
		r := 51 + s
		force, owner, link, mine := get(r, 81), get(r, 85), get(r, 93), get(r, 129)
		deployment := mode == activeChild && activeDeployment(s, owner, force)
		unknownOwner := owner != -1 && owner != -2 && owner != 0 && !deployment
		unknownNeutral := owner == 0 && force != 37 && !(profile != nil && s == 3000 && force == profile.guard)
		if force < 0 || force > 100000 && !(largeGarrison && s == 554) || force > 0 && (unknownOwner || unknownNeutral) {
			return fail("bounded physical factions")
		}
		physicalTotal += force
		if owner == -1 {
			total += force
		} else if owner == -2 {
			mercenaries += force
		}

		if link < -1 || link > 100 || link > 0 && link != 1 && link != ordinarySlot && link != 99 && link != 100 && !(award && day == 312 && link == 36 && s == 2033) && !(award && day == 311 && (link == 44 && s == 1344 || link == 47 && s == 547)) {
			return fail("known planet links")
		}
		if link > 0 {
			links[link] = append(links[link], s)
		}
		if mine < 0 || mine > 1000000 {
			return fail("bounded whole mine counts")
		}
		for j := 0; j < 6; j++ {
			n := get(r, 41+4*j)
			if n < 0 || n > 3000 {
				return fail("bounded integer warps")
			}
			warps[s][j] = n
		}
	}
	if total < 1 || total > 10000 || physicalTotal > physicalLimit || get(51+hq, 85) != -1 || get(51+hq, 81) < 1 {
		return fail("conserved physical HQ force")
	}
	for _, slot := range []int{1, 99, 100} {
		if len(links[slot]) != 1 {
			return fail("one existing home link")
		}
	}
	// The gateway guard is outside the pointer cache, including surviving defenders on day 310.
	gatewayGuard := 0
	if gateway {
		if len(links[3]) != 1 || links[3][0] != 3000 || number(4054, 117) != 0 || mercenaries > mercLimit {
			return fail("gateway layout, bank or Mercenary total")
		}
		stock, force, owner, mines := get(4054, 129), get(3051, 81), get(3051, 85), get(3051, 129)
		if force == 0 && owner != 0 {
			return fail("empty gateway owner")
		}
		if profile != nil {
			if day == 309 {
				if raw(4054, 129) != portSingleBytes(profile.stock) || force != profile.guard || owner != profile.owner || mines != profile.mines || get(4054, 77) != 505000 {
					return fail("gateway scenario layout")
				}
			} else if profile.family != "defender_stock" || owner != -1 || mines != 0 || get(4054, 77) != 510050 {
				return fail("surviving gateway defenders")
			}
			if owner == -1 {
				gatewayGuard = force
			}
		} else if day == 309 {
			if get(4054, 77) != 505000 || (stock != 0 && stock != 37) || (mines != 0 && mines != 1 && mines != 3) || (stock == 0 && (mines != 0 || force != 0)) {
				return fail("first gateway stock or mines")
			}
			if force != 0 {
				if force != 37 || owner != -1 || mines > 1 {
					return fail("gateway guard")
				}
				gatewayGuard = force
			}
		} else {
			// After pickup, Mercenaries occupy the cache and only new stock remains.
			occupied := stock == 3 && owner == -2 && force > 0 && mines == 0
			vacant := stock == 40 && force == 0 && owner == 0 && (mines == 0 || mines == 2)
			if get(4054, 77) != 510050 || !(occupied || vacant) {
				return fail("second gateway stock or occupants")
			}
		}
	} else if ordinarySlot == 19 {
		if len(links[19]) != 1 || links[19][0] != 1957 {
			return fail("combined award link")
		}
	} else if award {
		expected := 2559
		if day == 310 && owners[4115] == 3 {
			expected = 2507
		}
		if len(links[64]) != 1 || links[64][0] != expected {
			return fail("award link")
		}
	} else if number(4053, 85) != 0 {
		if len(links[2]) != 1 {
			return fail("one Route Haven link")
		}
	} else if len(links[2]) != 0 {
		return fail("inactive ordinary link")
	}
	if links[100][0] != hq {
		return fail("existing Xannoron at HQ")
	}
	for _, c := range in.Helpers {
		v := portSingleValue(c.Timer)
		if (c.Family != 1 && c.Family != 2) || v < 0 || v >= 86400 {
			return fail("typed bounded helper TIMER")
		}
	}
	stats := EvolvedOccupiedMobileStats{ContinuationStats: ContinuationStats{InitialState: in.State}}
	stats.BaseSector = links[99][0]
	// Cache ownership is consumed once per physical sector, before pair cleanup.
	consumed := map[int]bool{}
	for g := 0; g < 20; g++ {
		s := get(52+g, 105)
		if s < 0 || s > 3000 {
			return fail("bounded group pointer")
		}
		if gateway && s == 3000 {
			return fail("gateway outside group cache")
		}
		stats.Cache[g].Sector = s
		if s > 0 && !consumed[s] && get(51+s, 85) == -1 {
			stats.Cache[g].Strength = get(51+s, 81)
			consumed[s] = true
			stats.ClearedSectors = append(stats.ClearedSectors, s)
		}
	}
	for i := 0; i < 19; i++ {
		for j := i + 1; j < 20; j++ {
			if stats.Cache[i].Sector == stats.Cache[j].Sector {
				stats.Cache[j].Sector = 0
				stats.Cache[i].Strength += stats.Cache[j].Strength
				stats.Cache[j].Strength = 0
			}
		}
	}
	cacheTotal := 0
	for i, c := range stats.Cache {
		if c.Sector < 1 || c.Strength < 1 {
			stats.Cache[i] = MobileGroup{}
		}
		cacheTotal += stats.Cache[i].Strength
	}
	if cacheTotal+gatewayGuard != total || stats.Cache[0].Sector != hq || stats.Cache[0].Strength < 1 {
		return fail("complete conserved normalized cache")
	}
	rng := qbrng.New(in.State)
	index := 0
	var calls [3]int
	draw := func(bound int) int { stats.Draws++; return int(float32(rng.Float32()*float32(bound))) + 1 }
	helper := func(family int, caller uint16, bound int) (int, error) {
		// The reinforced player raises the day-310 allocation pool above 10,000.
		largePool := mixed && day == 310 && caller == 0x31a3 && get(2415, 81) == 97437 && bound <= 30000
		if (!mixed && index >= len(in.Helpers)) || index >= 512 || bound < 1 || (bound > 10000 && !largePool) {
			return 0, fmt.Errorf("helper exhaustion or bound")
		}
		var c ContinuationClock
		if budget != nil && budget.award != nil {
			at, err := budget.award.next(family, caller)
			if err != nil {
				return 0, err
			}
			budget.cycles = at
			budget.positions = append(budget.positions, at)
			budget.reportStart = budget.award.report
			c = ContinuationClock{family, caller, budget.read()}
		} else if budget != nil {
			c = ContinuationClock{family, caller, budget.timer(caller)}
		} else if mixed {
			calls[family]++
			c = ContinuationClock{family, caller, timing.timer(family, calls[family])}
		} else {
			c = in.Helpers[index]
		}
		if c.Family != family || c.Caller != caller {
			return 0, fmt.Errorf("helper chronology index %d got %x need %x state %x", index, c.Caller, caller, rng.State())
		}
		index++
		old := rng.State()
		rng.RandomizeMBF(c.Timer)
		stats.Seeds = append(stats.Seeds, ContinuationSeed{Clock: c, OldState: old, SeededState: rng.State()})
		n := draw(bound)
		if family == 2 {
			for j := 0; j < 3; j++ {
				n = draw(n)
			}
		}
		return n, nil
	}
	if aggregate {
		budget.cycles += 3090 * int64(links[1][0])
	}
	put(51+links[1][0], 93, 0)
	accepted := false
	for attempt := 0; attempt < 64; attempt++ {
		s, e := helper(1, 0x1f88, 3000)
		if e != nil {
			return fail(e.Error())
		}
		stats.WandererAttempts = append(stats.WandererAttempts, s)
		if get(51+s, 93) <= 0 {
			stats.WandererSector = s
			accepted = true
			break
		}
	}
	if !accepted {
		return fail("Wanderer placement guard")
	}
	put(51+stats.WandererSector, 93, 1)
	put(4052, 73, 0)
	if number(4052, 117) == 0 {
		put(4052, 117, 250000)
	}
	stats.Draws++
	stats.XannoronIncrement = int(float32(rng.Float32() * 25))
	if civilHome {
		// Apply the whole regeneration increment to the unrounded survivor field.
		putraw(4151, 77, portSingleBytes(float32(number(4151, 77))+float32(stats.XannoronIncrement)))
	} else {
		put(4151, 77, ground+stats.XannoronIncrement)
	}
	put(4151, 73, -1)
	if number(4151, 117) == 0 {
		put(4151, 117, 1000000)
	}
	topTarget := 0
	leader, selected := 0, 0
	if mode == activeChild {
		var id int
		id, leader = activeLeader(work)
		stats.Regeneration = activeRegeneration(leader, cacheTotal)
		if leader > 0 {
			stats.BeforeTop = rng.State()
			roll := rng.Float32()
			stats.Draws++
			// An undetected leader sends group 20 to fallback even when
			// another player tied for first is visible.
			if qbplayer.PursuitDetected(int64(leader), float32(number(id, 125)), roll) {
				live := get(id, 57)
				target := leaderPosition(live, live, rng.Float32())
				stats.Draws++
				switch target {
				case 7: // Protected sector still consumes both draws.
				case 2321, 854, 2559:
					topTarget, selected = target, id
				default:
					return fail("unqualified leader sector")
				}
			}
		}
	}
	if topTarget == 0 {
		top, e := helper(1, 0x26a8, 2993)
		if e != nil {
			return fail(e.Error())
		}
		stats.TopFallback = top + 7
		topTarget = stats.TopFallback
	}
	for g := 0; g < 20; g++ {
		put(52+g, 105, 0)
	}
	for _, s := range stats.ClearedSectors {
		putraw(51+s, 81, [4]byte{0, 0, 128, 0})
		putraw(51+s, 85, [4]byte{0, 0, 128, 0})
	}
	stats.Groups = stats.Cache
	remaining := stats.Cache[0].Strength + stats.Regeneration
	var e error
	preferred := 0
	if revenge {
		if aggregate {
			budget.cycles += 185_000
		}
		preferred = get(2, 57)
		// Sector 21's consumed pointer retains the mantissa of 21.
		residue := encode(21)
		residue[3] = 0
		putraw(72, 105, residue)
		stats.Events = append(stats.Events, OccupiedCombatEvent{Kind: "revenge", news: " *** Xannor REVENGE! ***\a"})
	}
	expanded := 0
	var searchWork int64
	timed := budget != nil && budget.award != nil
	path := func(origin, target int) ([]int, bool) {
		expanded = 0
		searchWork = 0
		var prev [3001]int
		prev[origin] = -1
		q := []int{origin}
		for i := 0; i < len(q) && prev[target] == 0; i++ {
			expanded++
			if timed {
				searchWork += 531 + queueIncrement(i+1)
			}
			for _, n := range warps[q[i]] {
				if timed {
					searchWork += searchSlot(n, n != 0 && prev[n] == 0, len(q))
				}
				if n != 0 && prev[n] == 0 {
					prev[n] = q[i]
					q = append(q, n)
				}
			}
			if timed {
				searchWork += travelCompare(i+2, len(q))
			}
		}
		if prev[target] == 0 {
			return nil, false
		}
		route := []int{target}
		for route[len(route)-1] != origin {
			route = append(route, prev[route[len(route)-1]])
		}
		for i, j := 0, len(route)-1; i < j; i, j = i+1, j-1 {
			route[i], route[j] = route[j], route[i]
		}
		return route, true
	}
	group20Travel := false
	for g := 1; g < 20; g++ {
		strength, origin := stats.Groups[g].Strength, stats.Groups[g].Sector
		if strength < 1 || origin < 1 {
			if remaining*2000 < leader {
				continue
			}
			strength, e = helper(2, 0x31a3, remaining)
			if e != nil {
				return fail(e.Error())
			}
			remaining -= strength
			origin = hq
			stats.Allocations++
		}
		completed := false
		for activity := 0; activity < 64; activity++ {
			fallback := 0
			different := false
			for retry := 0; retry < 64; retry++ {
				fallback, e = helper(1, 0x320a, 3000)
				if e != nil {
					return fail(e.Error())
				}
				if fallback != origin {
					different = true
					break
				}
			}
			if !different {
				return fail("fallback rejection guard")
			}
			// A death clears pursuit of that ship. The revenge flag and the
			// late-group override survive the death for the rest of the day.
			attempts := 1
			if revenge {
				attempts = 25
			}
			candidate, candidateDraws := 0, 0
			for attempt := 1; attempt <= attempts; attempt++ {
				candidate, e = helper(1, 0x3284, 3000)
				if e != nil {
					return fail(e.Error())
				}
				candidateState := rng.State()
				if get(51+candidate, 81) > 1 && get(51+candidate, 85) != -1 || get(51+candidate, 93) > 1 {
					preferred = candidate
				}
				if preferred == 0 {
					if stats.BeforeCandidate == 0 {
						stats.BeforeCandidate = rng.State()
					}
					for id := 2; id <= 51; id++ {
						roll := rng.Float32()
						stats.Draws++
						candidateDraws++
						if mode == activeChild && get(id, 85) > 0 && get(id, 57) == candidate && (revenge || roll > float32(number(id, 125))) {
							preferred = candidate
							break
						}
					}
				}
				if budget != nil && budget.award != nil && budget.award.pending {
					if !revenge || (g >= 8 && (preferred != 0 || candidateDraws != attempt*50)) || (g < 8 && candidateDraws != 0) {
						return fail("incomplete candidate scan")
					}
					cloak := [2]float32{float32(number(3, 125)), float32(number(44, 125))}
					if err := budget.award.candidate(candidateState, candidate, g, attempt, cloak); err != nil {
						return fail(err.Error())
					}
				}
				if preferred != 0 {
					break
				}
			}
			target := fallback
			if preferred > 7 {
				target = preferred
			}
			if g == 19 || revenge && g >= 15 {
				target = topTarget
			}
			if remaining*2000 < leader {
				target = hq
			}
			route, ok := path(origin, target)
			if !ok {
				return fail("unreachable route")
			}
			if timed {
				if len(route) < 2 {
					return fail("empty award route")
				}
				if err := budget.award.search(g, origin, strength, route[1], len(route)-1, searchWork); err != nil {
					return fail(err.Error())
				}
				if err := budget.award.travel(g, strength, route[1:], rng.State()); err != nil {
					return fail(err.Error())
				}
			}
			scans := 0
			entered := []int{}
			for _, s := range route[1:] {

				entered = append(entered, s)
				if g == 19 {
					group20Travel = true
				}
				if get(51+s, 129) != 0 {
					if !(mode == mineChild && day == 308 || (mode == hiringChild || mixed) && day == 310 || mixed && day == 311) || s < 8 || get(51+s, 129) != 1 || get(51+s, 81) != 0 || get(51+s, 93) != 0 || stats.MineLosses != 0 {
						return fail("entered mine encounter")
					}
					roll, err := helper(1, 0x7312, 1000)
					if err != nil || roll < strength && !(mixed && g == 19 && s == 712 && strength == 500) {
						return fail("unqualified mine outcome")
					}
					// Cancellation preserves the mantissa of the physical record number.
					residue := encode(51 + s)
					residue[3] = 0
					putraw(51+s, 129, residue)
					stats.MineForce, stats.MineLosses = strength, min(roll, strength)
					if mixed {
						stats.Events = append(stats.Events, OccupiedCombatEvent{Kind: "mine", Group: g + 1, Sector: s})
					}
					strength -= stats.MineLosses
					if strength == 0 {
						stats.FatalMineSector = s
						break
					}
				}
				if get(51+s, 81) > 0 && get(51+s, 85) != 0 && get(51+s, 85) != -1 {
					owner := get(51+s, 85)
					human := mode == activeChild && day == 309 && owner > 1
					if !human && ((mode != mercenaryChild && mode != hiringChild && mode != activeChild) || (day != 310 && !(mixed && (day == 311 || day == 312))) || owner != -2) {
						return fail("foreign defense")
					}
					next, event, err := replaySectorDefense(work, ForeignDefenseInputs{Group: g + 1, Sector: s, Force: strength, State: rng.State()}, owner)
					if err != nil || (mode == mercenaryChild && (event.Force != 0 || event.Defenders == 0)) || (mode == hiringChild && (event.Force == 0 || event.Defenders != 0)) {
						return fail("unexpected survivor defense outcome")
					}
					work = next
					rng = qbrng.New(event.FinalState)
					stats.Draws += event.Draws
					stats.Events = append(stats.Events, OccupiedCombatEvent{Kind: "defense", Group: g + 1, Sector: s, Defense: &event, defender: owner})
					strength = event.Force
					if strength == 0 {
						preferred = s
						break
					}
					preferred = 0
				}
				if slot := get(51+s, 93); slot > 0 && get(4051+slot, 85) != 0 && get(4051+slot, 73) != -1 {
					qualified := s == 854 && slot == 2
					if mode == mineChild || mode == neutralChild {
						qualified = slot == 1 && s >= 8
					}
					if gateway || mode == activeChild {
						qualified = s >= 8 && (slot == 1 || slot == 99)
					}
					record := 4051 + slot
					defenders := get(record, 77)
					// Repeated attacks on the Base after civil war consume whole
					// units and leave any fractional SINGLE residue intact.
					crowded := mode == activeChild && (record == 4150 || record == 4052) && (day >= 310 && day <= 312) && number(record, 77) > 600000 && number(record, 77) <= 5200000
					if crowded {
						defenders = int(number(record, 77))
					}
					personal := award && (day == 309 || day == 311 || timing.midnight != nil) && slot == 64
					if (!qualified && !personal) || get(51+s, 81) != 0 || defenders < 0 || (defenders == 0 && !personal) || (defenders > 600000 && !crowded) {
						return fail("unqualified planet combat")
					}
					if stats.BeforeGround == 0 {
						stats.BeforeGround = rng.State()
					}
					assault := replayQualifiedPlanetGround
					if personal {
						assault = replayPersonalPlanet
					}
					next, event, err := assault(work, NeutralGroundInputs{Group: g + 1, Sector: s, Force: strength, State: rng.State()}, record, defenders)
					if err != nil {
						return fail(err.Error())
					}
					if crowded {
						remaining := portSingleBytes(float32(number(record, 77) - float64(event.Draws)))
						copy(next[(record-1)*RecordSize+77:], remaining[:])
					}
					work = next
					rng = qbrng.New(event.FinalState)
					stats.Draws += event.Draws
					strength = event.Force
					preferred = s
					if stats.rounds == 0 && event.rounds > 0 {
						stats.firstGate = event.firstGate
					}
					if stats.damageRounds == 0 && event.damageRounds > 0 {
						stats.firstDamage = event.firstDamage
					}
					if aggregate {
						budget.ground(event.destroyed)
					}
					stats.rounds += event.rounds
					stats.damageRounds += event.damageRounds
					if event.destroyed {
						preferred = 0
					}
					stats.Events = append(stats.Events, OccupiedCombatEvent{Kind: "planet", Group: g + 1, Sector: s, Ground: &event})
					if strength == 0 {
						break
					}
				}
				if mode == activeChild && stats.BeforeScan == 0 {
					stats.BeforeScan = rng.State()
				}
				strike := 0
				if g == 19 && selected != 0 && s == topTarget {
					for range 50 {
						draw(1)
					}
					stats.arrival = leaderArrival{selected, s, get(selected, 57), rng.State()}
					strike = selected
				}
				ordinary := g != 19 && (s == get(2, 57) || s == get(3, 57) || s == get(4, 57))
				if mode == activeChild && (ordinary || strike != 0) {
					stream := activeStream{rng: rng}
					result := ActiveResult{WorldFields: make(map[int][4]byte)}
					old := strength
					fighters := get(2, 61)
					var transferred []int
					var news []string
					strength = result.encounterShips(work, work[RecordSize:51*RecordSize], &stream, s, strength, &transferred, &news, strike)
					if timed && result.BeforeFighters != 0 {
						if g > 7 {
							return fail("unexpected fight")
						}
						if err := budget.award.combat(g, old, fighters, result.BeforeFighters); err != nil {
							return fail(err.Error())
						}
					}
					for _, line := range news {
						stats.Events = append(stats.Events, OccupiedCombatEvent{Kind: "ship", Group: g + 1, Sector: s, news: line})
					}
					if aggregate && len(news) > 0 {
						// Ordinary scans include one detection draw per player.
						rounds := stream.draws
						if strike == 0 {
							rounds -= 50
						}
						budget.ship(rounds, strength > 0)
					}
					if len(news) > 0 && strength > 0 {
						preferred = 0
					}
					for _, sector := range transferred {
						if get(51+sector, 85) != -2 {
							return fail("unexpected estate")
						}
					}
					stats.EstateForce += result.EstateForce

					stats.Draws += stream.draws
					stats.ShipLosses += old - strength
					stats.ShipRadio = append(stats.ShipRadio, result.Radio...)
					if stats.BeforeFighters == 0 {
						stats.BeforeFighters = result.BeforeFighters
					} else if stats.BeforeSecondShip == 0 && result.BeforeFighters != 0 {
						stats.BeforeSecondShip = result.BeforeFighters
					}
					if strength == 0 {
						preferred = s
						scans += 50
						break
					}
				} else {
					for j := 0; j < 50; j++ {
						draw(1)
					}
				}
				scans += 50
			}
			if aggregate {
				budget.travel(expanded, len(entered))
			}
			stats.Entered = append(stats.Entered, entered)
			stats.Routes = append(stats.Routes, ContinuationRoute{Group: g + 1, Origin: origin, Target: target, Fallback: fallback, Candidate: candidate, Preferred: preferred, Strength: strength, CandidateDraws: candidateDraws, InterceptionDraws: scans, Route: route})
			origin = target
			if strength == 0 {
				origin = 0
			}
			if !(origin > 0 && origin < 8 && strength > 0) {
				completed = true
				break
			}
		}
		if !completed {
			return fail("protected-sector activity guard")
		}
		stats.Groups[g] = MobileGroup{origin, strength}
	}
	stats.Groups[0].Strength = remaining
	if stats.Groups[19].Strength > 0 && group20Travel {
		s := stats.Groups[19].Sector
		put(51+s, 129, get(51+s, 129)+1)
	}
	groupTotal := 0
	for g, item := range stats.Groups {
		put(52+g, 105, item.Sector)
		if item.Strength > 0 {
			put(51+item.Sector, 81, get(51+item.Sector, 81)+item.Strength)
			put(51+item.Sector, 85, -1)
		}
		groupTotal += item.Strength
	}
	losses := stats.MineLosses + stats.ShipLosses
	for _, e := range stats.Events {
		if e.Defense != nil {
			losses += e.Defense.InitialForce - e.Defense.Force
			continue
		}
		if e.Ground != nil {
			losses += e.Ground.InitialForce - e.Ground.Force
		}
	}
	if groupTotal != cacheTotal+stats.Regeneration-losses {
		return fail("group conservation")
	}

	if !mixed && index != len(in.Helpers) {
		return fail("unconsumed phase helper clocks")
	}
	stats.FinalState = rng.State()
	if budget != nil && budget.award != nil && (len(budget.positions) != 331 || !budget.award.complete()) {
		return fail("incomplete award pursuit")
	}
	return work, stats, nil
}
