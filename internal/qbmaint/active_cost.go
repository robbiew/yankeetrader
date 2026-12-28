package qbmaint

import "fmt"

// PortClockEstimate keeps the calendar boundary independent of TIMER.
// FirstNextDay is the first one-based port expected to read November 7.
type PortClockEstimate struct {
	FirstNextDay int
	Timers       []PortTransition
}

// EstimatePortClocks models the November 6 23:59:59 five-million Base
// scan. This empirical predictor cannot qualify a maintenance replay.
// See scripts/recover_port_costs.py for calibration and held-out rates.
func EstimatePortClocks(cycles int) (PortClockEstimate, error) {
	if cycles < 10000 || cycles > 15000 {
		return PortClockEstimate{}, fmt.Errorf("scan requires 10000..15000 cycles")
	}
	start := setTicks(86399)
	out := PortClockEstimate{Timers: []PortTransition{{1, productionMinute(tickSeconds(start), true)}}}
	// Work in ten-thousandths of a cycle to preserve the fitted fractions.
	const unit int64 = 10000
	const walkPenalty = 34550 * unit // calibrated total overhead per long free run
	// Median 3,361 in the source traces, rounded to tens.
	const dateLead = 3360 * unit
	period := 549254*int64(cycles) - 1100*unit
	elapsed := 256686*unit + 109120*int64(cycles)
	wrapped := false
	for i := 1; i <= PortCount; i++ {
		if i > 1 {
			elapsed += 16272 * unit
			// A fitted change of slope after 512 advances.
			if i > 513 {
				elapsed -= 32 * unit
			}
			if wrapped {
				elapsed -= 190 * unit
			}
		}
		// Charge walks in call order. A DATE-to-TIMER walk cannot
		// advance that port's earlier calendar read.
		step := novemberHeap[i-1]
		if elapsed-dateLead >= (biosDayTicks-start)*period && out.FirstNextDay == 0 {
			out.FirstNextDay = i
		}
		if step.beforeTimer > 0 {
			elapsed += walkPenalty
		}
		k := int64(len(out.Timers))
		if elapsed >= k*period {
			tick := (start + k) % biosDayTicks
			if tick == 0 {
				wrapped = true
			}
			out.Timers = append(out.Timers, PortTransition{i, productionMinute(tickSeconds(tick), true)})
		}
		if step.beforeSeek > 0 || step.beforeDate > 0 {
			elapsed += walkPenalty
		}
	}
	return out, nil
}
