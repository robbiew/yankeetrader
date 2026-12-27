package qbmaint

import "fmt"

const biosDayTicks = 1573040

// The pinned DOSBox clock sets ticks using a nominal day and reads
// hundredths using PIT frequency. The truncations differ later in the day.
func setTicks(second int) int64   { return int64(second) * biosDayTicks / 86400 }
func tickSeconds(t int64) float32 { return float32(t*65536*100/1193182) / 100 }

func launchTicks(second int) (float32, float32) {
	ticks := setTicks(second)
	return tickSeconds(ticks), tickSeconds((ticks + 1) % biosDayTicks)
}

// LaunchClock holds the negated RANDOMIZE argument and the production
// TIMER/60 value as raw QuickBASIC SINGLEs.
type LaunchClock struct{ Startup, TimerMinutes [4]byte }

// PredictLaunchClock estimates a November 6 Base launch at 2,000,000
// cycles with no tick advance during production. Excludes midnight.
func PredictLaunchClock(secondsSinceMidnight int) (LaunchClock, error) {
	if secondsSinceMidnight < 1 || secondsSinceMidnight >= 86400 {
		return LaunchClock{}, fmt.Errorf("launch requires second 1..86399")
	}
	early, _ := launchTicks(secondsSinceMidnight)
	return LaunchClock{portSingleBytes(-early), portSingleBytes(early / 60)}, nil
}

// PortTransition estimates the first one-based port storing a timer value.
type PortTransition struct {
	First   int
	Minutes [4]byte
}

// EstimatePortTransitions models the November 6 23:59:59 5M Base scan.
// A date read can precede a timer transition. Never infer dates from this
// estimate or feed it into exact replay.
func EstimatePortTransitions(cycles int) ([]PortTransition, error) {
	if cycles < 10000 || cycles > 15000 {
		return nil, fmt.Errorf("scan requires 10000..15000 cycles")
	}
	ticks := setTicks(86399)
	out := []PortTransition{{1, portSingleBytes(tickSeconds(ticks) / 60)}}
	for k := 1; ; k++ {
		// First transition at ports 13 and 26. Mean spacing over the next
		// 18 ticks at both endpoints is 3346 millionths of a port per cycle.
		first := 13 + ((cycles-10000)*2600+(k-1)*cycles*3346+500000)/1000000
		if first > PortCount {
			return out, nil
		}
		tick := (ticks + int64(k)) % biosDayTicks
		m := productionMinute(tickSeconds(tick), true)
		out = append(out, PortTransition{first, m})
	}
}

// PredictStartupTimer returns the raw negated SINGLE supplied to RANDOMIZE
// for a 00:00:ss launch at 2,000,000 cycles in the civil Base control.
// It makes no assumption about subsequent calls or a zero-second residue.
func PredictStartupTimer(second int) ([4]byte, error) {
	if second < 1 || second > 59 {
		return [4]byte{}, fmt.Errorf("startup prediction requires second 1..59")
	}
	clock, err := PredictLaunchClock(second)
	return clock.Startup, err
}

// PredictCivilMaintenance interpolates day 310 at 00:00:03 only inside
// intervals where both measured endpoints share a complete timing profile.
// It is an estimate. ReplayCivilMaintenance retains exact admission.
func PredictCivilMaintenance(before map[string][]byte, cycles int) (ActiveDay, error) {
	for _, span := range []struct {
		lo, hi  int
		profile activeProfile
	}{
		{370000, 370200, activeScan370},
		{374500, 375000, activeScan375},
		{379800, 380000, activeScan380},
	} {
		if cycles > span.lo && cycles < span.hi {
			if err := checkCivilWorld(before); err != nil {
				return ActiveDay{}, err
			}
			return activeDay(before, 310, span.profile)
		}
	}
	return ActiveDay{}, fmt.Errorf("no matching clock bracket")
}
