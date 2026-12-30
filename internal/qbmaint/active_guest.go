package qbmaint

import (
	"crypto/sha256"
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
	mail       []byte
	positions  []int64
	dispatches []novemberDispatch
	costs      []guestWork
}

// replayNovemberGuest reconstructs handler positions from independently
// counted work. It cannot predict the work of an unseen guest program.
func replayNovemberGuest(n int64, length int, work []guestWork, profile clockProfile) (guestReplay, error) {
	if profile.addedMessages != 0 || profile.radio != nil {
		return guestReplay{}, fmt.Errorf("changed radio input requires a separate observation")
	}
	out, err := predictNovemberGuest(n, length, work, profile)
	if err != nil {
		return guestReplay{}, err
	}
	for j, w := range work {
		expected := out.costs[j]
		if w.IO != expected.IO || w.Core != 0 && w.Core != expected.Core {
			return guestReplay{}, fmt.Errorf("unexpected work at %d (core %d/%d, IO %d/%d)", firstTimerCall+j, expected.Core, w.Core, expected.IO, w.IO)
		}
	}
	return out, nil
}

// predictNovemberGuest uses only function and byte counts from the call
// sequence. Observed core and I/O charges are checked by the caller.
func predictNovemberGuest(n int64, length int, work []guestWork, profile clockProfile) (guestReplay, error) {
	b, err := novemberBoot(n, length)
	if err != nil || len(profile.ports) != PortCount*RecordSize || len(work) != lastReadCall-firstTimerCall {
		return guestReplay{}, fmt.Errorf("invalid November guest trace")
	}
	if n < 10000 && !lateClockControl(n, length, profile.ports) {
		return guestReplay{}, fmt.Errorf("unqualified late clock control")
	}
	if !fullNovemberLayout(profile.ports) && !partialNovemberLayout(profile.ports) && !thresholdNovemberLayout(profile.ports) &&
		fmt.Sprintf("%x", sha256.Sum256(profile.ports)) != "7ac0f9e0ec8aabf003d0d1a8811fad65d88047e0a4d40b7e61d9de2e78016dd0" { // Quarter
		return guestReplay{}, fmt.Errorf("unsupported November timing inventory")
	}
	p := novemberVideoQueue()
	at := b.timer
	// The historical core counters stop at entry to the final read.
	// Continue from the same scheduler state using the fixed record size
	// and DATE shape. No measured final interval or handler position enters.
	work = append(work[:len(work):len(work)], guestWork{Function: 63, Bytes: RecordSize}, guestWork{Function: 42})
	transfers := make([]int64, 0, 1998)
	var start novemberPIC
	var scan timerScan
	added := profile.addedMessages
	if added != 0 {
		standard := length == 60 && messageLaunchAllowed(n, added+2, profile.messageKind)
		if added < 0 || added > 6 || (profile.radio == nil && !standard) || fmt.Sprintf("%x", sha256.Sum256(profile.ports)) != basePortHash {
			return guestReplay{}, fmt.Errorf("unsupported message control")
		}
		if profile.radio == nil {
			heap := modelNovemberHeap(added)
			scan.heap = &heap
		}
		// Repeat the second seek/read/seek/write quartet before closing the file.
		const idx = 359 - firstTimerCall
		expanded := make([]guestWork, 0, len(work)+4*added)
		expanded = append(expanded, work[:idx]...)
		for k := 0; k < added; k++ {
			expanded = append(expanded, work[idx-4:idx]...)
		}
		work = append(expanded, work[idx:]...)
	}
	out := guestReplay{costs: make([]guestWork, len(work)), positions: make([]int64, len(work)+1)}
	if radio := profile.radio; radio != nil {
		if added != max(0, radio.records-2) || !radio.allowed(n, length) {
			return guestReplay{}, fmt.Errorf("unsupported radio launch")
		}
		heap := modelNovemberHeap(len(radio.mail)/86 - 2)
		scan.heap = &heap
		out.mail = radio.mail
	}
	residual := len(profile.setup)
	j := 0
	for k, w := range work {
		actual := firstTimerCall + k
		i := setupIndex(actual, added)
		offset := i - (firstWriteCall - 1)
		if at >= novemberPositionLimit(n) || w.Core < 0 || w.Core > 10*n ||
			w.IO < 0 || w.IO > n || w.Bytes < 0 || w.Bytes > RecordSize || w.Function < 0 || w.Function > 255 ||
			(w.Function != 63 && w.Function != 64 && w.Bytes != 0) || j == 0 && w.Function != 44 {
			return guestReplay{}, fmt.Errorf("invalid guest interval %d", i)
		}
		if profile.radio.skip(actual) {
			if actual == i && setupLoop(i).Core == 0 {
				path, ok := profile.setup[i]
				if !ok || path.Function != w.Function || path.cost() == 0 {
					return guestReplay{}, fmt.Errorf("invalid omitted path %d", i)
				}
				residual--
			}
			continue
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
			loop := setupLoop(i)
			cost := loop.Core
			if cost == 0 {
				path, ok := profile.setup[i]
				if !ok || path.Function != w.Function {
					return guestReplay{}, fmt.Errorf("missing or mismatched setup path %d", i)
				}
				cost = path.cost()
				if i == actual || i > 358 {
					residual--
				}
			} else if w.Function != loop.Function || w.Bytes != loop.Bytes {
				return guestReplay{}, fmt.Errorf("unexpected loop call %d", i)
			}
			cost += messageDelta(actual, added)
			refunds := setupRefunds(i)
			if profile.radio != nil {
				cost, refunds = profile.radio.path(actual, cost, refunds)
			}
			tail := cursorTail(i)
			if cost <= tail || cost > 10*n {
				return guestReplay{}, fmt.Errorf("invalid setup path %d", i)
			}
			var burst []int64
			if tail > 0 {
				extra, burst = p.cursorDelay(n, used, cost, tail)
			}
			// The same op-17 refund rule applies to these pre-scan paths.
			at, _, _ = p.runBursts(n, used, transferPath{cost: cost + extra}, burst, nil, refunds)
		case (i-firstDateCall)%6 == 0:
			cost, sites := scan.layout().datePath((i-firstDateCall)/6 + 1)
			at, _, _ = p.runBursts(n, used, transferPath{cost: cost}, sites[:], nil, nil)
		case (i-firstDateCall)%6 == 1:
			jport := (i - firstDateCall) / 6
			rec := profile.ports[jport*RecordSize : (jport+1)*RecordSize]
			timer, err := scan.novemberTimer(jport+1, rec, n, out.positions[j-1], at)
			if err != nil {
				return guestReplay{}, err
			}
			if timer.cost <= 0 || timer.cost > 10*n || len(timer.refunds) != 12 || len(timer.copies) < 2 || len(timer.copies) > 6 {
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
			at, _, _ = p.runBursts(n, used, transferPath{cost: timer.cost}, timer.copies, timer.widths, timer.refunds)
		default:
			at, _, _ = p.runPath(n, used, scan.layout().transfer(offset/6+1, offset%6))
		}
		out.costs[j] = guestWork{w.Function, w.Bytes, at - begin - extra, delay + extra}
		j++
	}
	if residual != 0 {
		return guestReplay{}, fmt.Errorf("unused setup paths")
	}
	out.positions = out.positions[:j+1]
	out.costs = out.costs[:j]
	out.positions[j] = at
	// The slow controls only observe handler positions and decoder
	// work. Leave the separate transfer queue replay in its original range.
	if n < 10000 {
		return out, nil
	}
	out.dispatches, err = start.scan(n, transfers, nil)
	if err != nil {
		return guestReplay{}, err
	}
	return out, nil
}

func setupRefunds(i int) []int64 {
	switch i {
	case 275:
		return []int64{117}
	case 352:
		return []int64{309, 559, 809, 977}
	case 356:
		return []int64{165, 328, 491, 632}
	}
	return nil
}

func thresholdNovemberLayout(ports []byte) bool {
	switch fmt.Sprintf("%x", sha256.Sum256(ports)) {
	case "8d3f92f765e98bbc566c6e1a896607f31b5fb293da1db99bfc7cbfcf8ee1a0fa",
		"a2100882988ac97f571c61cea0a4074cd7bde317a2ac8221b9f5f49b416dd227",
		"318467471efb9149be0f8a9c47adc8806ee1d15e68034531f836727f14fe2ff5":
		return true
	}
	return false
}

// Restrict private forecasts to observed rate, mount and inventory combinations.
func lateClockControl(rate int64, length int, ports []byte) bool {
	if length != 60 {
		edges := (rate == 6000 || rate == 6500) && (length == 36 || length == 67)
		transition := rate == 6500 && (length == 55 || length == 56)
		return (edges || transition) && fmt.Sprintf("%x", sha256.Sum256(ports)) == basePortHash
	}
	switch fmt.Sprintf("%x", sha256.Sum256(ports)) {
	case basePortHash:
		return rate == 6000 || rate == 6250 || rate == 6500 || rate == 6750 || rate == 7000 || rate == 7500 || rate == 8000 || rate == 9000
	case "f1877d04ced45907c6c8113e7a8aa35e67e6e06621e58999d871eaa7928af9d5":
		return rate == 6750 || rate == 8500
	case "6a587d7fa894391003ef1d61819fb389e24a0e3572ea71b2494672b8a238234d":
		return rate == 7200 || rate == 9500
	}
	return false
}

func novemberPositionLimit(rate int64) int64 {
	if rate < 6750 {
		return 2800 * rate
	}
	if rate < 8000 {
		return 2500 * rate
	}
	if rate == 8000 {
		return 2100 * rate
	}
	return 2000 * rate
}

func novemberVideoQueue() novemberPIC {
	// The first frame has finished drawing, but the three end-of-frame
	// callbacks scheduled at the 5 ms vertical event are still pending.
	line := math.Float64frombits(0x3fa0452179570b9e)
	return novemberPIC{tick: 5, done: 400, nodes: []NovemberEvent{
		{0x246d6c, 400*line + 0.005}, {0x2463bc, 412 * line}, {0x2463a4, 414 * line},
		{verticalTimer, math.Float64frombits(framePeriodBits)},
		{pitTimer, 65536000.0/1193182 - 5},
	}}
}
