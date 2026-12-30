package qbmaint

import "fmt"

// EstimateNovemberBoot predicts the first application TIMER position
// (DOS call 122) from cycles/ms and ASCII mount path bytes alone. This
// models the pinned November launch, not arbitrary DOS shell configurations.
func EstimateNovemberBoot(rate, length int) (int64, error) {
	if rate < 10000 {
		return 0, fmt.Errorf("invalid November launch")
	}
	p, err := novemberBoot(int64(rate), length)
	return p.timer, err
}

type bootPositions struct {
	shell, mount, exit, date, exec, loader, read, seek, video, timer int64
}

func novemberBoot(n int64, length int) (bootPositions, error) {
	var p bootPositions
	if n < 8000 || n > 15000 || length < 36 || length > 67 {
		return p, fmt.Errorf("invalid November launch")
	}
	w, r := n/1365, n/1024
	// Initial host I/O has zero budget. The first guest writes begin
	// two cycles into the next tick. A group cannot replenish mid-write.
	at := n
	charge := func(gap, cost int64) { at += gap; at += min((-at%n+n)%n, cost) }
	cursor := func(groups int, first int64) {
		for i := 0; i < groups; i++ {
			gap := int64(4)
			if i == 0 {
				gap = first
			} else if i%2 == 1 && i != groups-1 && !(groups == 1630 && i%148 == 147) {
				gap = 8
			}
			charge(gap, 4*w)
		}
		at += 5
	}
	cursor(1630, 2)
	p.shell = at
	at += 35
	cursor(2*length+30, 4)
	p.mount = at
	at += 7
	cursor(2*length+74, 4)
	at++
	p.exit = at
	at = novemberDateCall(n, at)
	p.date = at
	cursor(36, 4)
	cursor(46, 4)
	cursor(46, 9)
	cursor(48, 332)
	p.exec = at
	at = novemberAfterExec(n, at)
	p.loader = at
	// The two short reads include 26 and 24 bytes at four cycles/byte.
	charge(2647, r+104)
	charge(30, r+96)
	p.read = at + 68
	p.seek = (p.read/n+2)*n + 23
	// Aggregate guest work and unclipped charges to call 120. The final
	// display setup has eight cursor updates and a 35-write palette burst.
	at = p.seek + 50927 + 72*r + w
	p.video = at
	for _, gap := range []int64{89, 106, 37, 57, 28, 54, 64, 52} {
		charge(gap, 4*w)
	}
	charge(119, r+35*w)
	charge(32, r)
	charge(3, w)
	charge(18, w)
	charge(2, w)
	p.timer = at + 326
	return p, nil
}
