package qbmaint

import "fmt"

// NovemberScan is a reconstruction from measured host positions. Costs are
// DOSBox budget units. Advance[0] spans startup TIMER to the first port TIMER,
// and subsequent entries span successive port TIMER calls.
type NovemberScan struct {
	Startup           [4]byte
	Ports             EvolvedPortSchedule
	Advance, DateLead [PortCount]int64
}

// ReconstructNovemberScan takes the November 6 23:59:59 Base launch's four
// opening clock positions (TIMER, DATE, TIMER, DATE) then 1,000 DATE/TIMER
// pairs. Positions are absolute from PIC origin, not relative to TIME.
// The caller authenticates the observation. Neither BIOS ticks nor stored
// clock values are inputs. This does not select an active replay profile.
func ReconstructNovemberScan(rate int, positions []int64) (NovemberScan, error) {
	if rate < 10000 || rate > 15000 || len(positions) != 4+2*PortCount {
		return NovemberScan{}, fmt.Errorf("expected a complete November scan at 10000..15000 cycles")
	}
	return reconstructNovemberClocks(rate, positions)
}

// The private slow controls can run past two seconds. Keep the public
// rate and position limits unchanged.
func reconstructNovemberClocks(rate int, positions []int64) (NovemberScan, error) {
	if rate < 6000 || rate > 15000 || len(positions) != 4+2*PortCount {
		return NovemberScan{}, fmt.Errorf("invalid November clocks")
	}
	var out NovemberScan
	start := setTicks(86399)
	var previous, priorTimer int64
	for i, pos := range positions {
		// Bound the input before converting to the PIT domain.
		if pos <= previous || pos >= novemberPositionLimit(int64(rate)) {
			return NovemberScan{}, fmt.Errorf("invalid cycle position at read %d", i)
		}
		previous = pos
		tick := start + pos*1193182/(65536*1000*int64(rate))
		if i < 4 {
			if tick != start {
				return NovemberScan{}, fmt.Errorf("unexpected startup tick")
			}
			if i == 0 {
				out.Startup = portSingleBytes(-tickSeconds(tick))
				priorTimer = pos
			}
			continue
		}
		if i%2 == 0 {
			out.Ports.Days = append(out.Ports.Days, 310+int(tick/biosDayTicks))
			continue
		}
		port := (i - 4) / 2
		out.Advance[port] = pos - priorTimer
		out.DateLead[port] = pos - positions[i-1]
		priorTimer = pos
		out.Ports.TimerMinutes = append(out.Ports.TimerMinutes, productionMinute(tickSeconds(tick%biosDayTicks), true))
	}
	return out, nil
}
