package qbmaint

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// novemberPIC models the text-mode event list, not the CPU's IRQ service.
// Event times are relative to tick. Preserve each binary64 addition and
// tick subtraction, including when a transfer skips a pending draw.
type novemberPIC struct {
	tick  int64
	done  int
	nodes []NovemberEvent
}

const framePeriodBits = 0x402c893fb5d1ab60

func (p *novemberPIC) advance(n, used int64) (pit bool) {
	line := math.Float64frombits(0x3fa0452179570b9e)
	frame := math.Float64frombits(framePeriodBits)
	for p.nodes[0].Time*float64(n) <= float64(used) {
		e := p.nodes[0]
		p.nodes = slices.Delete(p.nodes, 0, 1)
		add := func(h uint32, delay float64) { p.nodes = append(p.nodes, NovemberEvent{h, e.Time + delay}) }
		switch e.Handler {
		case drawLine:
			p.done++
			if p.done < 400 {
				add(drawLine, line)
			}
		case verticalTimer:
			p.done = 0
			add(drawLine, line)
			add(verticalTimer, frame)
			add(0x2463bc, 412*line)
			add(0x2463a4, 414*line)
			add(0x246d6c, float64(400*line)+0.005)
		case pitTimer:
			pit = true
			add(pitTimer, 65536000.0/1193182)
		}
		slices.SortStableFunc(p.nodes, func(a, b NovemberEvent) int { return cmp.Compare(a.Time, b.Time) })
	}
	return pit
}

func (p *novemberPIC) roll() {
	p.tick++
	for i := range p.nodes {
		p.nodes[i].Time--
	}
}

type novemberDispatch struct {
	tick, cycles, left int64
	done               int
	nodes              []NovemberEvent
	deadline           float64
}

// propagateNovember takes only the alternating write/read handler positions
// and optionally the first pre-dispatch queue. With no seed the initial
// display phase is approximate until the first complete frame replacement.
func propagateNovember(n int64, positions []int64, seed *novemberPIC) ([]novemberDispatch, error) {
	return initialNovemberPIC().scan(n, positions, seed)
}

func initialNovemberPIC() novemberPIC {
	return novemberPIC{done: 400, nodes: []NovemberEvent{{verticalTimer, 5}, {pitTimer, 65536000.0 / 1193182}}}
}

// A handler may enter with zero balance at the end of the previous tick.
func (p *novemberPIC) enter(n, pos int64) (used, available int64) {
	for p.tick < (pos-1)/n {
		p.advance(n, n-1)
		p.roll()
	}
	used = pos - p.tick*n
	p.advance(n, used)
	return used, min(n-used, int64(p.nodes[0].Time*float64(n))-used)
}

func (p novemberPIC) scan(n int64, positions []int64, seed *novemberPIC) ([]novemberDispatch, error) {
	if n < 10000 || n > 15000 || len(positions) != 1998 {
		return nil, fmt.Errorf("invalid November scan")
	}

	out := make([]novemberDispatch, len(positions))
	last := p.tick * n
	for i, pos := range positions {
		if pos <= last || pos >= 2000*n {
			return nil, fmt.Errorf("invalid transfer position %d", i)
		}
		used, available := p.enter(n, pos)
		used += novemberTransferDebit(n, available, i%2 == 1)
		if used >= n {
			p.roll()
			used = 0
		}
		last = p.tick*n + used
		if i == 0 && seed != nil {
			if _, err := NovemberDeadline(n, n-used, seed.done, seed.nodes); err != nil {
				return nil, err
			}
			p.done, p.nodes = seed.done, slices.Clone(seed.nodes)
		}
		row := &out[i]
		row.tick, row.done, row.nodes = p.tick, p.done, slices.Clone(p.nodes)
		p.advance(n, used)
		row.deadline = p.nodes[0].Time
		var err error
		row.cycles, row.left, err = NovemberQueueSplit(n, n-used, row.deadline)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
