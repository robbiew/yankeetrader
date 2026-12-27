package qbmaint

import (
	"bytes"
	"fmt"
)

// ReplaySurvivorPorts models only the retained full-stock midnight handoffs
// 308->309 and 309->310. It reuses the qualified arithmetic without widening
// ReplayEvolvedPorts. No RNG, native target or phase correction is accepted.
// The returned block is independently owned; errors return no partial block.
func ReplaySurvivorPorts(before []byte, s EvolvedPortSchedule) ([]byte, EvolvedPortStats, error) {
	return replayEvolvedPorts(before, s, true, false)
}

// ReplayGatewayPorts adds the retained neutral Gateway Cache and unique physical
// link admission to the survivor writer. This qualifies only port economy,
// not gateway planet, mobile, lottery or report phases.
func ReplayGatewayPorts(before []byte, s EvolvedPortSchedule) ([]byte, EvolvedPortStats, error) {
	fail := func() ([]byte, EvolvedPortStats, error) {
		return nil, EvolvedPortStats{}, fmt.Errorf("gateway ports: neutral cache and unique physical link required")
	}
	if len(before) != WorldRecords*RecordSize {
		return fail()
	}
	rec := before[(4054-1)*RecordSize:]
	if !bytes.Equal(rec[:41], []byte(fmt.Sprintf("%-41s", "Gateway Cache"))) || portSingleValue([4]byte(rec[73:77])) != 0 || portSingleValue([4]byte(rec[85:89])) != 13 {
		return fail()
	}
	for sector := 1; sector <= 3000; sector++ {
		o := (50+sector)*RecordSize + 93
		linked := portSingleValue([4]byte(before[o:o+4])) == 3
		if linked != (sector == 3000) {
			return fail()
		}
	}
	return ReplaySurvivorPorts(before, s)
}
