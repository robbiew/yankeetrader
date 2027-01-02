package qbmaint

import (
	"fmt"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

type strikeTiming struct {
	Services []int64
	Samples  [][3]int64 // guest PC, absolute cycle, RNG state before dispatch
}

// Replay the November launch and the sector-2322 foreground path before
// searching for the live target. The supplied work contains no timestamps.
func strikeLaunch(path []awardService) (*awardExecution, []int64, error) {
	if len(path) != 22176 {
		return nil, nil, fmt.Errorf("unexpected strike prefix")
	}
	a := startAward(path)
	positions := make([]int64, 0, len(path))
	helpers := 0
	for _, e := range path {
		if e.Core == 0 || e.Cursor >= e.Core {
			return nil, nil, fmt.Errorf("invalid strike work")
		}
		if e.family() != 0 {
			helpers++
		}
		positions = append(positions, a.at)
		a.step()
	}
	if helpers != 39 {
		return nil, nil, fmt.Errorf("unexpected strike helper count")
	}
	return a, positions, nil
}

// Continue the same event queue through the first mail call.
func liveStrike(a *awardExecution, world []byte, arrival leaderArrival, seed uint32) (strikeTiming, error) {
	var out strikeTiming
	target := arrival.target
	if len(world) < 3051*RecordSize || arrival.id != 3 || arrival.current != target || target != 2321 && target != 2559 || seed >= 1<<24 {
		return out, fmt.Errorf("unsupported live strike")
	}
	get := func(record, offset int) int {
		i := (record-1)*RecordSize + offset
		n, ok := integer([4]byte(world[i : i+4]))
		if !ok {
			return -1
		}
		return n
	}
	origin := get(71, 105)
	if origin != 2315 || get(origin+51, 81) != 500 || get(3, 61) != 18 || get(3, 53) != 0 || get(3, 57) != target {
		return out, fmt.Errorf("unexpected leader fleet")
	}
	var warps [3001][6]int
	for i := 1; i <= 3000; i++ {
		for j := range warps[i] {
			n := get(i+51, 41+4*j)
			if n < 0 || n > 3000 {
				return out, fmt.Errorf("invalid leader warp")
			}
			warps[i][j] = n
		}
	}
	route, _, work := fleetPath(&warps, origin, target, true)
	if len(route) < 2 || len(route) > 13 {
		return out, fmt.Errorf("unexpected leader route")
	}

	service := func(ah, size uint8, core int64) {
		out.Services = append(out.Services, a.at)
		a.mobileStep(awardService{Function: ah, Size: size, Core: uint32(core)})
	}
	service(64, 1, work+174*int64(len(route)-1)+13589)
	rng := qbrng.New(seed)
	for range 51 {
		rng.Float32()
	} // target candidate and player scan
	for i, sector := range route[1:] {
		service(66, 0, 163)
		service(63, 137, 628+travelAddress(sector))
		service(66, 0, 163)
		scan := int64(28457)
		if sector != target {
			scan = 28274 + travelAddress(route[i+2]) + travelCompare(sector, route[i+2])
		}
		for range 50 {
			rng.Float32()
			scan += drawWork(rng.State())
		}
		service(63, 137, scan)
	}
	if rng.State() != arrival.state {
		return strikeTiming{}, fmt.Errorf("unexpected strike state")
	}
	service(66, 0, 163)
	service(63, 137, 820)
	sample := func(pc int64) { out.Samples = append(out.Samples, [3]int64{pc, a.at, int64(rng.State())}) }
	attackers, defenders := 0, 0
	for defenders < 18 {
		if attackers >= 500 {
			return strikeTiming{}, fmt.Errorf("unexpected fighter survival")
		}
		sample(0x7390)
		// Both comparisons of remaining strengths run before RND.
		before := 289 + 4*boolCycle(attackers > 0) + 4*boolCycle(defenders > 0) + 2*(remainingWork(500, attackers)+remainingWork(18, defenders))
		before += 2*boolCycle(attackers == 0) + 324*boolCycle(attackers+defenders == 0)
		a.runCore(uint32(before))
		sample(0x7455)
		roll := rng.Float32()
		lost := &defenders
		if roll > .5 {
			lost = &attackers
		}
		after := 127 + travelCompare(int(rng.State()), 1<<23) + drawWork(rng.State()) + lossWork(*lost) + 81*boolCycle(*lost == 0) + 57*boolCycle(attackers+defenders == 0)
		a.runCore(uint32(after))
		*lost++
	}
	sample(0x7390)
	a.runCore(96)
	sample(0x749e)
	a.runCore(1573)
	out.Services = append(out.Services, a.at)
	return out, nil
}
