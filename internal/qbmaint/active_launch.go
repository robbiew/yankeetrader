package qbmaint

import "fmt"

// EstimateNovemberStartup predicts the first application TIMER position
// for the 14,750-cycle November 6 recipe. The length counts the ASCII
// mount directory only, using the pinned DOSBox launch script.
func EstimateNovemberStartup(mountBytes int) (int64, error) {
	if mountBytes < 36 || mountBytes > 60 {
		return 0, fmt.Errorf("November launch requires 36..60 mount path bytes")
	}
	// The two shell intervals together add about 184 cycles per byte.
	// Small variations before the first read leave the same slice boundary.
	read := int64(116552 + 184*(mountBytes-36))
	return loaderStartup(read, 14750, 53660), nil
}

// The two runtime reads consume the remaining slice, then one more
// slice. The seek following the second read is 23 cycles into the next.
func loaderStartup(firstRead, rate, seekToTimer int64) int64 {
	return (firstRead/rate+2)*rate + 23 + seekToTimer
}

type heapStep struct {
	date, timer, seek int
	// Extra work in six DATE allocations, twelve TIMER allocations
	// (one at each refund), then the next DATE buffer after the read.
	extra [19]int64
	joins [3]int64 // Loop iterations in DATE, TIMER and read intervals.
	// Number of adjacent free blocks coalesced in the final span,
	// before TIMER or between TIMER and the write seek, respectively.
	beforeTimer, beforeSeek, beforeDate int
}

var novemberSpans = [...][2]int{{0x9360, 0x95b6}, {0x95f6, 0x9620}, {0x9636, 0x9724}, {0x9766, 0x976a}, {0x976e, 0xfc56}}
var novemberBlocks = [5]int{23, 7, 26, 1, 3}

type heapScan [PortCount]heapStep

var novemberHeap = modelNovemberHeap(0)

// The persistent strings in the Base control leave five usable spans.
// Temporary strings have been released when the cursor revisits them.
// Only the last span has a multi-thousand-block free run.
func modelNovemberHeap(extraMessages int) heapScan {
	spans := novemberSpans
	// Each additional message leaves three six-byte temporaries
	// before the two final persistent strings. The arena end stays fixed.
	shift := 18 * extraMessages
	spans[2][1] += shift
	spans[3][0] += shift
	spans[3][1] += shift
	spans[4][0] += shift
	var scan heapScan
	const last = len(spans) - 1
	region, cursor := last, 0x9780+shift
	// Counts from launch_io headers at the first TIMER, treating
	// temporary strings as released. Only the initial three blocks in
	// the last span precede this port's six DATE allocations.
	blocks := novemberBlocks
	blocks[2] += 3 * extraMessages
	allocate := func(size int, cost, joins *int64) int {
		walked := 0
		if cursor+size > spans[region][1] {
			// Relative to a 27-dispatch split. The slow path with
			// one live descriptor takes 63 dispatches. A short free
			// tail adds 17, and each further descriptor adds nine.
			*cost += 63 - 27
			short := cursor < spans[region][1]
			if short {
				*cost += 17
			}
			switch region {
			case 0:
				*cost += 9 // two adjacent live descriptors
			case 2:
				if size > spans[3][1]-spans[3][0] {
					// A second live descriptor and another failed probe
					// precede the last span (9f74 exit).
					*cost += 9 + 13 + 2
				}
			case 3:
				*cost += 2 // enter last span after using all four bytes
			case last:
				// Wrap without a free tail at 9f70.
				if !short {
					*cost += 5
				}
			}
		}
		for cursor+size > spans[region][1] {
			region = (region + 1) % len(spans)
			cursor = spans[region][0]
			additional := int64(blocks[region] - 1)
			*joins += additional
			*cost += 8 * additional
			if region == last {
				walked = blocks[region]
			}
			blocks[region] = 1
		}
		cursor += size
		if cursor < spans[region][1] {
			blocks[region]++
		} else {
			*cost -= 4
		}
		return walked
	}
	for i := range scan {
		s := &scan[i]
		s.date = cursor
		for j := 0; j < 3; j++ {
			s.beforeTimer += allocate(4, &s.extra[2*j], &s.joins[0])
			s.beforeTimer += allocate(6, &s.extra[2*j+1], &s.joins[0])
		}
		s.timer = cursor
		for j := 0; j < 12; j++ {
			s.beforeSeek += allocate(6, &s.extra[6+j], &s.joins[1])
		}
		s.seek = cursor
		// The next DATE buffer occupies twelve bytes before the next call.
		if i+1 < len(scan) {
			s.beforeDate = allocate(12, &s.extra[18], &s.joins[2])
		}
	}
	return scan
}
