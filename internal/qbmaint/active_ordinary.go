package qbmaint

import (
	"crypto/sha256"
	"fmt"
)

// NovemberEstimate contains estimated absolute DOSBox budget positions for
// the fixed Base command with a 60-byte mount. It cannot authorize replay.
type NovemberEstimate struct {
	Startup     int64
	Date, Timer [PortCount]int64
}

// Interpolate the work before the first large read, after the loader seek
// and before the first port separately. Only the loader rounds to slices.
// These knots are the 250-cycle calibration runs, never the midpoint tests.
func novemberGrid(rate int64) (seek, startup, firstDate int64) {
	grid := [...]struct{ read, tail, setup int64 }{
		{89112, 53077, 206002},  // 10000
		{89518, 53151, 204996},  // 10250
		{89796, 53151, 206080},  // 10500
		{88982, 53151, 206319},  // 10750
		{99068, 53222, 205656},  // 11000
		{99292, 53222, 206600},  // 11250
		{99727, 53296, 207036},  // 11500
		{99878, 53296, 206915},  // 11750
		{100282, 53296, 207042}, // 12000
		{100439, 53296, 206293}, // 12250
		{109654, 53441, 207807}, // 12500
		{109884, 53441, 208828}, // 12750
		{110127, 53441, 207887}, // 13000
		{110363, 53397, 206730}, // 13250
		{110735, 53515, 207394}, // 13500
		{119783, 53586, 207292}, // 13750
		{119981, 53586, 207763}, // 14000
		{120364, 53586, 208745}, // 14250
		{120593, 53660, 208833}, // 14500
		{120966, 53660, 208528}, // 14750
		{121104, 53660, 209969}, // 15000
	}
	i := min((rate-10000)/250, int64(len(grid)-2))
	fraction := rate - 10000 - 250*i
	lerp := func(a, b int64) int64 { return (a*(250-fraction) + b*fraction + 125) / 250 }
	a, b := grid[i], grid[i+1]
	seek = loaderStartup(lerp(a.read, b.read), rate, 0)
	startup = seek + lerp(a.tail, b.tail)
	return seek, startup, startup + lerp(a.setup, b.setup)
}

// The small read at call 18 clips at the ninth slice. Its return
// overhead is eight cycles, then another 60 to the large loader read.
// Use the observed plateau and the two downward steps around the edge.
// Beyond the second step this is an upper bound for choosing the slice,
// not a prediction of the exact instruction position within it.
func novemberRate(rate int64) (seek, startup, firstDate int64) {
	seek, startup, firstDate = novemberGrid(rate)
	if rate < 10990 || rate > 11025 {
		return
	}
	offset := int64(10907)
	if rate == 11013 {
		offset = 10867
	} else if rate >= 11014 {
		offset = 10831
	}
	smallRead := 8*rate + offset
	largeRead := min(smallRead+114, 9*rate+8) + 60
	setup := firstDate - startup
	seek = loaderStartup(largeRead, rate, 0)
	startup = seek + 53222
	return seek, startup, startup + setup
}

// Fitted TIMER to write-seek cost on the 309 Base stocks. The first
// record and the zero TIMER tick each have a distinct processing cost.
func stockCost(record []byte, i int, tick, rate int64) int64 {
	x := portSingleValue([4]byte(record[49:]))
	y := portSingleValue([4]byte(record[53:]))
	z := portSingleValue([4]byte(record[57:]))
	cost := int64(9606) + (176000+rate/2)/rate
	if i == 0 {
		cost += 2781
	}
	if y > x {
		cost += 71
	}
	if z > max(x, y) {
		cost += 62
	}
	if i >= 512 {
		cost -= 17
	}
	switch {
	case tick == 19:
		cost -= 376
	case tick > 19:
		cost -= 176
	}
	return cost
}

// At a late write/read the transfer consumes only the rest of its slice.
// The following seek/date processing still runs in the new slice.
func novemberIO(seek, rate int64) int64 {
	write := seek + 17
	nextSeek := write + min(2443, 1894+rate-write%rate)
	readAt := nextSeek + 163
	return readAt + min(667, 106+rate-readAt%rate)
}

// EstimateNovemberBase predicts the November 6 23:59:59 scan without
// observed call positions. Accept the original Base block or one of
// the two full-stock commodity permutations checked against DOS.
// No record is modified. See ACTIVE_CHAIN.md for held-out errors.
func EstimateNovemberBase(rate int, ports []byte) (NovemberEstimate, error) {
	if rate < 10000 || rate > 15000 || len(ports) != RecordSize*PortCount {
		return NovemberEstimate{}, fmt.Errorf("expected November Base ports and 10000..15000 cycles")
	}
	if !fullNovemberLayout(ports) {
		return NovemberEstimate{}, fmt.Errorf("unknown November port layout")
	}
	_, startup, date := novemberRate(int64(rate))
	return estimatePortPositions(int64(rate), startup, date, ports), nil
}

func estimatePortPositions(n, startup, date int64, ports []byte) NovemberEstimate {
	var out NovemberEstimate
	out.Startup = startup
	walk := func(blocks int) int64 {
		if blocks > 0 {
			return 34550
		}
		return 0
	}
	for i, step := range novemberHeap {
		out.Date[i] = date
		timer := date + 3349 + (99000+n/2)/n + walk(step.beforeTimer)
		out.Timer[i] = timer
		if i+1 == PortCount {
			break
		}
		tick := timer * 1193182 / (65536000 * n)
		seek := timer + stockCost(ports[i*RecordSize:], i, tick, n) + walk(step.beforeSeek)
		date = novemberIO(seek, n) + walk(step.beforeDate)
	}
	return out
}

func fullNovemberLayout(ports []byte) bool {
	switch fmt.Sprintf("%x", sha256.Sum256(ports)) {
	case "3cf6e02342b1ac58786581fbcd3cdc4a9d37484b0cf83cae72c8762264b2fbbe", // original
		"368d3c58944a9fbab5a5789fefd534d47bcace28a781e90e699f300a62e7e3ca", // rotate
		"25fdef901d444e4d15003cf676449bc0a0f1e314d356468f2c3a5cf20829274a": // reverse
		return true
	}
	return false
}
