package qbmaint

import (
	"fmt"
	"math/bits"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// The queue uses positive SINGLE indices. Adding one takes a separate
// carry path at powers of two.
func queueIncrement(n int) int64 {
	return 65 + candidateAlignment(bits.Len(uint(n))-1) + 4*boolCycle(n&(n+1) == 0)
}

// Count work alongside the actual FIFO traversal. The six unrolled
// slots execute even after the target is enqueued.
func searchSlot(w int, fresh bool, tail int) int64 {
	if w == 0 {
		return 25 + 43
	}
	width := bits.Len(uint(w))
	convert := int64(57+5*(11-width)) - 33*boolCycle(width <= 8)
	if !fresh {
		return convert + 66
	}
	return convert + 172 + queueIncrement(tail)
}

func (a *awardExecution) search(group, origin, force, first int, steps int, work int64) error {
	if group < 1 || group > len(a.searches) || steps < 1 {
		return fmt.Errorf("unexpected route")
	}
	for i, e := range a.path {
		if e.family() != 0 {
			break
		}
		if e.Function != 66 || e.Stack != 37602 {
			continue
		}
		if i == 0 {
			break
		}
		row := &a.path[i-1]
		// First search follows the sector load. Subsequent calls also
		// clear the prior queue and predecessor arrays.
		if group == 1 {
			if row.Function != 63 || row.Stack != 37650 {
				return fmt.Errorf("missing sector load")
			}
			work += 4302
		} else {
			if row.Function != 64 || row.Stack != 37640 {
				return fmt.Errorf("missing route entry")
			}
			work += 13528
		}
		if row.Cursor != 0 {
			return fmt.Errorf("unexpected route cursor")
		}
		work += 174*int64(steps) + 1 + travelCompare(first, origin) + travelAddress(first)
		if force == 1 || group == 19 {
			work++
		}
		if group == 19 {
			work++
		}
		row.Core = uint32(work)
		a.searches[group-1] = row.Core
		return nil
	}
	return fmt.Errorf("missing search exit")
}

// Two SINGLE subtractions per side per round compute the live counts.
// The normalization loop skips a byte when the leading eight bits vanish.
func remainingWork(initial, lost int) int64 {
	if lost == 0 {
		return 40
	}
	if lost == initial {
		return 115
	}
	width := bits.Len(uint(initial))
	gap := width - bits.Len(uint(lost))
	shift := width - bits.Len(uint(initial-lost))
	return [...]int64{107, 120, 125, 130, 135, 140, 137, 131, 124, 132}[gap] + int64(7*shift) - 43*boolCycle(shift >= 8)
}

func lossWork(n int) int64 {
	if n == 0 {
		return 40
	}
	if n == 1 {
		return 96
	}
	return [...]int64{0, 0, 100, 105, 110, 115, 120, 117, 111, 104}[bits.Len(uint(n))] + 5*boolCycle(n&(n+1) == 0)
}

// Only the unshielded player-2 interceptions of the deletion award.
// State is immediately after the detection draw. Keep the game's RNG
// independent of the arithmetic and dispatch accounting here.
func fighterWork(force, fighters int, state uint32) (int64, int, error) {
	if force < 1 || force >= 500 || fighters < 1 || fighters > 1000 {
		return 0, 0, fmt.Errorf("unsupported fighter timing")
	}
	rng := qbrng.New(state)
	var work int64
	a, b := 0, 0
	for a < force && b < fighters {
		// Force stays below 500, but the defender can exceed the
		// nine-bit loss increment table before the battle ends.
		if b >= 512 {
			return 0, 0, fmt.Errorf("unsupported ten-bit fighter losses")
		}
		roll := rng.Float32()
		work += 284 + boolCycle(fighters-b < 500) + 68 + 4*boolCycle(a > 0) + 4*boolCycle(b > 0)
		// A repeated word comparison continues past matching high
		// words. Exact equality also executes the final pair.
		work += travelCompare(fighters-b, 500) + 2*boolCycle(fighters-b == 500)
		work += travelCompare(force, a) + travelCompare(fighters, b)
		work += travelCompare(int(rng.State()), 1<<23)
		work += 2*(remainingWork(force, a)+remainingWork(fighters, b)) + 63 + drawWork(rng.State())
		if roll > .5 {
			work += lossWork(a)
			a++
		} else {
			work += lossWork(b)
			b++
		}
	}
	return work + remainingWork(fighters, b), b, nil
}

func (a *awardExecution) combat(group, force, fighters int, state uint32) error {
	if group < 1 || group > len(a.battles) {
		return fmt.Errorf("unexpected combat group")
	}
	work, loss, err := fighterWork(force, fighters, state)
	if err != nil {
		return err
	}
	// Bounded entry, report formatting and string dispatches outside
	// the fighter loop, including cold runtime binding on first use.
	report := map[int]int64{3: 603, 125: 621, 444: 633, 104: 603, 272: 627, 4: 585, 48: 636}
	if report[loss] == 0 {
		return fmt.Errorf("unsupported casualty report")
	}
	work += report[loss] + 1031 + 1243*boolCycle(group == 1)
	// A two-digit loss copies one more word. The three-digit
	// conversion also executes the short scan at 256 and above.
	work += boolCycle(loss >= 10 && loss < 100 || loss >= 256)
	for i, e := range a.path {
		if e.family() != 0 {
			break
		}
		if e.Function == 63 && e.Stack == 37612 && e.Size == 137 && e.Cursor == 0 {
			a.path[i].Core = uint32(work)
			a.battles[group-1] = a.path[i].Core
			return nil
		}
	}
	return fmt.Errorf("missing fighter read")
}
