package qbmaint

import (
	"math"
	"math/bits"
)

// Foreground cycle offsets at the first four op-13 and first op-25
// sites. Only the November rollover through tick 50 is qualified.
func clockSites(tick int64, prior float64, crossed bool) [5]int64 {
	hundredths := tick * 6553600 / 1193182
	fraction := uint(hundredths % 100)
	seconds := float64(tickSeconds(tick))
	minute := float64(float32(seconds / 60))
	delta := minute - prior
	days := float64(float32(delta)) / 1440
	value := float64(float32(days))
	conversion := roundingWork(float64(hundredths)/100) + roundingWork(seconds/60)
	division := roundingWork(math.Abs(days))
	if hundredths >= 8639800 {
		// Align hundredths with whole seconds scaled by 100. Exact division
		// by 60 ends one cycle sooner.
		shift := 7 - bits.Len(fraction)
		third := int64(773+612+8*shift) + conversion
		if shift >= 5 {
			third -= 2
		}
		if minute*60 == seconds {
			third--
		}
		fourth := third + 239 + division
		return [5]int64{466, 773, third, fourth, fourth + 126 + roundingWork(1+value)}
	}
	// After the wrap, zero skips normalization. On a split read DATE
	// still supplies one day instead of two. The first difference is
	// already visible at the third site, before the final addition.
	if hundredths == 0 {
		third := int64(615 + 418)
		add, whole := int64(148), 2.0
		if crossed {
			third -= 28
			add, whole = 140, 1
		}
		fourth := third + 194 + division
		return [5]int64{434, 615, third, fourth, fourth + add + roundingWork(whole+value)}
	}
	// Normalize the centiseconds and align the resulting minute with
	// the saved production minute. Test the sticky bits below the two
	// rounding bits and whether subtraction changed the exponent.
	_, me := math.Frexp(minute)
	_, pe := math.Frexp(prior)
	_, de := math.Frexp(delta)
	second := int64(615)
	third := second + int64(554+4*(6-bits.Len(fraction))-6-me) + conversion
	gap := pe - me
	if hundredths >= 100 {
		// One whole second adds the integer component. Adding the
		// hundredths can grow the accumulator from seven bits to eight.
		second += 54
		third = second + 630 + int64(8*(7-bits.Len(fraction))) + conversion
		if hundredths >= 128 {
			third += 5
		}
		// Equal-width operands bypass the alignment path at 9b590
		// (three tests and six setup instructions beyond the shifts).
		if bits.Len(fraction) == 7 {
			third -= 9
		}
		// Exact quotient skips the final 9b764 dispatch.
		if minute*60 == seconds {
			third--
		}
	}
	fourth := third + int64(243+3*(gap-2)) + roundingWork(-delta) + division
	if gap > 2 && math.Float32bits(float32(minute))&((1<<(gap-2))-1) != 0 {
		fourth++
	}
	// Each additional normalization step at 9b651 costs four
	// dispatches net, including the exit branch.
	fourth += 4 * int64(max(0, pe-1-de))
	if de == pe {
		fourth -= 6
	}
	// A smaller day fraction adds one normalization cycle at division
	// and three alignment cycles per exponent step at addition.
	_, dayExp := math.Frexp(days)
	shift := int64(-15 - dayExp)
	fourth += shift
	return [5]int64{434, second, third, fourth, fourth + 148 + 3*shift + roundingWork(2+value)}
}

// Fixed work between the first comparison and the commodity model.
func clockCost(tick int64, prior float64, crossed bool) int64 {
	return clockSites(tick, prior, crossed)[4] + 187
}
