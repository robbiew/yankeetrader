package qbmaint

import (
	"fmt"
	"math"
	"math/bits"

	"github.com/robbiew/yankeetrader/internal/qbmbf"
)

func roundingWork(wide float64) int64 {
	rounded := float64(float32(wide))
	_, exponent := math.Frexp(rounded)
	half := math.Ldexp(1, exponent-25)
	switch {
	case rounded-wide == half:
		return 5
	case rounded > wide || wide-rounded == half:
		return 2
	default:
		return 0
	}
}

// Relative to an equal-exponent positive SINGLE addition. The smaller
// operand's bits below the two rounding bits contribute one sticky-bit
// charge. The six-bit shift uses a shorter path in these controls.
func rateAddWork(x, y float64) (float64, int64) {
	sum := x + y
	rounded := float64(float32(sum))
	cost := roundingWork(sum)
	_, a := math.Frexp(x)
	_, b := math.Frexp(y)
	if a == b {
		return rounded, cost
	}
	if a < b {
		cost += 3
		a, b = b, a
	}
	gap := a - b
	cost += int64(2 + 3*gap)
	if gap >= 6 {
		cost -= 2
	}
	if gap > 2 && math.Float32bits(float32(min(x, y)))&((1<<(gap-2))-1) != 0 {
		cost++
	}
	if _, out := math.Frexp(rounded); out > a {
		cost += 4
	}
	return rounded, cost
}

func sameStockByte(x, y float64) bool {
	// Compare the exponent and leading seven fraction bits before the
	// lower bytes. Keep the candidate in the wide accumulator.
	return math.Float64bits(x)>>45 == math.Float64bits(y)>>45
}

func timerArithmetic(record []byte, day int, minute [4]byte, work *[3]commodityWork) ([3]float64, int64, error) {
	var stock, rate [3]float64
	fail := func() ([3]float64, int64, error) {
		return [3]float64{}, 0, fmt.Errorf("unqualified November arithmetic")
	}
	get := func(i int) [4]byte { return [4]byte(record[i:]) }
	if len(record) != RecordSize || portSingleValue(get(45)) != 309 {
		return fail()
	}
	delta, ok := qbmbf.SubtractSingle(minute, get(101))
	if !ok {
		return fail()
	}
	fraction, err := qbmbf.DivideSingle(delta, encode(1440))
	if err != nil {
		return fail()
	}
	elapsed, ok := qbmbf.AddSingle(encode(day-309), fraction)
	if !ok {
		return fail()
	}
	for j := range stock {
		raw := get(61 + 4*j)
		product, ok := qbmbf.MultiplySingle(raw, elapsed)
		if !ok {
			return fail()
		}
		stock[j] = portSingleValue(get(49+4*j)) + portSingleValue(product)
		rate[j] = portSingleValue(raw)
		if stock[j] <= 0 || rate[j] <= 0 {
			return fail()
		}
		work[j] = productionWork(rate[j], portSingleValue(elapsed), portSingleValue(product), portSingleValue(get(49+4*j)))
		if stock[j] > 10*rate[j] {
			rate[j] = float64(float32(stock[j] / 10))
		}
	}
	sum, first := rateAddWork(rate[0], rate[1])
	_, second := rateAddWork(sum, rate[2])
	return stock, first + second, nil
}

// One-based port. These path changes are observed scan ordinals, not
// general allocator rules. Index zero ends at the second refund.
func timerSteps(port int) [12]int64 {
	tail := [...]int64{456, 372, 369, 365, 370, 374, 373, 370, 367, 364}
	s := [12]int64{197, 195, 195, 165, 164, 164, 143, 0, 246, 164, 164, tail[bits.Len(uint(port))-1]}
	switch port {
	case 1:
		s = [12]int64{308, 306, 306, 249, 248, 248, 200, 0, 438, 248, 248, 456}
	case 227:
		s[2] += 229
	case 232:
		s[6] += 110
	case 469:
		s[0] += 34517
	case 701:
		s[3] += 365
	case 703:
		s[4] += 34517
	case 935:
		s[0] -= 4
		s[1] += 101
		s[8] += 348
	case 937:
		s[9] += 34509
	}
	return s
}

// Rebuild the comparison copies, eleven later refunds and write-seek
// entry from pre-maintenance inventory and the two separate clock reads.
func (scan *timerScan) novemberTimer(port int, record []byte, n, date, at int64) (timerWork, error) {
	if port < 1 || port >= PortCount || n < 8000 || n > 15000 || date <= 0 || at <= date || at >= novemberPositionLimit(n) {
		return timerWork{}, fmt.Errorf("invalid November TIMER input")
	}
	offset := at * 1193182 / (65536000 * n)
	if offset > 37 || (n >= 10000 && offset > 30) {
		return timerWork{}, fmt.Errorf("unmeasured November tick %d", offset)
	}
	var work [3]commodityWork
	tick := func(pos int64) int64 { return setTicks(86399) + pos*1193182/(65536000*n) }
	minute := productionMinute(tickSeconds(tick(at)%biosDayTicks), true)
	stock, add, err := timerArithmetic(record, 310+int(tick(date)/biosDayTicks), minute, &work)
	if err != nil {
		return timerWork{}, err
	}
	steps := timerSteps(port)
	for j, v := range stock {
		steps[j] += roundingWork(v)
	}
	crossed := tick(date) < biosDayTicks && tick(at) >= biosDayTicks
	clock := clockCost(tick(at)%biosDayTicks, portSingleValue([4]byte(record[101:])), crossed)
	out := scan.productionPrefix(port, clock, work)
	for _, step := range steps[:7] {
		out.cost += step
		out.refunds = append(out.refunds, out.cost)
	}
	out.cost += 1246 + add + roundingWork(stock[0])
	if port == 1 {
		out.cost += 678
	}
	maximum := float64(float32(stock[0]))
	tail := int64(531)
	if sameStockByte(maximum, stock[1]) {
		out.cost -= 125
		out.copySite(out.cost, 1)
		out.cost += 126
	}
	if stock[1] > maximum {
		maximum = float64(float32(stock[1]))
		out.cost += 65 + roundingWork(stock[1])
		tail = 528
	}
	out.copySite(out.cost, 1)
	if stock[2] > maximum {
		tail = 598 + roundingWork(stock[2])
	}
	if sameStockByte(maximum, stock[2]) {
		out.cost += 202
		out.copySite(out.cost, 1)
		tail -= 201
	}
	switch port {
	case 1:
		tail += 84
	case 461:
		tail += 845
	case 935:
		tail -= 4
	}
	out.cost += tail
	out.refunds = append(out.refunds, out.cost)
	for _, step := range steps[8:11] {
		out.cost += step
		out.refunds = append(out.refunds, out.cost)
	}
	out.cost += steps[11]
	return out, nil
}
