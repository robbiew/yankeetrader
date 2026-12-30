package qbmaint

import "math"

type commodityWork struct {
	cost, promotion, compare int64
}

// The observed divide-by-ten path tests the first lost bit at
// SINGLE precision. A zero remainder permits an earlier exit.
func quotaWork(stock float64) (cost int64, exact bool) {
	fraction, _ := math.Frexp(stock)
	cost = 280
	if fraction < 0.625 {
		cost += 4
	}
	// Scale to tenths of a quotient ULP. The retained stock sums have
	// at most one further bit at this scale. Check the full remainder.
	_, e := math.Frexp(stock / 10)
	scaled := math.Ldexp(stock, 24-e)
	units := int64(scaled)
	if scaled != float64(units) {
		units = int64(2 * scaled)
	}
	if units%5 != 0 {
		if units%5%2 != 0 {
			cost += 4
		}
		return cost, false
	}
	cost -= 41
	if units%10 == 0 {
		low := units / 10
		if low%256 == 0 && (fraction >= 0.625 || low%512 == 0) {
			cost -= 20
		}
	}
	return cost, true
}

func productionWork(rate, elapsed, product, initial float64) commodityWork {
	stock := initial + product
	cost := int64(563)
	wide := rate * elapsed
	cost += roundingWork(wide)
	// A zero low word in the full significand product takes a
	// shorter multiply path. Halfway results still pay the tie cost.
	if math.Float32bits(float32(rate))*math.Float32bits(float32(elapsed))&0xffff == 0 {
		cost--
	}
	_, a := math.Frexp(initial)
	_, b := math.Frexp(product)
	_, c := math.Frexp(stock)
	gap := a - b
	if initial != 0 {
		cost += 62
		if gap != 0 {
			cost += 8 + 5*int64(gap-1)
		}
		if c > a && gap != 0 {
			cost += 5
		}
	}
	division, exact := quotaWork(stock)
	out := commodityWork{cost: cost + division + 6}
	if sameStockByte(stock/10, rate) {
		out.compare = 1
		// The leading fraction byte selects the string comparison.
		// Equal SINGLE mantissas reach the next byte, then the guard byte.
		xor := math.Float64bits(stock/10) ^ math.Float64bits(rate)
		if xor>>29 == 0 {
			out.compare++
		}
		if xor>>21 == 0 {
			out.compare++
		}
	}
	if stock > 10*rate {
		out.promotion = division + 29 + roundingWork(stock/10)
		if exact {
			out.promotion--
		}
	}
	return out
}

// Charge the first successful promotion once per scan. Near the
// threshold this can occur well after the second port.
type timerScan struct {
	promoted bool
	heap     *heapScan
}

func (scan *timerScan) layout() *heapScan {
	if scan.heap != nil {
		return scan.heap
	}
	return &novemberHeap
}

func (scan *timerScan) productionPrefix(port int, clock int64, work [3]commodityWork) timerWork {
	first := clock
	for j, w := range work {
		if !scan.promoted && w.promotion != 0 {
			scan.promoted = true
			work[j].promotion += 108
		}
		first += w.cost + work[j].promotion + w.compare
	}
	tail := int64(115)
	early := clock + work[0].cost - 238
	switch port {
	case 1:
		first += 873
		tail += 57
		early += 789
	}
	extra := scan.layout()[port-1].extra[6]
	first += extra
	tail += extra
	last := first - tail - work[2].cost - work[2].promotion - work[2].compare
	out := timerWork{cost: first, refunds: []int64{first}}
	out.copySite(early, work[0].compare)
	out.copySite(last-125-work[1].promotion-work[1].compare, work[1].compare)
	out.copySite(last, 1)
	out.copySite(first-tail-121-work[2].promotion-work[2].compare, work[2].compare)
	return out
}
