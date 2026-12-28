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
	// Number of adjacent free blocks coalesced in the final span,
	// before TIMER or between TIMER and the write seek, respectively.
	beforeTimer, beforeSeek, beforeDate int
}

var novemberHeap = modelNovemberHeap()

// The persistent strings in the Base control leave five usable spans.
// Temporary strings have been released when the cursor revisits them.
// Only the last span has a multi-thousand-block free run.
func modelNovemberHeap() [PortCount]heapStep {
	spans := [...][2]int{{0x9360, 0x95b6}, {0x95f6, 0x9620}, {0x9636, 0x9724}, {0x9766, 0x976a}, {0x976e, 0xfc56}}
	var scan [PortCount]heapStep
	const last = len(spans) - 1
	region, cursor := last, 0x9780
	blocks := 3 // six-byte gap, date string and unused tail
	allocate := func(size int) int {
		walked := 0
		for cursor+size > spans[region][1] {
			region = (region + 1) % len(spans)
			cursor = spans[region][0]
			if region == last {
				walked = blocks
				blocks = 1
			}
		}
		cursor += size
		if region == last && cursor < spans[last][1] {
			blocks++
		}
		return walked
	}
	for i := range scan {
		s := &scan[i]
		s.date = cursor
		for j := 0; j < 3; j++ {
			s.beforeTimer += allocate(4)
			s.beforeTimer += allocate(6)
		}
		s.timer = cursor
		for j := 0; j < 12; j++ {
			s.beforeSeek += allocate(6)
		}
		s.seek = cursor
		// The next DATE buffer occupies twelve bytes before the next call.
		if i+1 < len(scan) {
			s.beforeDate = allocate(12)
		}
	}
	return scan
}
