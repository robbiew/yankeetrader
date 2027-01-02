package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
)

type childMode int

const (
	occupiedChild childMode = iota
	gatewayChild
	mercenaryChild
	planetChild
	neutralChild
	mineChild
	hiringChild
	activeChild
)

// ReplaySurvivorChain derives five six-file worlds from three measured original
// files and explicit source inputs. No partial output escapes a failed day.
func ReplaySurvivorChain(before map[string][]byte, days []EvolvedOccupiedDayInputs) ([]GatewayDay, error) {
	if len(days) != 5 {
		return nil, fmt.Errorf("five survivor days required")
	}
	var mode childMode
	switch fmt.Sprintf("%x", sha256.Sum256(before["YTDATA.DAT"])) {
	case "0e5d8934af1be3debc72708ecdd3e2825a2c4000398253fc8b793340907669a6":
		mode = mercenaryChild
	case "277c3cadeea74b02596c3d832566ff7de5b39a7a5a1b8edbd9a2ac563edd31b6":
		mode = neutralChild
	case "f545d697b28d93910407cfeb7baac96666062ebe3cb5ac3334d6a3e85f5e45b7":
		mode = planetChild
	case "7e470653aabe81d1d3402d8810aca8e2c745e800d0295abcf575d5d7e2a309d3":
		mode = mineChild
	default:
		return nil, fmt.Errorf("unknown survivor world")
	}
	var rows []GatewayDay
	if mode == mineChild {
		if days[1].Reports.NewsClock != "00:00:02" || days[1].Reports.ScoreClock != "00:00:02" {
			return nil, fmt.Errorf("mine survivor requires second-two prefix")
		}
		prefix, err := replayConvergence(before, []ConvergenceDayInputs{ConvergenceDayInputs(days[0]), ConvergenceDayInputs(days[1])}, 2)
		if err != nil {
			return nil, err
		}
		for i, r := range prefix {
			rows = append(rows, GatewayDay{Day: 306 + i, Files: r.Files, Draws: r.Planets.Draws + r.Homes.Draws + r.Tail.Draws, FinalState: r.Tail.FinalState, LotteryCandidate: r.Tail.Candidate})
		}
	} else {
		prefix, err := ReplayEvolvedOccupiedChain(before, days[:3])
		if err != nil {
			return nil, err
		}
		rows = occupiedRows(prefix)
	}
	for i := len(rows); i < len(days); i++ {
		d := days[i]
		row, err := survivorDay(rows[len(rows)-1].Files, d, 306+i, mode)
		if err != nil {
			return nil, fmt.Errorf("survivor day %d: %w", 306+i, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func survivorDay(before map[string][]byte, d EvolvedOccupiedDayInputs, day int, mode childMode) (GatewayDay, error) {
	var zero GatewayDay
	date := fmt.Sprintf("2026-11-%02d", day-304)
	score := "00:00:00"
	if mode == neutralChild && day == 309 {
		score = "00:00:01"
	}
	news := "00:00:00"
	if mode == hiringChild {
		news, score = "00:00:02", "00:00:03"
		if day == 309 && portSingleValue([4]byte(before["YTDATA.DAT"][treasuryOffset:treasuryOffset+4])) == 100 {
			score = news
		}
	}
	if d.Day != day || d.Creation != nil || d.Reports.NewsDate != date || d.Reports.ScoreDate != date || d.Reports.NewsClock != news || d.Reports.ScoreClock != score {
		return zero, fmt.Errorf("calendar or publication clock")
	}
	world := bytes.Clone(before["YTDATA.DAT"])
	ports := ReplaySurvivorPorts
	if day == 308 {
		ports = ReplayEvolvedPorts
	}
	if mode == hiringChild {
		ports = func(w []byte, s EvolvedPortSchedule) ([]byte, EvolvedPortStats, error) {
			return replayEvolvedPorts(w, s, true, true)
		}
	}
	block, port, err := ports(world, d.Ports)
	if err != nil || port.Day != day {
		return zero, fmt.Errorf("invalid survivor ports for day %d: %v", day, err)
	}
	copy(world[PortStart:], block)
	var p EvolvedPlanetStats
	in := EvolvedPlanetInputs{State: d.InitialState, Clocks: d.Planets}
	if day == 308 {
		world, p, err = ReplayEvolvedPlanets(world, in)
	} else {
		world, p, err = replayOccupiedChildPlanets(world, in, mode, nil)
	}
	if err != nil {
		return zero, err
	}
	world, m, err := replayOccupiedHomeMobile(world, ContinuationInputs{State: p.FinalState, Helpers: d.HomeHelpers}, mode, nil)
	if err != nil {
		return zero, err
	}
	var ledger gatewayLedger
	var candidate int
	tail := EvolvedTailInputs{State: m.FinalState, Helpers: d.TailHelpers}
	if mode == hiringChild {
		ledger, candidate, err = hiringTail(world, tail, nil, nil, nil)
		if err != nil {
			return zero, err
		}
	} else {
		var t EvolvedOccupiedTailStats
		world, t, err = replayOccupiedTail(world, tail, day > 308)
		if err != nil {
			return zero, err
		}
		if len(t.Battles) != 0 {
			return zero, fmt.Errorf("unexpected survivor offensive battle")
		}
		ledger.FinalForce, ledger.FinalState, ledger.Draws, candidate = t.FinalForce, t.FinalState, t.Draws, t.Candidate
	}
	world, err = ReplayInactiveRanks(world, day)
	if err != nil {
		return zero, err
	}

	files, err := gatewayReports(before, world, d.Reports, m, ledger)
	if err != nil {
		return zero, err
	}
	files["YTDATA.DAT"] = world
	return GatewayDay{Day: day, Draws: p.Draws + m.Draws + ledger.Draws, FinalState: ledger.FinalState, LotteryCandidate: candidate, Files: files}, nil
}
