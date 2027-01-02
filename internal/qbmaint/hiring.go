package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"strings"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

const treasuryOffset = 3052*RecordSize + 89

func hiringTax(balance int) int { return balance / 10 }

func validHiringBalance(day int, b float64) bool {
	return day == 309 && (b == 100 || b == 1000) || day == 310 && (b == 90 || b == 900) || day == 311 && b == 81 || day == 312 && b == 73
}

// ReplayHiringChain applies the measured port-two edit only to a private copy
// of the computed third evening. Earlier published files remain untouched.
func ReplayHiringChain(before map[string][]byte, days []EvolvedOccupiedDayInputs, balance int) ([]GatewayDay, error) {
	if len(days) != 5 || !validHiringBalance(309, float64(balance)) || fmt.Sprintf("%x", sha256.Sum256(before["YTDATA.DAT"])) != "0e5d8934af1be3debc72708ecdd3e2825a2c4000398253fc8b793340907669a6" {
		return nil, fmt.Errorf("unknown hiring profile")
	}
	prefix, err := ReplayEvolvedOccupiedChain(before, days[:3])
	if err != nil {
		return nil, err
	}
	rows := occupiedRows(prefix)
	files := maps.Clone(rows[2].Files)
	files["YTDATA.DAT"] = bytes.Clone(files["YTDATA.DAT"])
	b := encode(balance)
	copy(files["YTDATA.DAT"][treasuryOffset:], b[:])
	for i := 3; i < 5; i++ {
		row, err := survivorDay(files, days[i], 306+i, hiringChild)
		if err != nil {
			return nil, fmt.Errorf("hiring day %d: %w", 306+i, err)
		}
		rows = append(rows, row)
		files = row.Files
	}
	return rows, nil
}

type hiringLedger struct {
	seeds                                       []ContinuationSeed
	humanLosses                                 int
	beforeJoin                                  uint32
	beforeDesertion, beforeLottery              uint32
	radio                                       []byte
	tax, hired, deserted, reinforced, collected int
	lines                                       []string
}

// hiringTail owns the unpublished mobile result. A rejected suffix discards
// the entire day, including any placement attempts already made.
func hiringTail(w []byte, in EvolvedTailInputs, active *ActiveResult, execution *awardExecution, singleTick *[4]byte) (gatewayLedger, int, error) {
	var s gatewayLedger
	h := new(hiringLedger)
	s.hiring = h
	fail := func(msg string) (gatewayLedger, int, error) { return gatewayLedger{}, 0, fmt.Errorf("hiring: %s", msg) }
	get := func(r, o int) int {
		a := (r-1)*RecordSize + o
		n, ok := integer([4]byte(w[a : a+4]))
		if !ok {
			return -999999
		}
		return n
	}
	raw := func(r, o int, b [4]byte) { copy(w[(r-1)*RecordSize+o:], b[:]) }
	put := func(r, o, n int) { raw(r, o, encode(n)) }
	balance := get(3053, 89)
	if execution != nil {
		if err := execution.baseScan(balance, get); err != nil {
			return fail(err.Error())
		}
	}
	h.tax = hiringTax(balance)
	put(3053, 89, balance-h.tax)
	rng := qbrng.New(in.State)
	index := 0
	draw := func() float32 { s.Draws++; return rng.Float32() }
	one := func(bound int) int { return int(float32(draw()*float32(bound))) + 1 }
	helper := func(family int, caller uint16, bound int) (int, error) {
		if singleTick != nil {
			if execution != nil || (family != 1 && !(family == 2 && caller == 0x4aa4)) || index >= 64 || len(in.Helpers) != index {
				return 0, fmt.Errorf("unsupported single-tick helper")
			}
			in.Helpers = append(in.Helpers, ContinuationClock{family, caller, *singleTick})
		}
		if index >= len(in.Helpers) {
			return 0, fmt.Errorf("missing helper %x", caller)
		}
		if execution != nil {
			if err := execution.nextTail(in.Helpers, index); err != nil {
				return 0, err
			}
		}
		c := in.Helpers[index]
		index++
		seconds := portSingleValue(c.Timer)
		late := active != nil && seconds >= 86399 && seconds < 86400
		if c.Family != family || c.Caller != caller || seconds < 0 || seconds >= 60 && !late {
			return 0, fmt.Errorf("invalid helper %x at %d, want %x", c.Caller, index, caller)
		}
		old := rng.State()
		rng.RandomizeMBF(c.Timer)
		h.seeds = append(h.seeds, ContinuationSeed{Clock: c, OldState: old, SeededState: rng.State()})
		for range family {
			bound = one(bound)
		}
		return bound, nil
	}
	groups, size := 1, h.tax/10
	if size == 0 {
		groups = 0
	} else if size >= 10 {
		groups, size = 10, size/10
	}
	h.hired = groups * size
	if h.hired > 0 {
		h.lines = append(h.lines, fmt.Sprintf("  -  The government has hired %d mercenaries to help Fight the Xannor!", h.hired))
	}
	for range groups {
		placed := false
		for range 64 {
			n, err := helper(1, 0x4546, 2999)
			if err != nil {
				return fail(err.Error())
			}
			r := 52 + n
			if get(r, 81) == 0 {
				if execution != nil {
					if err := execution.scan.hire(rng.State(), r-51, h.lines[0]); err != nil {
						return fail(err.Error())
					}
				}
				put(r, 81, size)
				put(r, 85, -2)
				placed = true
				break
			}
		}
		if !placed {
			return fail("placement exhausted")
		}
	}
	h.beforeDesertion = rng.State()
	var warps [3001][6]int
	firstForce := true
	for sector := 1; sector <= 3000; sector++ {
		r := 51 + sector
		if force := get(r, 81); force > 0 {
			roll := draw() // eager even for NPCs
			if owner := get(r, 85); active != nil && owner > 1 && owner <= 51 && roll*100 > float32(force) {
				put(r, 85, -2)
				h.deserted += force
				h.lines = append(h.lines, fmt.Sprintf("  -  %d fighters in sector %d belonging to %s joined the mercs!", force, sector, slotName(w[(owner-1)*RecordSize:])))
			}
		}
		if execution != nil {
			force := get(r, 81)
			execution.scan.desert(sector, force, rng.State(), firstForce)
			if force > 0 {
				firstForce = false
			}
		}
		for j := range warps[sector] {
			v := get(r, 41+4*j)
			if v < 0 || v > 3000 {
				return fail("warp")
			}
			warps[sector][j] = v
		}
	}
	// Reread mutable records so a lower destination may activate again.
	moves := 0
	for origin := 3000; origin >= 1; origin-- {
		r := 51 + origin
		force := get(r, 81)
		if force <= 0 || get(r, 85) != -2 {
			if execution != nil {
				execution.scan.idle(origin, force, get(r, 85), 0, false)
			}
			continue
		}
		moves++
		if moves > 64 {
			return fail("activation limit")
		}
		if draw() < .66 && get(r, 93) > 0 {
			if execution != nil {
				return fail("unsupported timed hold")
			}
			continue
		}
		if execution != nil {
			execution.scan.idle(origin, force, -2, rng.State(), moves == 1)
		}
		for _, o := range []int{81, 85} {
			raw(r, o, [4]byte{0, 0, 0x28, 0})
		}
		target := origin
		for i := 0; i < 64 && target == origin; i++ {
			n, err := helper(1, 0x48cf, 3000)
			if err != nil {
				return fail(err.Error())
			}
			target = n
		}
		route, _, work := fleetPath(&warps, origin, target, execution != nil)
		if len(route) < 2 {
			return fail("route")
		}
		if execution != nil {
			if err := execution.move(route, work, force, rng.State()); err != nil {
				return fail(err.Error())
			}
		}
		for _, sector := range route[1:] {
			r := 51 + sector
			owner, link, mines := get(r, 85), get(r, 93), get(r, 129)
			if mines != 0 {
				if sector < 8 || mines < 1 || mines > 3 || link != 0 || (owner != 0 && owner != -1) {
					return fail("mine profile")
				}
				initial := force
				for range mines {
					roll, err := helper(2, 0x4aa4, 10000)
					if err != nil {
						return fail(err.Error())
					}
					if force > 0 {
						force -= min(force, roll)
						mines--
					}
				}
				put(r, 129, mines)
				s.Losses += initial - force
				h.lines = append(h.lines, fmt.Sprintf(" *** %d mercenaries hit sector mines in sector %d!", initial, sector))
				if force == 0 {
					h.lines = append(h.lines, " *** The mercenariers were killed!")
					break
				}
				// In the day-312 deletion controls the column continues
				// through sector 712 and fights again farther along the route.
				if active == nil || sector != 712 || mines != 0 || get(1, 81) != 311 {
					return fail("unqualified mine survival")
				}
				h.lines = append(h.lines, fmt.Sprintf(" *** Lost a total of %d fighters!", initial-force))
			}
			if link > 0 && (owner == 0 || owner == -2) {
				// The garrison changes hands, the planet owner stays intact.
				planet := 4051 + link
				base := singleTick != nil && balance == 1000 && sector == 1434 && link == 99 && get(planet, 73) == -2
				neutral := (link == 64 || link == 1) && get(planet, 73) == 0
				if active == nil || (!neutral && !base) || owner != 0 || get(r, 81) != 0 || force != 1 {
					return fail("planet pickup")
				}
				pos := (planet - 1) * RecordSize
				name := strings.TrimRight(string(w[pos:pos+41]), " ")
				stock := int(portSingleValue(activeRaw(w[pos:], 129)))
				if stock <= 0 || (!base && stock > 250000) || (base && stock != 4287577) {
					return fail("planet stock")
				}
				h.lines = append(h.lines, fmt.Sprintf("  -  %d Mercenaries captured planet %s!", force, name), fmt.Sprintf("  -  %d Mercenaries taking %d fighters from planet %s!", force, stock, name))
				h.collected += stock
				force += stock
				raw(planet, 129, [4]byte{0, 0, 0x80, 0})
				target = sector
				break
			}
			defenders := get(r, 81)
			if defenders == 0 {
				continue
			}
			if sector < 8 || link != 0 || defenders < 0 {
				return fail("defense profile")
			}
			if owner == -2 {
				force += defenders
				if execution != nil {
					return fail("unsupported timed pickup")
				}
				for _, o := range []int{81, 85} {
					raw(r, o, [4]byte{0, 0, 0x80, 0})
				}
				continue
			}
			if active != nil && owner == 3 && sector == 2364 && (defenders == 100 || defenders == 350) {
				h.beforeJoin = rng.State()
				if draw() > .95 {
					// This roll already selected combat. Do not draw it again.
					h.lines = append(h.lines, fmt.Sprintf(" *** %d Mercenaries attacking %d fighters beloning to %s!", force, defenders, slotName(w[(owner-1)*RecordSize:])))
					initialForce, initialDefense := force, defenders
					force, defenders = mercenaryRounds(force, defenders, draw)
					s.Losses += initialForce - force
					h.humanLosses += initialDefense - defenders
					put(r, 81, defenders)
					if force == 0 {
						h.lines = append(h.lines, " *** The Mercenaries Lost!")
						break
					}
					put(r, 85, 0)
					h.lines = append(h.lines, " *** The Mercenaries Won!")
					continue
				}
				put(r, 81, defenders+force)
				h.reinforced += force
				h.lines = append(h.lines, fmt.Sprintf(" *** %d Mercenaries joined %s's Defense force in Sector %d!", force, slotName(w[(owner-1)*RecordSize:]), sector))
				h.radio = append(h.radio, activeMail(owner, -2, fmt.Sprintf(" *** %d of our boys joined your defense force in Sector %d!", force, sector))...)
				force = 0
				break
			}
			if owner != -1 || defenders > 10000 {
				return fail("foreign defense")
			}
			h.lines = append(h.lines, fmt.Sprintf(" *** %d Mercenaries attacking %d fighters beloning to The Xannor!", force, defenders))
			initialForce, initialDefense := force, defenders
			force, defenders = mercenaryCombat(force, defenders, draw)
			s.Losses += initialForce - force
			s.DefenderLosses += initialDefense - defenders
			put(r, 81, defenders)
			if force == 0 {
				h.lines = append(h.lines, " *** The Mercenaries Lost!")
				break
			}
			put(r, 85, 0)
			h.lines = append(h.lines, " *** The Mercenaries Won!")
		}
		if force > 0 {
			put(51+target, 81, force)
			put(51+target, 85, -2)
		}
	}
	for r := 52; r <= 3051; r++ {
		if get(r, 85) == -2 {
			s.FinalForce += get(r, 81)
		}
	}
	h.beforeLottery = rng.State()
	if active != nil {
		if execution != nil {
			if index != 4 || len(in.Helpers) != 7 {
				return fail("award helper count")
			}
			for i := index; i < len(in.Helpers); i++ {
				if err := execution.nextTail(in.Helpers, i); err != nil {
					return fail(err.Error())
				}
			}
		}
		clocks := in.Helpers[index:]
		var timers [3][4]byte
		if len(clocks) > len(timers) {
			return fail("extra lottery clocks")
		}
		for i, c := range clocks {
			timers[i] = c.Timer
		}
		if singleTick != nil {
			for i := range timers {
				timers[i] = *singleTick
			}
		}
		stream := activeStream{rng: rng}
		active.award(w, &stream, timers)
		if singleTick == nil && len(clocks) != len(stream.seeds) {
			return fail("lottery clock count")
		}
		for i, seed := range stream.seeds {
			if singleTick == nil && seed.Clock != clocks[i] {
				return fail("lottery caller")
			}
		}
		active.applyAward(w)
		h.seeds = append(h.seeds, stream.seeds...)
		s.Draws += stream.draws
		s.FinalState = rng.State()
		return s, active.Candidate, nil
	}
	state, count, candidate, err := gatewayLottery(rng.State(), in.Helpers[index:])
	if err != nil {
		return fail(err.Error())
	}
	s.Draws += count
	s.FinalState = state
	return s, candidate, nil
}

func mercenaryCombat(force, defenders int, draw func() float32) (int, int) {
	draw() // eager attack decision before the owner-sign test
	return mercenaryRounds(force, defenders, draw)
}
func mercenaryRounds(force, defenders int, draw func() float32) (int, int) {
	for force > 0 && defenders > 0 {
		damage := 1
		if min(force, defenders) > 200 {
			damage = 150
		}
		if draw() < .5 {
			defenders -= damage
		} else {
			force -= damage
		}
	}
	return force, defenders
}

func controlBalance(day int, balance float64) bool {
	return day == 309 && (balance == 90 || balance == 200 || balance == 900 || balance == 1000)
}
