package qbmaint

import "fmt"

// The maintenance watermark, news and scoreboard are sampled separately.
// In particular, a printed 24:00:00 does not imply a calendar carry.
type midnightTiming struct {
	marker  int
	reports AuxInputs
}

func validEconomyMinute(v float64, late bool) bool {
	if late {
		return v >= 1439 && v < 1440
	}
	return v >= 0 && v < 1
}

// ReplayMidnightMaintenance starts the original 5M Mercenary Base control
// at 23:59:59 on November 6. Day is the production day, even if DOS writes
// the following day's watermark. This is a one-shot research replay.
func ReplayMidnightMaintenance(before map[string][]byte, cycles int) (ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return ActiveDay{}, err
	}
	if digest != "628fb367e80d952c187419658c46ac62b3ef6cc61e0ed1d7d0ee10078e19a712" {
		return ActiveDay{}, fmt.Errorf("unqualified midnight input")
	}
	profile, ok := map[int]activeProfile{100000: activeMid100, 80000: activeMid80, 50000: activeMid50}[cycles]
	if !ok {
		return ActiveDay{}, fmt.Errorf("unqualified midnight clock")
	}
	return activeDay(before, 310, profile)
}

func midnightReports(marker int, date, clock string) *midnightTiming {
	return &midnightTiming{marker, AuxInputs{"2026-11-06", "23:59:59", date, clock}}
}
