package qbmaint

import (
	"bytes"
	"fmt"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// lotteryDay is private to the fingerprinted, blocked-HQ October chain.
// Day 299 receives the six generated files, including the newly linked planet.
func lotteryDay(before map[string][]byte, day int, deletion bool) (ActiveDay, error) {
	firstRemaining := 3
	var row ActiveDay
	w := bytes.Clone(before["YTDATA.DAT"])
	rng := qbrng.New(5)
	timer := portSingleBytes(1.97)
	clock, date := "00:00:02", "2026-10-26"
	in := LotterySchedule{Top: timer, First: timer, Remaining: timer, Selection: timer}
	var block []byte
	var err error
	if day == 298 {
		clock, date = "00:00:00", "2026-10-25"
		rng.RandomizeMBF([4]byte{0, 0, 0xc8, 0})
		in = midnightLottery()
		if deletion {
			block, err = lotteryPorts(w, 3339, 4009)
			in.Top, in.First, in.Remaining, in.Selection = portSingleBytes(.10), portSingleBytes(.10), portSingleBytes(.16), portSingleBytes(.21)
			firstRemaining = 15
		} else {
			block, err = ReplayLotteryPorts(w, 3604)
		}
	} else {
		rng.RandomizeMBF(portSingleBytes(-1.97))
		var ports EvolvedPortSchedule
		for range PortCount {
			ports.Days = append(ports.Days, day)
			ports.TimerMinutes = append(ports.TimerMinutes, portSingleBytes(float32(1.97)/60))
		}
		block, _, err = portEconomy(w, ports, portProfile{award: true})
	}
	if err != nil {
		return row, err
	}
	copy(w[PortStart:], block)
	row.Startup = rng.State()
	planets := EvolvedPlanetInputs{State: row.Startup}
	for r := 4052; r <= 4151; r++ {
		if w[(r-1)*RecordSize+88] != 0 {
			planets.Clocks = append(planets.Clocks, PlanetClock{r, day, portSingleBytes(float32(portSingleValue(in.Top)) / 60)})
		}
	}
	w, p, err := replayQualifiedPlanetEconomy(w, planets, "lottery")
	if err != nil {
		return row, err
	}
	get := func(r, o int) int { return int(portSingleValue(activeRaw(w[(r-1)*RecordSize:], o))) }
	put := func(r, o, n int) { b := encode(n); copy(w[(r-1)*RecordSize+o:], b[:]) }
	_, leader := activeLeader(w)
	players, err := playerPhases(w, day, nil)
	if err != nil {
		return row, err
	}
	copy(w[RecordSize:], players)
	s := activeStream{rng: qbrng.New(p.FinalState)}
	s.seed(1, 0x1f88, in.Top)
	destination := 52 + int(s.next()*3000)
	if get(destination, 93) != 0 {
		return row, fmt.Errorf("occupied Wanderer destination")
	}
	for r := 52; r <= 3051; r++ {
		if get(r, 93) == 1 {
			put(r, 93, 0)
		}
	}
	put(destination, 93, 1)
	put(4151, 77, get(4151, 77)+int(s.next()*25))
	// In this control the only physical Xannor force is HQ. All the
	// pointers coalesce there. An eligible leader consumes both hunt rolls.
	hq := get(1165, 81)
	regen := activeRegeneration(leader, hq)
	if leader > 0 {
		s.next()
		s.next()
	}
	put(1165, 81, hq+regen)
	for group := 2; group <= 20; group++ {
		put(51+group, 105, 1114)
	}
	result := ActiveResult{Players: players}
	events, err := result.blockedHQ(w, &s, in, firstRemaining)
	if err != nil {
		return row, err
	}
	result.applyAward(w)
	put(1, 81, day)
	news, board, err := activeDayReports(players, 100*result.HQForce, AuxInputs{date, clock, date, clock}, events, regen)
	if err != nil {
		return row, err
	}
	news = playerMaintenanceNews(news, before["YTDATA.DAT"], players)
	news = append(append(news[:len(news)-1], result.LotteryNews...), 26)
	files := map[string][]byte{
		"YTDATA.DAT":  w,
		"YTNAME.DAT":  bytes.Clone(before["YTNAME.DAT"]),
		"YTNEWS.DAT":  news,
		"YTYNEWS.DAT": bytes.Clone(before["YTNEWS.DAT"]),
		"YTSCORE.ASC": board,
		"YTRMSG.DAT":  append(bytes.Clone(before["YTRMSG.DAT"]), result.Radio...),
	}
	row.GatewayDay = GatewayDay{Day: day, Files: files, Draws: p.Draws + s.draws, FinalState: s.rng.State(), LotteryCandidate: result.Candidate}
	row.Seeds = s.seeds
	row.BeforeLottery = result.BeforeLottery
	row.BeforeProduction = result.BeforeProduction
	return row, nil
}

func (result *ActiveResult) applyAward(w []byte) {
	if result.Winner != 0 {
		copy(w[(4050+result.Slot)*RecordSize:], result.Planet)
		for off, b := range result.WorldFields {
			copy(w[off:], b[:])
		}
	}
}
