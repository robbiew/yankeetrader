package qbmaint

import "fmt"

// The maintenance watermark, news and scoreboard are sampled separately.
// In particular, a printed 24:00:00 does not imply a calendar carry.
type midnightTiming struct {
	// Independent one-based reads across ports, then occupied planets.
	// Zero means the read never crosses midnight during production.
	timerWrap, dateChange int
	marker                int
	reports               AuxInputs
}

func validEconomyMinute(v float64, late bool) bool {
	if late {
		return v >= 1439 && v < 1440
	}
	return v >= 0 && v < 1
}

// ReplayMidnightMaintenance starts the original 5M Mercenary Base control
// at 23:59:59 on November 6. Day is the launch day, even if DOS writes
// the following day's watermark. This is a one-shot research replay.
func ReplayMidnightMaintenance(before map[string][]byte, cycles int) (ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return ActiveDay{}, err
	}
	if digest != "628fb367e80d952c187419658c46ac62b3ef6cc61e0ed1d7d0ee10078e19a712" {
		return ActiveDay{}, fmt.Errorf("unqualified midnight input")
	}
	profile, ok := map[int]activeProfile{14000: activeCross14, 14750: activeCross1475, 16100: activeCross161, 100000: activeMid100, 80000: activeMid80, 50000: activeMid50}[cycles]
	if !ok {
		return ActiveDay{}, fmt.Errorf("unqualified midnight clock")
	}
	return activeDay(before, 310, profile)
}

func midnightReports(marker int, date, clock string) *midnightTiming {
	return &midnightTiming{marker: marker, reports: AuxInputs{"2026-11-06", "23:59:59", date, clock}}
}

func (m *midnightTiming) productionDay(day, ordinal int) int {
	if m != nil && m.dateChange > 0 && ordinal >= m.dateChange {
		return day + 1
	}
	return day
}

func (m *midnightTiming) lateAt(ordinal int) bool {
	return m != nil && (m.timerWrap == 0 || ordinal < m.timerWrap)
}

func (t mixedTiming) productionClock(day, ordinal int) (int, [4]byte) {
	initial, _ := t.seconds()
	seconds := t.economyTicks.at(ordinal, initial)
	return t.midnight.productionDay(day, ordinal), productionMinute(seconds, t.midnight != nil)
}

func productionMinute(seconds float32, crossingMidnight bool) [4]byte {
	if crossingMidnight && seconds == 0 {
		return [4]byte{0, 0, 0x48, 0}
	}
	return portSingleBytes(seconds / 60)
}

func crossing(wrap, change int, score string) *midnightTiming {
	m := midnightReports(311, "2026-11-07", score)
	m.timerWrap, m.dateChange = wrap, change
	return m
}
