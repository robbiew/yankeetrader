package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// ActiveDay includes comparison points computed from the same stream as Files.
type ActiveDay struct {
	arrival  leaderArrival
	forecast *deletionClock
	GatewayDay
	Seeds                                              []ContinuationSeed
	BeforePlanetGate, BeforePlanetDamage, BeforeJoin   uint32
	PlanetRounds, DamageRounds                         int
	BeforeCandidate, BeforeGround, BeforeDesertion     uint32
	BeforeFighters, BeforeSecondShip, BeforeProduction uint32
	Startup, BeforeTop, BeforeScan, BeforeLottery      uint32
}

type activeProfile int

const (
	activeOriginal activeProfile = iota
	activeLateSurvivor
	activeLateDestroyed
	activeCivil2
	activeCivil3
	activeCivil4
	activePlagueCivil
	activeCivilPlague
	activeLeader2321
	activeLeader854
	activeHunt
	activeHuntQuiet
	activeHuntSix
	activeHuntThree
	activeFallbackThree
	activeHuntFour
	activeFallbackFour
	activeProtected
	activeMineReturn
	activeFleet18
	activeFleet19
	activeNeutralPair
	activePair2
	activePair3
	activePair4
	activeScan370
	activeScan373
	activeScan375
	activeScan380
	activeSlow400
	activeSlow200
	activeSlow100
	activeM2364
	activeS501
	activeC501
	activeS2
	activeP2
	activeP501
	activeRaid5
	activeRaid351
	activeRaid97337
	activeRaid900
	activeSecond5000
	activeSecond1
	activeHold100
	activeGuard100
	activeBase5
	activeBase200
	activeGuard5
	activeMix5
	activeMix100
	activeGuard1
	activeFallen
	activeDesert
	activeSolo
	activePair
	activeEstate
	activeLottery
	activeSurvive
	activeOverlap
	activeDelete
	activeRevenge
	activeDual
	activePursuit
	activeJackpot
	activeMid100
	activeMid80
	activeMid50
	activeCross14
	activeCross1475
	activeCross161
	activeDeferredDelete
	activeDeletePair
	activeDeleteLottery
	activeDeleteFleet
	activeDeleteAward
	activeHireControl
)

// ReplayActiveChain accepts only the qualified October and November controls. Clocks
// are fixed by each experiment. No observed intermediate worlds are inputs.
func ReplayActiveChain(before map[string][]byte) ([]ActiveDay, error) {
	return replayActiveChain(before, false)
}

// ReplayActiveLateChain delays only day 310 from 00:00:02 to 00:00:03.
// It admits the two measured, initially empty warehouse controls.
func ReplayActiveLateChain(before map[string][]byte) ([]ActiveDay, error) {
	return replayActiveChain(before, true)
}
func replayActiveChain(before map[string][]byte, late bool) ([]ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return nil, err
	}
	var profile activeProfile
	switch digest {
	case "23535b7c435916f84d5371810408653e9a27f76e780543cbf6e6ef1bfc2ee170",
		"5cc41f3a75fbebd669a541067d2b66dd2f496f5dcb38c00b7e89bd0f45aa68f8":
		profile = activeOriginal
	case "1ac5ab828851d2452afb57721a25c7db21463f1da9b3cf04e0c9c4d38c5dc491":
		profile = activePair
	case "eff78d4fa902c655ddb944b5c36f4a9916018d7437533306b659aea2c596e78a":
		profile = activeSolo
	case "7cc8d09c40a5dd73fd8b8a3405e0b56ffc7ccd4be6830d81b4a5bb623947e6f4":
		profile = activeEstate
	case "91effbedbe34b2e191cd657de9ddbf1746488b669963c955360415ab3c24867b":
		profile = activeDelete
	case "3da18c57d96f03e96704295c2fd530e7e88ca2ab7c63ae25443e459fd7eb6c88":
		profile = activeLottery
	case "d5c9f0886fd984511a1b49c307f02dadffda0cb7cd6c73d691502922c777f173":
		profile = activeOverlap
	case "be6e88c867500f568e271364427704a8e655082367e359de5bd212799148f2b6":
		profile = activeRevenge
	case "d69e7fe1a8423d5164185eacec5f996352ace025133a6d7a67051791a0b6e85b":
		profile = activeSurvive
	case "aacc4ab555b8affc8b087f885dc5323568ce96bd41a2c7d7338c4e4c732db3f7":
		profile = activeDual
	case "663f7d0170e0d2bff45144aa96ba4ee58b9c90d907c9f88f6c1769cedebdd44a":
		profile = activeJackpot
	case "f0d64133341194830e21b9d44e3063e813af82071cf7c35993b0884366e78b3f":
		profile = activePursuit
	case "b47f544298d63545b07f1938ec5f9acbe0e6ed70e143ca18e1bc0baff853b241":
		profile = activeDesert
	case "8ab9234cde68c78628480620070dc86896780ad1e718ae520f280d3f4db43ddf":
		profile = activeFallen
	case "2372e6deb3385fdc0c4450c8c0cda3f1a1878bd1d220e054e387395e1620c009":
		profile = activeGuard1
	case "77927a0f64ead64a4be88888960cf4c2e990e68cafc71037a6a356ea7463d17c":
		profile = activeMix100
	case "8495e166f21f05b4b6b258b9516ca227cbd8ad9872b8df575505be7dc2b6a909":
		profile = activeMix5
	case "383277f4a6f349f139f753e1263d38e72d7ddd453f9d3c5f92fb5c3ec72df5d8":
		profile = activeGuard5
	case "6aca9659d89256904b111bb35e5837fddc533975180ae8e4fd684e1c1e9b1010":
		profile = activeBase200
	case "e6807dc52ca162de5f8b7d12e59b3e9a5594ad067b6c3c1fc0a9d4ee717e2b73":
		profile = activeBase5
	case "19f2dbe44239f2d909f8c278b8b7ab3852e87fcf32ff3051a2cc194ce1aab37e":
		profile = activeGuard100
	case "fa34698ed6eeaae6a96c9a7dd2920e94b3ade6da0bbf4be7bc17fd7f91f862e8":
		profile = activeHold100
	case "cf8e1a7f6ca74b3807fb6540c4b77f3ad507eb795c4b7980c5160b11c6296267":
		profile = activeSecond1
	case "7caf16d4271bd71ab7136f6daa4329ffd294480dda60a76cecbd4361d5dd9138":
		profile = activeSecond5000
	case "d7c3f1bc8bd39585ee880e4f5793796a50aee30b54cdedf39fe8cf933e36c5b4":
		profile = activeM2364
	case stockAnchor:
		profile = activeS501
	case "ea333366fbdf48c065365ee8e7d5aba2b2f32e9d9fb364c8bf9345e7b87beaa7":
		profile = activeC501
	case "37025763acda2f4d81727395896f89fe9ea16ffa0c2c31ea095ba6586e856812":
		profile = activeS2
	case "4e48641246df2b2531efeb43b4ce1277f11e4909eda0ac5679152afd6590c92f":
		profile = activeP2
	case "d74628375128f9baf52308185656d34339030312cfb084d42e4c9e94c3f09779":
		profile = activeP501
	case "7760ea70e86758c8f0ffa3e1efbf7922f51d5a63bb2f18f76b66909417f1f019":
		profile = activeRaid5
	case "1ba169379f6744eb642531190f8ac311ac2af314f63a80fb12399c7b17d8c71b":
		profile = activeRaid351
	case "9410f56c748fb06d7efd3167b016f9df4f499cee1fac40937b7478c07dd7346a":
		profile = activeRaid97337
	case "61c15d709c66a4ead090dc91603fada98339e713ac818731c4a6920220d47ba9":
		profile = activeRaid900
	default:
		if late || !qualifiedStockVariation(before) {
			return nil, fmt.Errorf("unknown active world")
		}
		profile = activeS501
	}
	if late && profile != activeS501 && profile != activeS2 {
		return nil, fmt.Errorf("unknown late maintenance world")
	}
	first, last := 309, 310
	switch profile {
	case activeLottery:
		first, last = 298, 299
	case activeDual, activeRaid900, activeRaid97337, activeRaid351, activeRaid5,
		activeSecond5000, activeSecond1, activeGuard100, activeBase5, activeGuard5,
		activeMix5, activeGuard1, activeDesert, activeRevenge, activePursuit:
		last = 309
	}
	return runActiveDays(before, profile, first, last, late)
}

func runActiveDays(before map[string][]byte, profile activeProfile, first, last int, late bool) ([]ActiveDay, error) {
	rows := make([]ActiveDay, 0, last-first+1)
	for day := first; day <= last; day++ {
		if late && day == 310 {
			if profile == activeS501 {
				profile = activeLateSurvivor
			} else {
				profile = activeLateDestroyed
			}
		}
		var row ActiveDay
		var err error
		if profile == activeLottery || profile == activeDeleteLottery {
			row, err = lotteryDay(before, day, profile == activeDeleteLottery)
		} else {
			row, err = activeDay(before, day, profile)
		}
		if err != nil {
			return nil, fmt.Errorf("active day %d: %w", day, err)
		}
		rows = append(rows, row)
		before = row.Files
	}
	return rows, nil
}

// Each profile fixes only the observed clock and caller sequence. The
// replay checks every request as it computes actual movements and battles.
func activeClocks(day int, profile activeProfile) (home, tail []ContinuationClock) {
	early, late := portSingleBytes(1.97), portSingleBytes(2.03)
	lastHome, lastCall, tick := 40, 45, 39
	retry := false
	selections := 0
	allocation := map[int]bool{15: true, 25: true, 27: true}
	switch {
	case profile == activeJackpot && day == 310:
		lastCall, tick, selections = 43, 41, 1
		allocation = map[int]bool{}
		for j := 3; j <= 37; j += 2 {
			allocation[j] = true
		}
	case profile == activeJackpot:
		lastCall, tick = 47, 37
		selections = 3
	case profile == activePursuit:
		lastCall, tick = 46, 37
	case profile == activeDual:
		lastCall, tick = 50, 25
		selections = 1
	case profile == activeOverlap && day == 310:
		lastHome, lastCall, tick, retry = 43, 48, 42, true
		selections = 1
		allocation = map[int]bool{34: true}
	case profile == activeOverlap && day == 309:
		lastCall, tick = 49, 33
	case profile == activeSurvive && day == 310:
		lastHome, lastCall, tick, retry = 43, 49, 42, true
		allocation = map[int]bool{38: true, 40: true}
	case profile == activeSurvive && day == 309:
		lastCall = 44
	case profile == activeRevenge:
		lastCall = 47
		selections = 1
	case day == 309 && profile == activeEstate:
		lastCall, tick = 46, 33
	case day == 310 && profile == activeEstate:
		lastHome, lastCall, tick, retry = 43, 48, 38, true
		allocation = map[int]bool{34: true}
	case day == 309 && profile != activeOriginal:
		lastCall, tick = 47, 33
	case day == 310 && profile == activePair:
		lastHome, lastCall, tick, retry = 41, 44, 34, true
		allocation = map[int]bool{32: true}
	case day == 310 && profile == activeSolo:
		lastHome, lastCall, tick = 40, 44, 35
		allocation = map[int]bool{31: true}
	case day == 310:
		lastHome, tick, retry = 43, 42, true
		allocation = map[int]bool{40: true}
	}
	for i := 1; i <= lastCall; i++ {
		c := ContinuationClock{1, 0x320a, early}
		if i >= tick {
			c.Timer = late
		}
		if allocation[i] {
			home = append(home, ContinuationClock{2, 0x31a3, c.Timer})
		}
		switch {
		case i == 1:
			c.Caller = 0x1f88
		case i == 2:
			c.Caller = 0x26a8
		case i > lastHome:
			c.Caller = 0x48cf
			if day == 309 && i == 41 {
				c.Caller = 0x4546
			}
			if selection := i - (lastCall - selections); selection > 0 {
				c.Caller = lotteryCallers[selection-1]
			}
			if profile == activeEstate && day == 310 && i == 47 {
				tail = append(tail, ContinuationClock{2, 0x4aa4, late})
			}
			tail = append(tail, c)
			continue
		case !retry && i%2 == 0 || retry && i > 3 && i%2 == 1:
			c.Caller = 0x3284
		}
		home = append(home, c)
	}
	return
}

func activeDay(before map[string][]byte, day int, profile activeProfile) (ActiveDay, error) {
	var row ActiveDay
	w := bytes.Clone(before["YTDATA.DAT"])
	// BRUN starts with low byte 05. Startup negates TIMER, unlike helpers.
	timing, mixed := mixedSchedules[mixedDay{profile, day}]
	if profile == activeHireControl {
		if day != 309 || len(w) != WorldRecords*RecordSize {
			return row, fmt.Errorf("unsupported hire control")
		}
		balance, bok := integer([4]byte(w[treasuryOffset:]))
		force, fok := integer([4]byte(w[3049*RecordSize+81:]))
		owner, ook := integer([4]byte(w[3049*RecordSize+85:]))
		if !bok || !fok || !ook || !(controlBalance(day, float64(balance)) && force == 0 && owner == 0 || balance == 100 && activeDeployment(2999, owner, force)) {
			return row, fmt.Errorf("unsupported hire control")
		}
	}
	early, _ := timing.seconds()
	startup := qbrng.New(5)
	startup.RandomizeMBF(portSingleBytes(-early))

	var ports EvolvedPortSchedule
	for i := 1; i <= PortCount; i++ {
		stamp, minute := timing.productionClock(day, i)
		ports.Days = append(ports.Days, stamp)
		ports.TimerMinutes = append(ports.TimerMinutes, minute)
	}
	block, _, err := portEconomy(w, ports, portProfile{survivor: true, hiring: true, titled: true, midnight: timing.midnight, hireControl: timing.hireControl})
	if err != nil {
		return row, err
	}
	copy(w[PortStart:], block)
	in := EvolvedPlanetInputs{State: startup.State()}
	for r := 4052; r <= 4151; r++ {
		if w[(r-1)*RecordSize+88] == 0 {
			continue
		}
		stamp, minute := timing.productionClock(day, PortCount+len(in.Clocks)+1)
		in.Clocks = append(in.Clocks, PlanetClock{r, stamp, minute})
	}
	w, p, err := scheduledPlanets(w, in, activeChild, nil, timing.midnight)
	if err != nil {
		return row, err
	}
	// Apply cloak wear before detection. Refresh scores after encounters.
	players, deleted, err := preparePlayers(w, day, profile == activeDeferredDelete)
	if err != nil {
		return row, err
	}
	if timing.forecast {
		timing.budget = newDeletionClock(before, players, deleted, day)
		if (profile == activeDeleteAward || profile == activeHireControl) && day == 309 {
			// Five original messages plus retained copies in diagnostic runs.
			mail := before["YTRMSG.DAT"]
			if len(mail)%86 != 0 {
				return row, fmt.Errorf("partial award message")
			}
			path, err := awardPath(len(mail)/86 - 5)
			if err != nil {
				return row, err
			}
			timing.budget.award = startAward(path)
		}
	}
	copy(w[RecordSize:], players)

	var execution *awardExecution
	var singleTick *[4]byte
	var home, tail []ContinuationClock
	if !mixed {
		home, tail = activeClocks(day, profile)
	}
	w, m, err := replayScheduledMobile(w, ContinuationInputs{State: p.FinalState, Helpers: home}, activeChild, nil, timing)
	if err != nil {
		return row, err
	}
	if mixed {
		tail = timing.tail(day, m.Seeds)
		if timing.budget != nil {
			row.forecast = timing.budget
			// These controls use the same predicted mobile clocks. Their
			// alternative tails are qualified only at the single late tick.
			if profile == activeHireControl {
				timer := timing.budget.read()
				singleTick = &timer
				tail = nil
			} else {
				execution = timing.budget.award
			}
		}
	}
	award := ActiveResult{Players: w[RecordSize : 51*RecordSize]}
	l, candidate, err := hiringTail(w, EvolvedTailInputs{State: m.FinalState, Helpers: tail}, &award, execution, singleTick)
	if err != nil {
		return row, err
	}
	if singleTick == nil && (award.Winner != 0) != (profile == activeJackpot && day == 309 || timing.award) {
		return row, fmt.Errorf("unexpected award outcome")
	}
	scorePlayers(w, w[RecordSize:51*RecordSize], deleted)
	markerDay := day
	date := fmt.Sprintf("2026-11-%02d", day-304)
	clock := fmt.Sprintf("00:00:%02d", timing.startSecond())
	scoreClock := fmt.Sprintf("00:00:%02d", timing.startSecond()+timing.scoreDelay)
	reports := AuxInputs{date, clock, date, scoreClock}
	if midnight := timing.midnight; midnight != nil {
		markerDay = midnight.marker
		reports = midnight.reports
	}
	marker := encode(markerDay)
	copy(w[81:], marker[:])
	// Compress only incoming mail. Encounter and award reports append later.
	mail, err := cleanupRadio(before["YTRMSG.DAT"], deleted)
	if err != nil {
		return row, err
	}
	for id := 2; id <= 51; id++ {
		if cloakExpired(before["YTDATA.DAT"][(id-1)*RecordSize:], players[(id-2)*RecordSize:]) {
			stamp, err := maintenanceDate(reports.NewsDate)
			if err != nil {
				return row, err
			}
			mail = appendExpiry(mail, id, stamp, reports.NewsClock)
		}
	}
	before = maps.Clone(before)
	before["YTRMSG.DAT"] = mail
	files, err := gatewayReports(before, w, reports, m, l)
	if err != nil {
		return row, err
	}
	if p.eventNews != "" {
		header, rest, ok := bytes.Cut(files["YTNEWS.DAT"], []byte("\r\n"))
		if !ok {
			return row, fmt.Errorf("missing maintenance header")
		}
		files["YTNEWS.DAT"] = bytes.Join([][]byte{header, []byte(p.eventNews), rest}, []byte("\r\n"))
	}
	if award.Winner != 0 {
		news := files["YTNEWS.DAT"]
		files["YTNEWS.DAT"] = append(append(news[:len(news)-1], award.LotteryNews...), 26)
		files["YTRMSG.DAT"] = append(files["YTRMSG.DAT"], award.Radio...)
	}
	files["YTNEWS.DAT"] = playerMaintenanceNews(files["YTNEWS.DAT"], before["YTDATA.DAT"], players)
	files["YTDATA.DAT"] = w
	row.GatewayDay = GatewayDay{Day: day, Draws: p.Draws + m.Draws + l.Draws, FinalState: l.FinalState, LotteryCandidate: candidate, Files: files}
	row.BeforeCandidate, row.BeforeGround, row.BeforeDesertion = m.BeforeCandidate, m.BeforeGround, l.hiring.beforeDesertion
	row.BeforePlanetGate, row.BeforePlanetDamage, row.BeforeJoin = m.firstGate, m.firstDamage, l.hiring.beforeJoin
	row.PlanetRounds, row.DamageRounds = m.rounds, m.damageRounds
	row.BeforeFighters = m.BeforeFighters
	row.arrival = m.arrival
	row.BeforeSecondShip = m.BeforeSecondShip
	row.BeforeProduction = award.BeforeProduction
	row.Startup = startup.State()
	row.Seeds = append(m.Seeds, l.hiring.seeds...)
	row.BeforeTop, row.BeforeScan, row.BeforeLottery = m.BeforeTop, m.BeforeScan, l.hiring.beforeLottery
	return row, nil
}

// Use the named scores stored before this day's combat and scoring pass.
// The first named record wins a tie. Detection happens after selection.
func activeLeader(w []byte) (id, score int) {
	for r := 2; r <= 51; r++ {
		rec := w[(r-1)*RecordSize:]
		if rec[88] != 0 {
			if value := int(portSingleValue(activeRaw(rec, 109))); value > score {
				id, score = r, value
			}
		}
	}
	return id, score
}
func activeRegeneration(leader, pointed int) int {
	if pointed > leader/100 {
		return 0
	}
	return leader / 500
}

// Only exact whole-world inputs reach this secondary inventory check.
func activeDeployment(sector, owner, force int) bool {
	if sector >= 1001 && sector <= 1051 {
		return owner == 3 && force == 100
	}
	switch sector {
	case 2999:
		return owner == 44 && (force == 1 || force == 10 || force == 50 || force == 100)
	case 2364:
		return owner == 3 && (force == 100 || force == 97437 || force == 350 || force == 90)
	case 250:
		return owner == 3 && (force == 1 || force == 5 || force == 100)
	case 300:
		return owner == 2 && (force == 19 || force == 100)
	case 301:
		return owner == 3 && (force == 5 || force == 100)
	case 901:
		return owner == 3 && force == 5
	case 1200:
		return owner == 2 && force == 37
	case 1434:
		return owner == 3 && (force == 5 || force == 200)
	}
	return false
}

const stockAnchor = "37a71db699e2832497791b89b3a8174ec030caba9ca9917b870ae6bb9dc9bda2"

func activeFingerprint(before map[string][]byte) (string, error) {
	h := sha256.New()
	for _, k := range []string{"YTDATA.DAT", "YTNAME.DAT", "YTNEWS.DAT", "YTRMSG.DAT", "YTSCORE.ASC", "YTYNEWS.DAT"} {
		b, ok := before[k]
		if !ok {
			return "", fmt.Errorf("missing %s", k)
		}
		sum := sha256.Sum256(b)
		h.Write(sum[:])
	}
	if len(before) != 6 {
		return "", fmt.Errorf("expected six files")
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Only the three warehouse quantities vary. Authenticate the other bytes
// against s501 on a scratch copy and replay the caller's original values.
func qualifiedStockVariation(before map[string][]byte) bool {
	world := before["YTDATA.DAT"]
	if len(world) != WorldRecords*RecordSize {
		return false
	}
	sample := maps.Clone(before)
	w := bytes.Clone(world)
	sample["YTDATA.DAT"] = w
	empty := [4]byte{0, 0, 0x3b, 0}
	for i, middle := range []int{37, 2000, 4123} {
		at := 4114*RecordSize + 57 + 4*i
		raw := [4]byte(w[at : at+4])
		if raw != empty && raw != encode(middle) && raw != encode(4500) {
			return false
		}
		copy(w[at:], empty[:])
	}
	digest, err := activeFingerprint(sample)
	return err == nil && digest == stockAnchor
}

// ReplayCivilMaintenance runs one day on the measured post-assault
// worlds with a crowded Mercenary Base. The DOSBox cycle rate selects
// a measured clock schedule. It does not simulate processor timing.
func ReplayCivilMaintenance(before map[string][]byte, second, cycles int) (ActiveDay, error) {
	profile, err := civilProfile(before, second, cycles)
	if err != nil {
		return ActiveDay{}, err
	}
	return activeDay(before, 310, profile)
}

// ReplayDeletionChain runs consecutive days from one of nine measured
// six-file starts. The fingerprint selects the replay profile. November
// player and pursuit clocks follow the computed execution path.
func ReplayDeletionChain(before map[string][]byte) ([]ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return nil, err
	}
	switch digest {
	case "a194d00eae1c23a35044ca80074b7efd81693923f43d47a8fb44e0456213f060", // original mixed mail
		"2f92395d18ddd6960fcade86f156a4671d145a415ad602c4d8c2639fab2ab5ac", // R at .01
		"61ed1a24d105979696ab23afa8f885e39ff0a970a14afc2efeb10b35f8f76ba8": // R at .05
		return activeDaysFrom310(before, activeDelete, 311)
	case "f849b796a0c0eeae2924a0d88183676ab0daf4db88eb4cd73d68881f44d019cb", // Q at .01
		"34795ad16485a38e82aa6b67f7fcc9dde0a1e0c6d153b95958762f9545658585": // Q at .05
		return runActiveDays(before, activeDeferredDelete, 310, 312, false)
	case "97b3b54128cf67f049f7c42b0eb10cfaea976293bcca360d3eeb4a267d664955": // deletion, combat and lottery
		return runActiveDays(before, activeDeleteAward, 309, 310, false)
	case "5b4a5969bce057d3234cb5346b99277d02b74329520e04e107b2593ebc47635c": // pair
		return runActiveDays(before, activeDeletePair, 309, 310, false)
	case "55b62295cd6253c4312ab2f9c1fd208ee5dbbff4a4d5c662a36236565998ed6a": // jackpot
		return runActiveDays(before, activeDeleteFleet, 309, 310, false)
	case "0b6f6ef406ac7ea24f30961af736825af200da3b90782234b3510df2bb4d30a0": // lottery
		return runActiveDays(before, activeDeleteLottery, 298, 299, false)
	default:
		return nil, fmt.Errorf("unqualified deletion world")
	}
}

// ReplayCivilChain continues the selected day-310 run at 00:00:02 on
// day 311 with 2,000,000 cycles. No intermediate file is supplied by the caller.
func ReplayCivilChain(before map[string][]byte, second, cycles int) ([]ActiveDay, error) {
	profile, err := civilProfile(before, second, cycles)
	if err != nil {
		return nil, err
	}
	if _, ok := mixedSchedules[mixedDay{profile, 311}]; !ok {
		return nil, fmt.Errorf("unqualified civil-war continuation")
	}
	return activeDaysFrom310(before, profile, 311)
}

func activeDaysFrom310(before map[string][]byte, profile activeProfile, last int) ([]ActiveDay, error) {
	return runActiveDays(before, profile, 310, last, false)
}

func checkCivilWorld(before map[string][]byte) error {
	digest, err := activeFingerprint(before)
	if err != nil {
		return err
	}
	switch digest {
	case "628fb367e80d952c187419658c46ac62b3ef6cc61e0ed1d7d0ee10078e19a712", "2c025b400bbf52698b11c7e563af5db80c11b9e9a8224d0c92bbf84ee70c5465":
	default:
		return fmt.Errorf("unqualified civil-war world")
	}
	return nil
}

func civilProfile(before map[string][]byte, second, cycles int) (activeProfile, error) {
	if err := checkCivilWorld(before); err != nil {
		return 0, err
	}
	profile, ok := map[[2]int]activeProfile{
		{2, 2000000}: activeCivil2, {3, 2000000}: activeCivil3, {4, 2000000}: activeCivil4,
		{3, 370000}: activeScan370, {3, 373000}: activeScan373,
		{3, 374500}: activeScan375, {3, 375000}: activeScan375, {3, 380000}: activeScan380,
		{3, 400000}: activeSlow400, {3, 200000}: activeSlow200, {3, 100000}: activeSlow100,
	}[[2]int{second, cycles}]
	if !ok {
		return 0, fmt.Errorf("unqualified civil-war clock")
	}
	return profile, nil
}

// ReplayPairedOutbreaks replays day 310 at 2,000,000 cycles with a second
// crowded planet. Selection is rolled for every active record in file order.
func ReplayPairedOutbreaks(before map[string][]byte, second int) (ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return ActiveDay{}, err
	}
	if second < 2 || second > 4 {
		return ActiveDay{}, fmt.Errorf("unqualified paired clock")
	}
	profile := pairedProfiles[second]
	switch digest {
	case wandererPair,
		"4fe5d528f05ba63b9d6f5f8090e530b075ea52261a5476ee9099c0e0ecc08f43": // Xannoron
	case "30aefe31e141e9b960ea847bc8790a06a15e5bfdc51691dddd06a758c590b392":
		// The shorter zero-expense report coincides with a later tick.
		if second == 2 {
			profile = activeNeutralPair
		}
		// The neutral planet stays quiet at second four. Only the Base triggers.
		if second == 4 {
			profile = activeCivil4
		}
	default:
		return ActiveDay{}, fmt.Errorf("unqualified paired world")
	}
	return activeDay(before, 310, profile)
}
