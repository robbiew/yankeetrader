package qbmaint

import (
	"fmt"
	"math/bits"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// Form the physical record number by adding 51 and aligning for the
// integer conversion. A carry changes both the exponent and shift count.
func travelAddress(sector int) int64 {
	a, b := bits.Len(uint(sector)), bits.Len(uint(sector+51))
	return candidateAlignment(a-6) + 4*boolCycle(max(a, 6) != b) + 3*int64(24-b)
}

// The runtime compares the high word of positive SINGLEs first. A
// matching exponent and top seven fraction bits require another word.
func travelCompare(a, b int) int64 {
	x, y := encode(a), encode(b)
	return boolCycle(x[2] == y[2] && x[3] == y[3])
}

// Use only service identities from the template. Each sector has two
// seek/read pairs. Stop at the next helper or the separate ship encounter.
func (a *awardExecution) travel(group, force int, steps []int, state uint32) error {
	if group != a.travelGroups+1 || group > 18 || len(steps) == 0 {
		return fmt.Errorf("invalid award travel group")
	}
	path := a.path
	for len(path) > 0 && path[0].family() == 0 && !(path[0].Function == 66 && path[0].Stack == 37602) {
		path = path[1:]
	}
	if len(path) < 4*len(steps) || path[0].family() != 0 {
		return fmt.Errorf("short travel scan")
	}
	if end := 4 * len(steps); end < len(path) && path[end].Function == 66 && path[end].Stack == 37602 {
		return fmt.Errorf("extra travel sector")
	}
	work, err := travelWork(group, force, steps, state)
	if err != nil {
		return err
	}
	for j, row := range work {
		for k, cost := range row {
			e := &path[4*j+k]
			stack := [4]uint16{37602, 37610, 37606, 37614}[k]
			if e.Stack != stack || e.Function != [2]uint8{66, 63}[k%2] || e.Size != [2]uint8{0, 137}[k%2] || e.Cursor != 0 {
				return fmt.Errorf("unexpected travel service %d/%d/%d", group, j, k)
			}
			e.Core = cost
		}
	}
	a.travelGroups++
	a.travelSteps += len(steps)
	return nil
}

// Each sector executes two 137-byte moves (27 dispatches plus 136
// repeated iterations apiece). Calculate the foreground work without
// reading the service archive or advancing the encounter RNG.
func travelWork(group, force int, steps []int, state uint32) ([][4]uint32, error) {
	if group < 1 || group > 19 || force < 1 || len(steps) == 0 {
		return nil, fmt.Errorf("invalid travel input")
	}
	for _, s := range steps {
		if s < 1 || s > 3000 {
			return nil, fmt.Errorf("invalid travel sector")
		}
	}
	work := make([][4]uint32, len(steps))
	rng := qbrng.New(state)
	target := steps[len(steps)-1]
	for j, sector := range steps {

		// Cold entry and route exits are fixed work for the award fleet.
		first := int64(628) + travelAddress(sector) + boolCycle(force == 1)
		if group == 1 && j == 0 {
			first += 576
		}
		var scan int64
		last := j == len(steps)-1
		if last && group <= 7 {
			// Player 2 is intercepted on the first draw. Combat runs after
			// the following seek on a different stack.
			rng.Float32()
			scan = 1669 + drawWork(rng.State()) + 486*boolCycle(group == 1)
		} else {
			for range 50 {
				rng.Float32()
				scan += drawWork(rng.State())
			}
			if last {
				// Route exit through the next fallback, allocation or override.
				scan += 27742
				switch group {
				case 11, 12:
					scan += 33
				case 13:
					scan++
				case 14:
					scan += 6
				case 15, 16, 17:
					scan += 3
				case 18:
					scan += 4
				case 19:
					scan += 69 // entry to the final leader encounter
				}
			} else {
				next := steps[j+1]
				scan += 28223 + travelAddress(next) + travelCompare(sector, next) + travelCompare(sector, target)
				if group <= 7 {
					scan += 4 + 2*travelCompare(sector, 712)
				}
				if group == 19 {
					scan += 102 + travelCompare(sector, target)
				}
				if group == 1 && j == 0 {
					scan += 825
				}
				scan += 3*boolCycle(force == 1) + boolCycle(next == 1) + 2*boolCycle(sector == 1)
			}
		}
		work[j] = [4]uint32{163, uint32(first), 163, uint32(scan)}
	}
	return work, nil
}
