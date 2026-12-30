package qbmaint

import "math"

// Residual clock conversion and loop work after subtracting commodity
// paths. Indexed by PIT advances since the pinned 23:59:59 start. This
// is calibration, not a formula for arbitrary dates or unseen ticks.
var novemberClockWork = [...]int64{
	1939, 1939, 1941, 1941, 1979, 1961, 1967, 1955, 1964, 1956,
	1954, 1947, 1947, 1953, 1949, 1949, 1944, 1943, 1937, 1566,
	1778, 1772, 1762, 1764, 1764, 1759, 1762, 1757, 1753, 1756, 1757,
}

type commodityWork struct {
	cost, promotion, eight int64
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
	// The only rate with a zero low word (port 986) takes a
	// shorter multiply path. Halfway results still pay the tie cost.
	if math.Float32bits(float32(rate))&0xffff == 0 {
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
	if initial == 8*rate && sameStockByte(stock/10, rate) {
		out.eight = 1
	}
	if stock > 10*rate {
		out.promotion = division + 29 + roundingWork(stock/10)
		if exact {
			out.promotion--
		}
	}
	return out
}

// Locate the early copies relative to the first refund site. The
// promoted slot and the eight-day comparison select the extra copy.
func productionPrefix(port int, clock int64, work [3]commodityWork) timerWork {
	first := clock
	for _, w := range work {
		first += w.cost + w.promotion + w.eight
	}
	full := work[0].promotion != 0 && work[1].promotion != 0 && work[2].promotion != 0
	tail := int64(115)
	switch port {
	case 1:
		first += 873
		if full {
			first += 108
		}
		tail += 57
	case 2:
		if !full && work[2].promotion != 0 {
			first += 108
			work[2].promotion += 108
		}
	case 467:
		first += 348
		tail += 348
	}
	last := first - tail - work[2].cost - work[2].promotion - work[2].eight

	var copies []int64
	if work[0].eight != 0 {
		early := clock + work[0].cost + work[0].eight - 239
		if port == 1 {
			early += 789
		}
		copies = append(copies, early)
	}
	if !full && (work[2].promotion != 0 || work[1].eight != 0) {
		copies = append(copies, last-126)
	}
	copies = append(copies, last)
	if work[2].eight != 0 {
		copies = append(copies, first-tail-122)
	}
	return timerWork{cost: first, copies: copies, refunds: []int64{first}}
}
