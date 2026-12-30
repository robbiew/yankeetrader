package qbmaint

import (
	"fmt"
	"math"
)

const (
	firstTimerCall = 122
	firstWriteCall = 887
	lastReadCall   = 6877
)

// guestWork is an observed interval between DOS calls. Core includes
// nested execution (e.g. the clock handler). IO is byte-port work outside
// the core. Neither field is a PIC position or an event deadline.
type guestWork struct {
	Function, Bytes, Core, IO int64
}

type guestReplay struct {
	positions  []int64
	dispatches []novemberDispatch
}

// replayNovemberGuest reconstructs handler positions from independently
// counted work. It cannot predict the work of an unseen guest program.
func replayNovemberGuest(n int64, length int, work []guestWork, profile clockProfile) (guestReplay, error) {
	b, err := novemberBoot(n, length)
	if err != nil || len(profile.setup) != firstDateCall-firstTimerCall || len(profile.timers) != 999 || len(work) != lastReadCall-firstTimerCall {
		return guestReplay{}, fmt.Errorf("invalid November guest trace")
	}
	// The first frame has finished drawing, but the three end-of-frame
	// callbacks scheduled at the 5 ms vertical event are still pending.
	line := math.Float64frombits(0x3fa0452179570b9e)
	p := novemberPIC{tick: 5, done: 400, nodes: []NovemberEvent{
		{0x246d6c, 400*line + 0.005}, {0x2463bc, 412 * line}, {0x2463a4, 414 * line},
		{verticalTimer, math.Float64frombits(framePeriodBits)},
		{pitTimer, 65536000.0/1193182 - 5},
	}}
	at := b.timer
	out := guestReplay{positions: make([]int64, len(work)+1)}
	transfers := make([]int64, 0, 1998)
	var start novemberPIC
	for j, w := range work {
		i := firstTimerCall + j
		offset := i - (firstWriteCall - 1)
		if at >= 2000*n || w.Core < 0 || w.Core > 10*n ||
			w.IO < 0 || w.IO > n || w.Bytes < 0 || w.Bytes > RecordSize || w.Function < 0 || w.Function > 255 ||
			(w.Function != 63 && w.Function != 64 && w.Bytes != 0) || j == 0 && w.Function != 44 {
			return guestReplay{}, fmt.Errorf("invalid guest interval %d", i)
		}
		out.positions[j] = at
		if i >= firstDateCall {
			// Save the computed pre-scan state for the transfer-only
			// scheduler. Its second pass needs no DOS event observations.
			if i == firstWriteCall-1 {
				start = p
				start.nodes = append([]NovemberEvent(nil), p.nodes...)
			}
			phase := (offset + 5) % 6
			if w.Function != [6]int64{64, 66, 63, 42, 44, 66}[phase] {
				return guestReplay{}, fmt.Errorf("unexpected DOS call %d", i)
			}
			if phase == 0 || phase == 2 {
				if w.Bytes != RecordSize {
					return guestReplay{}, fmt.Errorf("short transfer %d", i)
				}
				transfers = append(transfers, at)
			}
		}
		used, cycles := p.enter(n, at)
		debit := 4 * w.Bytes
		var delay, extra int64
		if w.Function == 63 {
			delay = min(n/1024, cycles)
			debit += delay
		}
		// A transfer exhausting the slice defers draws. Subtract one from
		// queued times before adding the next line period in the new tick.
		used += debit
		if used >= n {
			p.roll()
			used = 0
		}
		begin := p.tick*n + used
		switch {
		case i < firstDateCall:
			cost := profile.setup[j]
			tail := cursorTail(i)
			if cost <= tail || cost > 10*n {
				return guestReplay{}, fmt.Errorf("invalid setup path %d", i)
			}
			if tail > 0 {
				extra = p.cursorDelay(n, used, cost, tail)
			}
			at, _, _ = p.runPath(n, used, transferPath{cost: cost + extra})
		case (i-firstDateCall)%6 == 0:
			at = p.runDate(n, used, (i-firstDateCall)/6+1)
		case (i-firstDateCall)%6 == 1:
			timer := profile.timers[(i-firstDateCall)/6]
			if timer.cost <= 0 || timer.cost > 10*n || len(timer.refunds) != 12 || len(timer.copies) < 2 || len(timer.copies) > 4 {
				return guestReplay{}, fmt.Errorf("invalid TIMER path %d", i)
			}
			for _, sequence := range [][]int64{timer.copies, timer.refunds} {
				var prev int64
				for _, c := range sequence {
					if c <= prev || c >= timer.cost {
						return guestReplay{}, fmt.Errorf("invalid copy at %d", i)
					}
					prev = c
				}
			}
			at, _, _ = p.runBursts(n, used, transferPath{cost: timer.cost}, timer.copies, timer.refunds)
		default:
			at, _, _ = p.runPath(n, used, novemberPath(offset/6+1, offset%6))
		}
		if w.IO != delay+extra || w.Core != 0 && at-begin-extra != w.Core {
			return guestReplay{}, fmt.Errorf("unexpected work at %d (core %d/%d, IO %d/%d)", i, at-begin-extra, w.Core, delay+extra, w.IO)
		}
	}
	out.positions[len(work)] = at
	transfers = append(transfers, at)
	out.dispatches, err = start.scan(n, transfers, nil)
	if err != nil {
		return guestReplay{}, err
	}
	return out, nil
}
