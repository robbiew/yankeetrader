package qbmaint

import (
	"fmt"
	"math/bits"
)

func decimalCounts(n int) (digits, sum int) {
	for ; n > 0; n /= 10 {
		digits++
		sum += n % 10
	}
	return
}

// The runtime scales the positive integer by a decimal power selected
// by its binary width. Each residual left shift, successful digit
// subtraction and final borrow costs six dispatches. Emit three per digit.
func decimalWork(n int) int64 {
	if n < 1 || n > 97337 {
		return 0
	}
	digits, sum := decimalCounts(n)
	width := bits.Len(uint(n))
	// Low three exponent bits of 10^17 down through 10^13.
	scale := [...]int{0, 1, 1, 1, 6, 6, 6, 6, 2, 2, 2, 7, 7, 7, 4, 4, 4, 4}
	shifts := (width + scale[width]) & 7
	return int64(468 + 6*(shifts+11+sum) + 3*digits)
}

// Replace TIME, the movement announcement, the route scan and final
// deposit. Ascending desertion and descending idle scans are separate.
func (a *awardExecution) move(route []int, work int64, force int, state uint32) error {
	if len(route) < 2 || len(a.tailPositions) < 2 || len(a.tailPositions) > 4 || force != 1 && force != 97337 {
		return fmt.Errorf("unsupported award movement")
	}
	for _, s := range route {
		if s < 1 || s > 3000 {
			return fmt.Errorf("invalid movement sector")
		}
	}
	origin, target := route[0], route[len(route)-1]
	if origin < 256 || state >= 1<<24 || int(float32(state)/float32(1<<24)*3000)+1 != target {
		return fmt.Errorf("unqualified movement draw")
	}
	cold := boolCycle(len(a.tailPositions) == 2)
	// Reuse the late draw through INT(RND*3000)+1. This caller
	// aligns the origin instead of seeking directly to the target.
	work += 174*int64(len(route)-1) + 1
	work += targetWork(state, target)
	work += 14023 + candidateAlignment(bits.Len(uint(origin))-6) + 189*cold
	fd, _ := decimalCounts(force)
	od, _ := decimalCounts(origin)
	start := 41 + fd + od
	end := start + 2*(len(route)-1)
	if len(a.path) < end+4 || a.path[0].family() != 1 {
		return fmt.Errorf("short movement path")
	}
	path := a.path[:end+4]
	a.scan.index += len(path)
	path[0].Core = uint32(work)
	path[0].Cursor = uint32(work - 62)
	for j := 1; j < start; j++ {
		e := &path[j]
		stack := uint16(37638)
		if j == 6+fd || j == start-3 || j == start-1 {
			stack = 37640
		}
		if e.Function != 64 || e.Size != 1 || e.Stack != stack {
			return fmt.Errorf("invalid movement announcement")
		}
		core, after := int64(190), int64(62)
		switch {
		case j == 4:
			// The wide force takes 12 more multiply dispatches.
			// Each printed digit shortens the leading zero scan.
			core = decimalWork(force) + 192 - int64(fd) + 12*boolCycle(force > 1) + 27*cold
		case j == 5+fd || j == start-4:
			core = 196
		case j == 6+fd:
			core = 258 + 27*cold
		case j == 36+fd:
			// SINGLE uses four dispatches per shift and a high
			// decimal group if the scaled value reaches 100 million.
			width := bits.Len(uint(origin))
			shifts, power := width+1-8, 100000
			if width == 12 {
				shifts, power = 2, 10000
			}
			core = int64(464+4*shifts+2*od) + 4*boolCycle(origin*power >= 100000000) + 27*cold
		case j == start-3:
			core, after = 295, 70
		case j == start-2:
			core, after = 25, 25
		case j == start-1:
			core = 359 + travelAddress(route[1]) + 189*cold
			after = core
		case j > 4 && j < 5+fd || j > 36+fd:
			core = 192
		}
		e.Core, e.Cursor = uint32(core), uint32(core-after)
	}
	for j := start; j < len(path); j++ {
		e := &path[j]
		write := j >= end+2
		if j%2 == start%2 {
			if e.Function != 66 || e.Stack != 37644 || e.Cursor != 0 || e.Size != 0 {
				return fmt.Errorf("movement seek")
			}
			e.Core = 163
			if write {
				e.Core = 17
			}
			continue
		}
		if e.Stack != 37652 || e.Size != 137 || e.Cursor != 0 || (!write && e.Function != 63) || (write && e.Function != 64) {
			return fmt.Errorf("movement record")
		}
		switch j {
		case end + 3:
			// Resume the descending scan at record origin-1+51.
			e.Core = uint32(393 + boolCycle(origin+50 >= 512))
		case end + 1:
			e.Core = uint32(566 + 201*cold)
		case end - 1:
			e.Core = uint32(688 + 135*cold)
		default:
			e.Core = uint32(571 + travelAddress(route[2+(j-start)/2]) + 417*cold*boolCycle(j == start+1))
		}
	}
	return nil
}
