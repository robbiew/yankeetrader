package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"math"
	"math/bits"
	"slices"
	"sync"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// The BRUN30 path at 9b651 shifts five instructions per leading zero.
// Its byte shortcut uses two fewer dispatches than the unshifted path.
func drawWork(state uint32) int64 {
	zeros := bits.LeadingZeros32(state) - 8
	work := int64(5 * zeros)
	if zeros >= 8 {
		work -= 42
	}
	return work
}

// Align the operands of a SINGLE addition. Reversing the operands when
// the addend is larger costs three dispatches before the alignment loop.
func candidateAlignment(gap int) int64 {
	if gap < 0 {
		return 3 + candidateAlignment(-gap)
	}
	if gap == 0 {
		return 0
	}
	return 3 + writeAlignment(gap)
}

// TIME through the sector seek. The fixed dispatches include the three
// extra string iterations. Only the November ticks 36 and 37 occur here.
func candidateSelection(state uint32, candidate int, late bool) int64 {
	work := int64(1618) + targetWork(state, candidate) + travelAddress(candidate)
	if late {
		work += 38
	}
	return work
}

// Shared draw, multiply and INT(product)+1 before caller-specific addressing.
func targetWork(state uint32, candidate int) int64 {
	work := scaledDrawWork(state, 3000)
	a, b := bits.Len(uint(candidate-1)), bits.Len(uint(candidate))
	work += candidateAlignment(a - 1)
	if a < 8 {
		work++
	}
	if a != b {
		work += 4
	}
	return work
}

func scaledDrawWork(state uint32, bound uint64) int64 {
	work := drawWork(state)
	// Test the low word of the normalized mantissa product at 9b705.
	// The callers scale the 24-bit draw by 100, 2999 or 3000.
	product := uint64(state) * bound
	shift := bits.Len64(product) - 24
	if shift+bits.LeadingZeros32(state)-8 < bits.Len64(bound) {
		work++
	}
	if (state<<(bits.LeadingZeros32(state)-8))*uint32(bound<<(24-bits.Len64(bound)))&0xffff != 0 {
		work++
	}
	if shift > 0 {
		half := uint64(1) << (shift - 1)
		remainder := product & (2*half - 1)
		if remainder >= half {
			work += 2
		}
		if remainder == half {
			work += 3
		}
	}
	return work
}

// After the read, an unsuccessful revenge search scans records 2..51.
// Work is counted on a private copy of the post-selection RNG state.
func candidateScan(state uint32, attempt int, first bool, cloak [2]float32) int64 {
	rng := qbrng.New(state)
	// Entry, loop exit and one extra comparison iteration.
	work := int64(227 + 214 + 1)
	if first {
		// Cold prefix, first record and tail.
		work += 54 + 246 + 54
	}
	for id := 2; id <= 51; id++ {
		roll := rng.Float32()
		work += 332 + 3*int64(bits.Len(uint(id))-2) + drawWork(rng.State())
		switch id {
		case 3, 44:
			threshold := cloak[0]
			if id == 3 {
				work += 14
			} else {
				work += 10
				threshold = cloak[1]
			}
			if roll < threshold {
				work--
			}
			// The positive SINGLE comparison reads a second word when
			// the exponent and upper mantissa byte agree.
			if math.Float32bits(roll)>>16 == math.Float32bits(threshold)>>16 {
				work++
			}
		case 7, 15, 31:
			work += 4
		}
	}
	work += messageOrdinal(attempt, true) - 6
	// Compare the second byte against the limit.
	if attempt == 24 {
		work++
	}
	return work
}

// The first seven groups already have a preferred target. After the
// death, groups 8 through 19 scan all players. The last TIME of group
// 19 closes the mobile observation before the following seek.
func candidateCosts(state uint32, candidate, group, attempt int, late bool, cloak [2]float32) [3]int64 {
	selection := candidateSelection(state, candidate, late)
	// 27 dispatches including one 137-byte repeated move.
	const seek = 27 + 136
	if group < 8 {
		if group == 1 {
			return [3]int64{selection + 81, seek, 1353 + 6}
		}
		return [3]int64{selection, seek, 804 + 6}
	}
	scan := candidateScan(state, attempt, group == 8 && attempt == 1, cloak)
	if attempt == 25 {
		// Replace the retry tail with the route decision and cursor
		// setup. Group 14 compares the second word against the threshold.
		scan += 550
		switch {
		case group == 14:
			scan++
		case group == 15:
			scan += 35
		case group > 15:
			scan += 8
		}
	}
	return [3]int64{selection, seek, scan}
}

func candidatePath(path []awardService) bool {
	return len(path) >= 4 && path[0].family() == 1 && path[1].Function == 66 &&
		path[2].Function == 63 && path[2].Size == 137
}

func (a *awardExecution) candidate(state uint32, candidate, group, attempt int, cloak [2]float32) error {
	retry := group >= 8 && attempt < 25
	if !a.pending || group < 1 || group > 19 || group < 8 && attempt != 1 || attempt < 1 || attempt > 25 || !candidatePath(a.path) || retry != (a.path[3].family() == 1) {
		return fmt.Errorf("unexpected candidate path")
	}
	late := a.at*1193182 >= 65536*2_000_000_000
	for k, cost := range candidateCosts(state, candidate, group, attempt, late, cloak) {
		e := a.path[0]
		a.path = a.path[1:]
		e.Core = uint32(cost)
		e.Cursor = 0
		if k == 2 && !retry {
			e.Cursor = e.Core - 62
		}
		a.mobileStep(e)
	}
	a.pending = false
	a.candidates++
	if retry {
		a.retries++
	}
	return nil
}

// The mask strips exits and IRQ work from the original mobile path.
// Candidate service costs are replaced in full after the corresponding draw.
//
//go:embed mobile_exits.gz
var originalExits []byte

var mobileExits = sync.OnceValues(func() ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(originalExits))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	raw, err := io.ReadAll(r)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "01d301269328b00069ad1e436468140274ac122c3800a3d62282d726856654cc" {
		return nil, fmt.Errorf("changed mobile decoder exits")
	}
	return raw, nil
})

// Until the first mobile TIME service the existing setup model owns the
// queue. Then replay only foreground work and reschedule IRQ0 and restarts.
func (a *awardExecution) beginMobile(exits []byte) error {
	if len(exits) > len(a.path) || len(exits) == 0 || a.path[0].family() == 0 || a.path[len(exits)-1].family() == 0 {
		return fmt.Errorf("mobile path extent")
	}
	path := slices.Clone(a.path[:len(exits)])
	for i, mask := range exits {
		e := &path[i]
		irq := uint32(mask>>7) * 1480
		debit := uint32(mask&63) + irq
		before := uint32(mask >> 6 & 1)
		if e.Cursor != 0 {
			before += irq
		}
		if e.Core <= debit || e.Cursor < before || e.Cursor-before >= e.Core-debit {
			return fmt.Errorf("invalid mobile decoder adjustment at %d", i)
		}
		e.Core -= debit
		e.Cursor -= before
	}
	a.path = path
	a.mobile = true
	return nil
}

func (a *awardExecution) complete() bool {
	// Three services of the final retry are consumed. The route and
	// fighter costs have been generated but its remaining services are pending.
	return !a.pending && len(a.path) == 18144-3 && a.battles[6] != 0 && a.searches[18] != 0 && a.candidates == 307 && a.retries == 288 && a.interrupts == 1 && a.travelGroups == 19 && a.travelSteps == 482
}

func (a *awardExecution) runCore(work uint32) {
	used := a.at - a.queue.tick*awardRate
	if used >= awardRate {
		a.queue.roll()
		used -= awardRate
	}
	var irq int64
	a.at, irq, _ = a.queue.runPath(awardRate, used, transferPath{cost: int64(work)})
	if irq != 0 {
		a.interrupts++
	}
}

func (a *awardExecution) mobileStep(e awardService) {
	a.transfer(e)
	if e.Cursor != 0 {
		a.runCore(e.Cursor)
		_, left := a.queue.enter(awardRate, a.at)
		delay := 4 * (awardRate / 1365)
		a.at += min(left, delay)
		// A clipped cursor leaves a failed decoder check. At a millisecond
		// boundary that check consumes no cycles from the next grant.
		if left <= delay && a.at%awardRate != 0 {
			a.at++
		}
	}
	a.runCore(e.Core - e.Cursor)
}
