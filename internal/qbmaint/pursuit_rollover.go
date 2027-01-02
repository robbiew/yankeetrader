package qbmaint

import "math"

// awardReportStart estimates entry into the last combat report on the
// day-309 award route. The old linear route budget includes the entire
// report. Calibrate it against the first DOS character write, before the
// pursuit retries. The plateaus reflect clipped work earlier in combat.
// No TIMER readings or candidate ordinals participate in this fit.
func awardReportStart(linear int64) int64 {
	const base = 102_335_072 // unextended route, through the fatal encounter
	delay := linear - base
	if delay < 0 {
		return 0
	}
	// Extra guest work (cycles) and observed entry into the write burst.
	// Interpolate only inside the measured input range.
	points := [...]struct{ extra, entry int64 }{
		{0, 102_069_683},
		{7_105, 102_082_086},
		{14_210, 102_082_086},
		{21_315, 102_106_886},
		{42_630, 102_106_886},
		{56_840, 102_133_302},
		{78_155, 102_145_706},
		{85_260, 102_170_514},
		{99_470, 102_170_514},
		{120_785, 102_209_260},
		{142_100, 102_212_361},
		{149_205, 102_234_068},
		{163_415, 102_234_068},
		{177_625, 102_269_714},
		{220_255, 102_272_815},
		{227_360, 102_297_623},
		{241_570, 102_297_623},
		{255_780, 102_330_168},
		{277_095, 102_336_370},
		{284_200, 102_354_977},
		{298_410, 102_354_977},
		{305_515, 102_387_521},
		{312_620, 102_399_925},
		{333_935, 102_403_026},
		{341_040, 102_424_733},
		{355_250, 102_424_733},
	}
	for i, b := range points[1:] {
		if delay <= b.extra {
			a := points[i]
			return a.entry + (delay-a.extra)*(b.entry-a.entry)/(b.extra-a.extra)
		}
	}
	return 0
}

// Each ordinary character uses up to 5,991 cycles of the current slice
// plus a 63-cycle return path. The last transfer and message append have
// different tails. The interval is the existing text-mode scanline clock.
func awardReportWrites(start int64) [43]int64 {
	const phase = 102_281_644.0 // measured draw deadline in the pinned launch
	line := math.Float64frombits(0x3fa0452179570b9e) * 2_000_000
	deadline := phase + (math.Floor((float64(start)-phase)/line)+1)*line
	var writes [43]int64
	writes[0] = start
	for i, at := range writes[:42] {
		end := int64(math.Round(deadline))
		if i == 41 {
			// Final character before the line terminator.
			writes[i+1] = min(at+6_169, end+71)
		} else {
			writes[i+1] = min(at+5_991, end) + 63
		}
		if writes[i+1] >= end {
			deadline += line
		}
	}
	return writes
}

func awardReportEnd(start int64) int64 {
	writes := awardReportWrites(start)
	// Terminator to the 86-byte message write, then close and dispatch.
	return writes[42] + 7_664 + 27_879
}
