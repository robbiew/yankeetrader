package qbmaint

import (
	"fmt"
	"math"
)

// NovemberEvent identifies a pinned arm64 DOSBox callback by its image
// offset and its queued time relative to the current PIC millisecond.
type NovemberEvent struct {
	Handler uint32
	Time    float64
}

const (
	drawLine      = 0x2465f4
	verticalTimer = 0x245e04
	pitTimer      = 0x26d2f8
)

// NovemberDeadline predicts the first future deadline for the retained
// 400-line text-mode dispatches. nodes is the ordered queue at entry.
// Only the next deadline is reconstructed. Latches, IRQ service and
// subsequent queue contents are outside this replay.
func NovemberDeadline(rate, budget int64, done int, nodes []NovemberEvent) (float64, error) {
	if rate < 10000 || rate > 15000 || budget < 1 || budget > rate || done < 0 || done > 400 || len(nodes) < 2 || len(nodes) > 6 {
		return 0, fmt.Errorf("invalid dispatch")
	}
	// Exact binary64 line interval measured at vga+0x160. Repeated
	// additions preserve the rounding of successive PIC_AddEvent calls.
	interval := math.Float64frombits(0x3fa0452179570b9e)
	seen := make(map[uint32]bool)
	next := math.Inf(1)
	due := func(at float64) bool { return at*float64(rate) <= float64(rate-budget) }
	for i, node := range nodes {
		at := node.Time
		if math.IsNaN(at) || at < -1 || at > 56 || seen[node.Handler] || i > 0 && at < nodes[i-1].Time {
			return 0, fmt.Errorf("invalid event %d", i)
		}
		seen[node.Handler] = true
		switch node.Handler {
		case drawLine, verticalTimer, pitTimer, 0x2463a4, 0x2463bc, 0x246d6c:
		default:
			return 0, fmt.Errorf("unknown callback")
		}
		if !due(at) {
			next = min(next, at)
			continue
		}
		line := done
		switch node.Handler {
		case verticalTimer:
			line = 0
		case drawLine:
		default:
			continue // no earlier replacement in this profile
		}
		// A draw consumes a line. The last draw does not enqueue another.
		for line < 400 && due(at) {
			line++
			at += interval
		}
		if line < 400 {
			next = min(next, at)
		}
	}
	if !seen[verticalTimer] || !seen[pitTimer] || seen[drawLine] != (done < 400) || math.IsInf(next, 1) {
		return 0, fmt.Errorf("unqualified queue")
	}
	return next, nil
}
