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
func replayNovemberGuest(n int64, length int, work []guestWork) (guestReplay, error) {
	b, err := novemberBoot(n, length)
	if err != nil || len(work) != lastReadCall-firstTimerCall {
		return guestReplay{}, fmt.Errorf("invalid November guest trace")
	}
	// Startup has no active text draws at TIMER. The first complete
	// text frame begins one frame period after the 5 ms vertical event.
	p := novemberPIC{tick: 5, done: 400, nodes: []NovemberEvent{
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
		modeled := offset >= 0 && offset%6 < 4
		if at >= 2000*n || (!modeled && w.Core == 0) || w.Core < 0 || w.Core > 10*n ||
			w.IO < 0 || w.IO > n || w.Bytes < 0 || w.Bytes > RecordSize || w.Function < 0 || w.Function > 255 ||
			(w.Function != 63 && w.Function != 64 && w.Bytes != 0) || j == 0 && w.Function != 44 {
			return guestReplay{}, fmt.Errorf("invalid guest interval %d", i)
		}
		out.positions[j] = at
		if i >= firstWriteCall-1 {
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
		extra := w.IO
		if w.Function == 63 {
			delay := min(n/1024, cycles)
			debit += delay
			extra = 0
			// Call 850 is followed by a cursor update in the same interval.
			if i == 850 {
				extra = 4 * (n / 1365)
			}
			if w.IO != delay+extra {
				return guestReplay{}, fmt.Errorf("read delay mismatch at %d", i)
			}
		}
		if i >= firstWriteCall-1 && extra != 0 {
			return guestReplay{}, fmt.Errorf("unexpected scan I/O at %d", i)
		}
		// A transfer exhausting the slice defers draws. Subtract one from
		// queued times before adding the next line period in the new tick.
		used += debit
		if used >= n {
			p.roll()
			used = 0
		}
		if modeled {
			begin := p.tick*n + used
			at, _, _ = p.runPath(n, used, novemberPath(offset/6+1, offset%6))
			if w.Core != 0 && at-begin != w.Core {
				return guestReplay{}, fmt.Errorf("unexpected transfer work at %d", i)
			}
		} else {
			at = p.tick*n + used + w.Core + extra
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
