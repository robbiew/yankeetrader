package qbmaint

// Visits groups guest instruction addresses by execution frequency
// (visits per site, number of sites). Repeats holds CX iterations for
// string instructions, with split invocations rejoined. Each site
// already includes one dispatch, even if a zero count refunds it.
type instructionPath struct {
	Function int64
	Visits   [][2]int64
	Repeats  []int64
}

func (p instructionPath) cost() int64 {
	var cost, prev int64
	for _, v := range p.Visits {
		if v[0] <= prev || v[0] > 65535 || v[1] <= 0 || v[1] > 65535 {
			return 0
		}
		cost += v[0] * v[1]
		prev = v[0]
	}
	if cost < int64(len(p.Repeats)) {
		return 0
	}
	for _, count := range p.Repeats {
		if count < 0 || count > 65535 {
			return 0
		}
		cost += count - 1
	}
	return cost
}

// setupLoop returns the call shape and foreground work of repeated
// setup paths. Cursor I/O, service and missed refunds are charged later.
// Zero means a non-loop path still derived from the instruction profile.
func setupLoop(i int) guestWork {
	seek := func(cost int64) guestWork { return guestWork{Function: 66, Core: cost} }
	read := func(cost int64) guestWork { return guestWork{Function: 63, Bytes: RecordSize, Core: cost} }
	write := func(cost int64) guestWork { return guestWork{Function: 64, Bytes: RecordSize, Core: cost} }
	char := func(cost int64) guestWork { return guestWork{Function: 64, Bytes: 1, Core: cost} }
	// Three open/create/close/reopen sequences and four write
	// sequences. The last write group starts with a 66-byte message.
	for _, start := range [...]int{322, 339, 661} {
		if j := i - start; j >= 0 && j < 4 {
			return [...]guestWork{{61, 0, 21, 0}, {60, 0, 11, 0}, {62, 0, 15, 0}, {61, 0, 14, 0}}[j]
		}
	}
	for _, start := range [...]int{327, 505, 644, 667} {
		switch i - start {
		case 0:
			var size int64
			if start == 667 {
				size = 66
			}
			return guestWork{Function: 64, Bytes: size, Core: 20}
		case 1:
			return char(19)
		case 2:
			return guestWork{Function: 64, Core: 13}
		}
	}
	// Both 127-seek runs begin by reading a 128-byte header.
	for _, start := range [...]int{372, 511} {
		switch i - start {
		case 0:
			return guestWork{Function: 61, Core: 20}
		case 1:
			return guestWork{Function: 68, Core: 23}
		case 2:
			return seek(26)
		case 3:
			return seek(163)
		case 4:
			return guestWork{Function: 63, Bytes: 128, Core: 38}
		}
	}
	switch i {
	case 124, 345:
		return guestWork{Function: 25, Core: 813}
	case 125, 346:
		return guestWork{Function: 61, Core: 18}
	case 127, 129, 749, 751, 882:
		return seek(163)
	case 351, 355:
		return seek(112)
	case 353, 357, 753:
		return seek(17)
	case 332, 362, 649:
		return guestWork{Function: 26, Core: 6}
	case 335, 365, 652:
		return guestWork{Function: 65, Core: 6}
	case 665:
		return guestWork{Function: 68, Core: 23}
	}
	switch {
	case i >= 377 && i <= 503 || i >= 516 && i <= 642:
		// Two seek loops. The final exit skips the next iteration.
		if i == 503 || i == 642 {
			return seek(49)
		}
		return seek(45)
	case i >= 262 && i <= 289:
		record := (i-262)/4 + 1
		switch (i - 262) % 4 {
		case 0:
			return seek(163)
		case 1:
			if record == 1 {
				return read(512)
			}
			return read(401)
		case 2:
			return seek(17)
		case 3:
			switch record {
			case 1:
				return write(547)
			case 3, 6:
				return write(526)
			case 7:
				return write(579)
			}
			return write(525)
		}
	case i >= 755 && i <= 850:
		if i%2 != 0 {
			return seek(163)
		}
		if i == 850 {
			return read(538)
		}
		next := (i-754)/2 + 4
		if next&(next-1) == 0 || i == 848 {
			return read(424)
		}
		return read(423)
	case i >= 132 && i <= 260 || i >= 290 && i <= 318 || i >= 671 && i <= 747 || i >= 851 && i <= 880:
		tail := cursorTail(i)
		switch {
		case tail == 0:
			return char(25)
		case i == 195 || i == 225 || i == 746:
			return char(342 + tail)
		case tail == 70:
			return char(174 + tail)
		case i == 133 || i == 672:
			return char(303 + tail)
		case cursorTail(i-1) == 0:
			return char(302 + tail)
		case i == 204:
			return char(233 + tail)
		default:
			return char(128 + tail)
		}
	}
	return guestWork{}
}
