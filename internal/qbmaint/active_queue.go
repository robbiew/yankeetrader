package qbmaint

import (
	"fmt"
	"math"
)

// EstimateNovemberMountStartup estimates the first application TIMER position
// for the same launch at a new ASCII mount length. The caller supplies
// the original EXEC (call 13), loader read (23) and TIMER (122) positions.
// Prefer EstimateNovemberMountIO when call 8 is available.
// This fit only estimates slice changes. Small errors near a boundary
// can shift the answer by a millisecond. Never use it for exact replay.
func EstimateNovemberMountStartup(rate, length, target int, execPos, read, timer int64) (int64, error) {
	return estimateMount(rate, length, target, 0, execPos, read, timer)
}

// EstimateNovemberMountIO additionally uses the reference position of
// DOS call 8 (shell termination). No target observation is required.
func EstimateNovemberMountIO(rate, length, target int, exit, execPos, read, timer int64) (int64, error) {
	if exit <= 0 || exit >= execPos {
		return 0, fmt.Errorf("invalid shell exit position")
	}
	return estimateMount(rate, length, target, exit, execPos, read, timer)
}

func estimateMount(rate, length, target int, exit, execPos, read, timer int64) (int64, error) {
	if rate < 10000 || rate > 15000 ||
		length < 36 || length > 67 || target < 36 || target > 67 ||
		execPos <= 0 || read <= execPos || timer <= read || timer >= int64(rate)*55 {
		return 0, fmt.Errorf("invalid November mount control")
	}
	if length == target {
		return timer, nil
	}
	n := int64(rate)
	// Two shell intervals each add about 12 cycles plus eight
	// IO_WriteB delay units per additional byte on the pinned build.
	slope := 2 * (12 + 8*(n/1365))
	// The EXEC debit may already have clipped in the reference run.
	// Recompute it at the target position before aligning the loader reads.
	shift := slope * int64(target-length)
	if exit > 0 {
		if exit+shift <= 0 || novemberDateCall(n, exit) >= execPos {
			return 0, fmt.Errorf("invalid shell interval")
		}
		shift = novemberDateCall(n, exit+shift) - novemberDateCall(n, exit)
	}
	at := execPos + shift
	if at <= 0 {
		return 0, fmt.Errorf("invalid shifted EXEC")
	}
	shifted := novemberLoaderRead(n, at)
	result := timer + (shifted/n-read/n)*n
	if result <= shifted || result >= 55*n {
		return 0, fmt.Errorf("invalid startup anchor")
	}
	return result, nil
}

// Call 14 to 23 costs about 2,945 cycles plus two read charges.
// Intermediate short reads can also run out of cycles.
func novemberLoaderRead(rate, at int64) int64 {
	return novemberAfterExec(rate, at) + 2945 + 2*(rate/1024)
}

func novemberAfterExec(rate, at int64) int64 {
	return at + min(111*(rate/1024), rate-at%rate) + 17
}

// NovemberQueueSplit divides the resumed budget given the first future
// event after servicing due callbacks. Deadline is in milliseconds
// relative to the current PIC tick, not relative to the dispatch.
func NovemberQueueSplit(rate, budget int64, deadline float64) (int64, int64, error) {
	if rate < 10000 || rate > 15000 || budget <= 0 || budget > rate ||
		math.IsNaN(deadline) || math.IsInf(deadline, 0) || deadline*float64(rate) <= float64(rate-budget) {
		return 0, 0, fmt.Errorf("expected a future November event")
	}
	if deadline >= 1 {
		return budget, 0, nil
	}
	distance := math.FMA(deadline, float64(rate), -float64(rate-budget))
	cycles := max(int64(1), int64(distance))
	return cycles, budget - cycles, nil
}

// Each group updates the VGA cursor with four consecutive writes
// to 3d4/3d5. Exhaustion clips the entire group. Guest execution
// replenishes the budget between groups, never between its writes.
func novemberDateCall(rate, exit int64) int64 {
	at := exit
	for group := 0; group < 54; group++ {
		at += cursorGap(group)
		remaining := (rate - at%rate) % rate
		at += min(remaining, 4*(rate/1365))
	}
	return at + 5
}

func cursorGap(group int) int64 {
	if group%2 == 1 && group != 13 && group != 53 {
		return 8
	}
	return 4
}
