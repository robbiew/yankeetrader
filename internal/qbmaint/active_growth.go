package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func lotteryWorld(w []byte) bool {
	return fmt.Sprintf("%x", sha256.Sum256(w)) == "1bec377b94b3365b342cb8e8cf28c3b2a3eefb7708e1726d2239a5b299d759cd"
}

// ReplayLotteryPorts derives the complete day 298 port block. firstTick is
// the first DOS record sampled at 0.05s instead of midnight's zero residue.
func ReplayLotteryPorts(w []byte, firstTick int) ([]byte, error) {
	if !lotteryWorld(w) || firstTick < 3052 || firstTick > 4051 {
		return nil, fmt.Errorf("unknown lottery input or tick")
	}
	return lotteryPorts(w, firstTick, 4052)
}

func lotteryPorts(w []byte, firstTick, secondTick int) ([]byte, error) {
	var s EvolvedPortSchedule
	for r := 3052; r <= 4051; r++ {
		v := [4]byte{0, 0, 0x48, 0}
		if r >= secondTick {
			v = portSingleBytes(float32(.10) / 60)
		} else if r >= firstTick {
			v = portSingleBytes(float32(.05) / 60)
		}
		s.Days = append(s.Days, 298)
		s.TimerMinutes = append(s.TimerMinutes, v)
	}
	block, _, err := portEconomy(w, s, portProfile{award: true})
	return block, err
}

func midnightLottery() LotterySchedule {
	return LotterySchedule{Low: 67, Top: portSingleBytes(.05), First: portSingleBytes(.05), Remaining: portSingleBytes(.10), Selection: portSingleBytes(.16), NewsClock: "00:00:00", ScoreClock: "00:00:00"}
}

// LotteryGrowth retains only the award and its next economic update.
type LotteryGrowth struct {
	Award                     ActiveResult
	Next                      []byte
	BeforeGrowth, AfterGrowth uint32
}

// ReplayLotteryGrowth starts at the October 25 control. Its award uses the
// conditional blocked-HQ clock schedule. The following day starts a new RNG.
func ReplayLotteryGrowth(w []byte) (LotteryGrowth, error) {
	if !lotteryWorld(w) {
		return LotteryGrowth{}, fmt.Errorf("unknown lottery growth world")
	}
	award, err := ReplayPlayerLottery(w, midnightLottery())
	if err != nil {
		return LotteryGrowth{}, err
	}
	if award.Slot != 45 {
		return LotteryGrowth{}, fmt.Errorf("unexpected award slot %d", award.Slot)
	}
	world := bytes.Clone(w)
	record := 4051 + award.Slot
	at := (record - 1) * RecordSize
	copy(world[at:], award.Planet)
	rng := qbrng.New(5)
	rng.RandomizeMBF(portSingleBytes(-1.97))
	// Each earlier active record consumes three eager event rolls.
	for r := 4052; r < record; r++ {
		if world[(r-1)*RecordSize+88] != 0 {
			for range 3 {
				rng.Float32()
			}
		}
	}
	next, stats, err := replayQualifiedPlanetEconomy(world, EvolvedPlanetInputs{State: rng.State(), Clocks: []PlanetClock{{record, 299, portSingleBytes(float32(1.97) / 60)}}}, "lottery growth")
	if err != nil {
		return LotteryGrowth{}, err
	}
	return LotteryGrowth{award, bytes.Clone(next[at : at+RecordSize]), rng.State(), stats.FinalState}, nil
}
