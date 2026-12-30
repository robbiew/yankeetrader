package qbmaint

const firstDateCall = 884

// One-based November port ordinal. For the first port the extra work
// follows the copies. Later exceptional paths shift the entire suffix.
func datePath(port int) (int64, [3]int64) {
	return novemberHeap.datePath(port)
}
func (h *heapScan) datePath(port int) (int64, [3]int64) {
	var prefix, suffix int64
	if port == 1 {
		suffix = 813
	}
	for _, cost := range h[port-1].extra[:6] {
		prefix += cost
	}
	return 3347 + prefix + suffix, [3]int64{2700 + prefix, 2842 + prefix, 2884 + prefix}
}

func (p *novemberPIC) runDate(n, used int64, port int) int64 {
	cost, copies := datePath(port)
	at, _, _ := p.runBursts(n, used, transferPath{cost: cost}, copies[:], nil, nil)
	return at
}

// One instruction profile shared across rates plus the original port block.
type clockProfile struct {
	radio         *radioPlan
	addedMessages int
	messageKind   string
	setup         map[int]instructionPath
	ports         []byte
}

type timerWork struct {
	cost                    int64
	copies, refunds, widths []int64
}

// VGA cursor updates issue four byte writes before the next DOS call.
// At the end of each output block the return path takes eight more cycles.
func cursorTail(i int) int64 {
	for _, block := range [][2]int{
		{131, 131}, {133, 166}, {168, 193}, {195, 195}, {197, 223}, {225, 225},
		{227, 259}, {289, 289}, {291, 317}, {670, 670}, {672, 744},
		{746, 746}, {850, 850}, {852, 879},
	} {
		if i == block[1] {
			return 70
		}
		if i >= block[0] && i < block[1] {
			return 62
		}
	}
	return 0
}

func (p novemberPIC) cursorDelay(n, used, cost, tail int64) (int64, []int64) {
	p.nodes = append([]NovemberEvent(nil), p.nodes...)
	at, _, _ := p.runPath(n, used, transferPath{cost: cost - tail})
	left := min(n, int64(p.nodes[0].Time*float64(n))) - (at - p.tick*n)
	limit := 4 * (n / 1365)
	// A clipped cursor write exits the decoder. When a fractional
	// deadline leaves one cycle before rollover, the one-cycle
	// restart still runs before the failed check (6500, call 696).
	if left > 0 && left < limit && at+left == (p.tick+1)*n-1 {
		return left, []int64{cost - tail + left}
	}
	return max(0, min(left, limit)), nil
}

func (w *timerWork) copySite(at, width int64) {
	if width > 0 {
		w.copies = append(w.copies, at)
		w.widths = append(w.widths, width)
	}
}
