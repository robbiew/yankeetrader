package qbmaint

import "fmt"

// First-minute model for the pinned DOSBox launch. Truncate once when
// setting the BIOS tick count and again when reading DOS hundredths.
// Integer arithmetic keeps both boundaries independent of host floats.
func launchTicks(second int) (float32, float32) {
	const pitHz int64 = 1193182
	const divisor int64 = 65536
	ticks := int64(second) * pitHz / divisor
	seconds := func(t int64) float32 { return float32(t*divisor*100/pitHz) / 100 }
	return seconds(ticks), seconds(ticks + 1)
}

// PredictStartupTimer returns the raw negated SINGLE supplied to RANDOMIZE
// for a 00:00:ss launch at 2,000,000 cycles in the civil Base control.
// It makes no assumption about subsequent calls or a zero-second residue.
func PredictStartupTimer(second int) ([4]byte, error) {
	if second < 1 || second > 59 {
		return [4]byte{}, fmt.Errorf("startup prediction requires second 1..59")
	}
	early, _ := launchTicks(second)
	return portSingleBytes(-early), nil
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
