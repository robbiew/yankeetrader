package qbmaint

// transferPath describes a normalized normal-core path. Costs exclude
// the DOS data debit, the failed final cycle check and IRQ0. Each write
// has three op-21 runs of 25 iterations. The table records the first
// charged iteration, measured from the beginning of that write path.
// Bounds are inclusive, one-based port ordinals in the November scan.
type transferPath struct {
	through     int
	cost, first int64
}

var novemberWrites = [...]transferPath{
	{1, 1911, 303}, {2, 1889, 281}, {3, 1890, 285}, {6, 1889, 284},
	{7, 1889, 288}, {14, 1888, 287}, {15, 1897, 291}, {30, 1896, 290},
	{31, 1904, 294}, {62, 1903, 293}, {63, 1906, 297}, {126, 1903, 294},
	{127, 1904, 298}, {254, 1896, 290}, {255, 1897, 294}, {510, 1888, 285},
	{998, 1889, 289}, {999, 1890, 290},
}

func novemberPath(port, phase int) transferPath {
	switch phase {
	case 0:
		return transferPath{cost: 17} // write seek
	case 1:
		for _, path := range novemberWrites {
			if port <= path.through {
				return path
			}
		}
	case 2:
		return transferPath{cost: 163} // read seek
	case 3:
		// The next DATE allocation takes a different path at three ports.
		switch port {
		case 232:
			return transferPath{cost: 102}
		case 466:
			return transferPath{cost: 208}
		case 695:
			return transferPath{cost: 951}
		}
		return transferPath{cost: 106}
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
