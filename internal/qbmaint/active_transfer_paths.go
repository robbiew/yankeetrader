package qbmaint

import "math/bits"

// transferPath describes a normalized normal-core path. Costs exclude
// the DOS data debit, the failed final cycle check and IRQ0. Each write
// has three op-21 runs of 25 iterations. The model records the first
// charged iteration, measured from the beginning of that write path.
type transferPath struct {
	cost, first int64
}

// The same alignment routine runs before and after the three copies.
// At guest PC 9b5c3 shifts below six take the three-instruction loop
// at 9b5f6. Larger gaps shift by a byte, then correct in either
// direction (four instructions per right shift at 9b5db).
func writeAlignment(gap int) int64 {
	switch {
	case gap < 6:
		return int64(3 + 3*gap)
	case gap < 8:
		return int64(11 + 4*(8-gap))
	case gap == 8:
		return 10
	default:
		return int64(11 + 3*(gap-8))
	}
}

func novemberWrite(port int) transferPath {
	width := bits.Len(uint(port))
	next := bits.Len(uint(port + 1))
	// Dispatches outside the alignment routine. Port one takes a
	// distinct initialization path. A carry adds four dispatches.
	first := 275 + writeAlignment(width-1)
	if port == 1 {
		first = 303
	} else if next != width {
		first += 4
	}
	if port+1 == PortCount {
		first++ // op 25 compares a second byte
	}
	// Dispatch gaps between the three op-21 sites are 435 and 440.
	// Each site adds 24 more iterations. Three moves and a fill
	// add 15, 7, 7 and 3 iterations beyond their dispatches.
	const copies = 435 + 440 + 3*24 + 15 + 7 + 7 + 3
	return transferPath{first: first, cost: first + copies + 612 + writeAlignment(12-next)}
}

func novemberPath(port, phase int) transferPath { return novemberHeap.transfer(port, phase) }
func (h *heapScan) transfer(port, phase int) transferPath {
	switch phase {
	case 0:
		return transferPath{cost: 17} // write seek
	case 1:
		if port > 0 && port < PortCount {
			return novemberWrite(port)
		}
	case 2:
		return transferPath{cost: 163} // read seek
	case 3:
		return transferPath{cost: 106 + h[port-1].extra[18]}

	}
	panic("invalid November transfer path")
}

// runPath starts after the DOS debit and ends on entry to the next
// DOS handler. Service can begin at a dispatch, even if the PIT edge
// fell inside a previous transfer. Return the inferred IRQ entry position.
func (p *novemberPIC) runPath(n, used int64, path transferPath) (at, irq, service int64) {
	return p.runBursts(n, used, path, nil, nil, nil)
}

// An op-25 comparison finishes its charged iterations even when the
// grant expires during the instruction. DATE copies have unit width.
// Offsets exclude interrupt service.
func (p *novemberPIC) runBursts(n, used int64, path transferPath, copies, widths, refunds []int64) (at, irq, service int64) {
	var spent, lost int64
	for {
		interrupted := p.advance(n, used)
		grant := min(n-used, max(1, int64(p.nodes[0].Time*float64(n))-used))
		if interrupted {
			irq = p.tick*n + used
			// With two seek instructions left, the observed decoder executes
			// one more before vector 8 (11011 Base, call 1408). It is already
			// included in foreground work. No extra cycle is charged.
			if path.cost == 17 && spent == 15 {
				irq++
			}
			// The measured INT 08h path includes INT 1Ch. Model the single
			// write delay after eleven cycles, clipped to the current grant.
			delay := n / 1365
			if grant >= 11 {
				delay = min(delay, grant-11)
			}
			service = 15 + delay
		}
		remaining := path.cost + service + lost - spent
		if remaining <= grant {
			return p.tick*n + used + remaining, irq, service
		}
		if path.first != 0 {
			// These repeated string operations can finish past zero. The
			// other observed copies split across decoder invocations.
			for _, offset := range [...]int64{0, 474, 945} {
				start := path.first + offset + service
				if spent+grant >= start && spent+grant < start+24 {
					grant = start + 24 - spent
				}
			}
		}
		// Consume ordered sites as foreground execution passes them.
		// New service can move the apparent boundary backwards.
		boundary := spent + grant - service - lost
		for len(copies) > 0 && copies[0] <= boundary {
			width := int64(1)
			if len(widths) > 0 {
				width, widths = widths[0], widths[1:]
			}
			grant += max(0, copies[0]+width-boundary)
			copies = copies[1:]
		}
		// After op 8, op 17 normally returns a cycle. At an exact
		// grant boundary the refund disappears, shifting later offsets.
		boundary = spent + grant - service - lost
		for len(refunds) > 0 && refunds[0] <= boundary {
			if refunds[0] == boundary {
				lost++
			}
			refunds = refunds[1:]
		}
		spent += grant
		used += grant + 1 // normal core's final unsuccessful cycle check
		if used >= n {
			p.roll()
			used = 0
		}
	}
}
