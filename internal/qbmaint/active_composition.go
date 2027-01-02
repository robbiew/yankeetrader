package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// ActiveResult deliberately exposes individual modeled records, never an
// incomplete world masquerading as a writable DOS save. News and Board are complete for
// the admitted controls. LotteryNews also exposes the award line separately.
type ActiveResult struct {
	BeforeFighters, BeforeLottery, BeforeProduction uint32
	// WorldFields contains modeled four-byte fields at absolute byte offsets.
	WorldFields                              map[int][4]byte
	HQForce, EstateForce                     int
	Players, Board, News, Radio, LotteryNews []byte
	Planet                                   []byte
	Slot, Sector, Winner, Candidate          int
	GroupForce, GroupSector                  int
	Draws                                    int
	FinalState                               uint32
}

type activeStream struct {
	rng   *qbrng.Generator
	draws int
	seeds []ContinuationSeed
}

func (s *activeStream) seed(family int, caller uint16, timer [4]byte) {
	old := s.rng.State()
	s.rng.RandomizeMBF(timer)
	s.seeds = append(s.seeds, ContinuationSeed{ContinuationClock{family, caller, timer}, old, s.rng.State()})
}

func (s *activeStream) next() float32 { s.draws++; return s.rng.Float32() }

func activeMail(to, from int, text string) []byte {
	var row [86]byte
	for i, n := range []int{1, to, from} {
		b := encode(n)
		copy(row[i*4:], b[:])
	}
	copy(row[12:84], fmt.Sprintf("%-72s", text))
	return row[:]
}

func slotName(rec []byte) string { return string(rec[:int(portSingleValue(activeRaw(rec, 85)))]) }

// ReplayShipRoute starts immediately before group 2 scans sector 101.
// State is supplied by the caller, independent of the startup RNG.
func ReplayShipRoute(before []byte, state uint32, movementTimer [4]byte) (ActiveResult, error) {
	if len(before) != WorldRecords*RecordSize || state > 0xffffff || portSingleValue(movementTimer) < 0 || portSingleValue(movementTimer) >= 60 || !shipInputs[fmt.Sprintf("%x", sha256.Sum256(before))] {
		return ActiveResult{}, fmt.Errorf("unknown ship route or state")
	}
	stream := activeStream{rng: qbrng.New(state)}
	result := ActiveResult{WorldFields: make(map[int][4]byte)}
	before = bytes.Clone(before)
	var transferred []int
	var lines []string
	force, _ := integer(activeRaw(before[150*RecordSize:], 81))
	players, err := playerPhases(before, 298, func(p []byte) {
		for _, sector := range []int{101, 1114} {
			if force == 0 {
				break
			}
			force = result.scanShips(before, p, &stream, sector, force, &transferred, &lines)
		}
	})
	if err != nil {
		return ActiveResult{}, err
	}
	result.Players = players
	result.GroupForce = force
	if force > 0 {
		result.GroupSector = 1114
	}

	hq, _ := integer(activeRaw(before[1164*RecordSize:], 81))
	result.HQForce = hq + force
	var merc []string
	if len(transferred) > 1 {
		return ActiveResult{}, fmt.Errorf("multiple isolated transfers")
	}
	if len(transferred) == 1 {
		merc, err = result.moveEstate(before, transferred[0], &stream, movementTimer)
		if err != nil {
			return ActiveResult{}, err
		}
	}
	result.write(before, 53, 105, encode(result.GroupSector))
	result.write(before, 151, 81, [4]byte{0, 0, 128, 0})
	result.write(before, 151, 85, [4]byte{0, 0, 128, 0})
	result.write(before, 1165, 81, encode(result.HQForce))
	result.Draws, result.FinalState = stream.draws, stream.rng.State()
	result.News, result.Board, err = activeReports(players, 100*result.HQForce, "00:00:00", "00:00:00", lines)
	if err != nil {
		return ActiveResult{}, err
	}
	if len(merc) > 0 {
		result.News = append(result.News[:len(result.News)-1], []byte(strings.Join(merc, "\r\n")+"\r\n\x1a")...)
	}
	return result, nil
}

func shipBatch(a, b int) int {
	if min(a, b) < 500 {
		return 1
	}
	if min(a, b) > 5000 {
		return 5000
	}
	return 500
}

// LotterySchedule describes the isolated no-exit HQ worlds. Only the low
// byte survives the opening RANDOMIZE. Clocks are independent source inputs.
type LotterySchedule struct {
	Low                              byte
	Top, First, Remaining, Selection [4]byte
	NewsClock, ScoreClock            string
}

// ReplayPlayerLottery composes the blocked HQ scan, desertion gate, award
// and reports. It never writes a synthetic route into a playable world.
func ReplayPlayerLottery(before []byte, in LotterySchedule) (ActiveResult, error) {
	if len(before) != WorldRecords*RecordSize || !lotteryInputs[fmt.Sprintf("%x", sha256.Sum256(before))] {
		return ActiveResult{}, fmt.Errorf("unknown lottery profile")
	}
	var last float64
	for _, timer := range [][4]byte{in.Top, in.First, in.Remaining, in.Selection} {
		v := portSingleValue(timer)
		if v < last || v >= 86400 {
			return ActiveResult{}, fmt.Errorf("invalid lottery schedule")
		}
		last = v
	}
	players, err := ReplayPlayerRecords(before, 298)
	if err != nil {
		return ActiveResult{}, err
	}
	s := activeStream{rng: qbrng.New(uint32(in.Low))}
	result := ActiveResult{Players: players}
	events, err := result.blockedHQ(before, &s, in, 3)
	if err != nil {
		return ActiveResult{}, err
	}
	result.Draws, result.FinalState = s.draws, s.rng.State()
	result.News, result.Board, err = activeReports(players, 100*result.HQForce, in.NewsClock, in.ScoreClock, events)
	if err != nil {
		return ActiveResult{}, err
	}
	result.News = playerMaintenanceNews(result.News, before, players)
	result.News = append(result.News[:len(result.News)-1], result.LotteryNews...)
	result.News = append(result.News, 26)
	return result, nil
}

var lotteryCallers = [3]uint16{0x53b4, 0x5442, 0x549f}

func (r *ActiveResult) award(w []byte, s *activeStream, timers [3][4]byte) {
	r.BeforeLottery = s.rng.State()
	if s.next() < .5 {
		return
	}
	one := func(i, bound int) int {
		s.seed(1, lotteryCallers[i], timers[i])
		return int(s.next()*float32(bound)) + 1
	}
	player := one(0, 50) + 1
	r.Candidate = player
	alias := slotName(r.Players[(player-2)*RecordSize:])
	if alias == "" {
		return
	}
	slot := one(1, 100)
	rec := w[(4050+slot)*RecordSize : (4051+slot)*RecordSize]
	if rec[88] != 0 {
		return
	}
	sector := one(2, 3000)
	if portSingleValue(activeRaw(w[(50+sector)*RecordSize:], 93)) > 0 {
		return
	}
	r.Winner, r.Slot, r.Sector = player, slot, sector
	r.WorldFields = map[int][4]byte{(50+sector)*RecordSize + 93: encode(slot)}
	r.BeforeProduction = s.rng.State()
	r.Planet = bytes.Clone(rec)
	name := alias + "'s Planet"
	copy(r.Planet, fmt.Sprintf("%-41s", name))
	put := func(o int, b [4]byte) { copy(r.Planet[o:], b[:]) }
	put(85, encode(len(name)))
	put(73, encode(player))
	for i := 0; i < 3; i++ {
		a, b := s.next(), s.next()
		put(45+4*i, portSingleBytes(float32(a*b)*3000))
	}
	for _, o := range []int{57, 61, 65, 69} {
		put(o, [4]byte{0, 0, 0x3b, 0})
	}
	put(125, encode(0))
	put(77, encode(int(s.next()*100)+1))
	put(117, portSingleBytes(s.next()*1000000))
	r.Radio = activeMail(player, -2, fmt.Sprintf("\aYou won a PLANET in the SUPER-LOTTERY! Look in sector %d!\a", sector))
	r.LotteryNews = []byte(fmt.Sprintf(" *** %s won a PLANET in the SUPER LOTTERY!!!!!\a\r\n", alias))
}

func activeReports(p []byte, x int, newsClock, scoreClock string, events []string) ([]byte, []byte, error) {
	in := AuxInputs{NewsDate: "2026-10-25", ScoreDate: "2026-10-25", NewsClock: newsClock, ScoreClock: scoreClock}
	return activeDayReports(p, x, in, events, 0)
}
func activeDayReports(p []byte, x int, in AuxInputs, events []string, regen int) ([]byte, []byte, error) {
	news, board, err := formatRegenerationReports(in, x, [3]bool{}, nil, regen)
	if err != nil {
		return nil, nil, err
	}
	if len(events) > 0 {
		marker := []byte("  -  Mercenary Report:")
		news = bytes.Replace(news, marker, append([]byte(strings.Join(events, "\r\n")+"\r\n"), marker...), 1)
	}
	return news, rankBoard(board, p, x, 0, nil), nil
}

func rankBoard(board, p []byte, x, merc int, teams []byte) []byte {
	type entry struct {
		name               string
		score, ports, team int
	}
	var ranks []entry
	leader := 0
	for len(p) > 0 {
		if p[88] != 0 {
			score, _ := integer(activeRaw(p, 109))
			ports, _ := integer(activeRaw(p, 117))
			team, _ := integer(activeRaw(p, 89))
			ranks = append(ranks, entry{slotName(p), score, ports, team})
			leader = max(leader, score)
		}
		p = p[RecordSize:]
	}
	if teams == nil || leader == 0 {
		leader = max(leader, x, merc)
	}
	sort.SliceStable(ranks, func(i, j int) bool { return ranks[i].score > ranks[j].score })
	comma := func(n int) string {
		v := fmt.Sprint(n)
		for i := len(v) - 3; i > 0; i -= 3 {
			v = v[:i] + "," + v[i:]
		}
		return v
	}
	percent := func(n int) float64 { return 100 * float64(n) / float64(leader) }
	var rows []string
	var teamScores [3]int
	for i, v := range ranks {
		label := "None"
		if v.team > 0 && v.team < len(teamScores) {
			label = fmt.Sprintf("%3d ", v.team)
			teamScores[v.team] += v.score
		}
		rows = append(rows, fmt.Sprintf("%3d  %6.2f%%  %15s   %s%7d    %-30s", i+1, percent(v.score), comma(v.score), label, v.ports, v.name))
	}
	lines := strings.Split(string(board), "\r\n")
	// The nine-digit Mercenary field prints eight significant digits.
	// The percentage still uses the unformatted SINGLE score.
	printedMerc := merc
	if merc >= 100000000 && merc < 1000000000 {
		printedMerc = (merc + 5) / 10 * 10
	}
	mercPercent := fmt.Sprintf("%6.2f", percent(merc))
	if len(mercPercent) > 6 {
		mercPercent = "%" + mercPercent
	}
	lines[len(lines)-3] = fmt.Sprintf("  %15s  %7.2f%%    %15s  %s%%", comma(x), percent(x), comma(printedMerc), mercPercent)
	// Only two team slots are admitted. Their percentages use the leading
	// team total, independently of the player and faction percentages.
	ids := []int{1, 2}
	if teamScores[2] > teamScores[1] {
		ids[0], ids[1] = 2, 1
	}
	var teamRows []string
	for i, id := range ids {
		score := teamScores[id]
		if score == 0 {
			continue
		}
		name := ""
		if teams != nil {
			start := (id - 1) * RecordSize
			name = strings.TrimRight(string(teams[start:start+36]), " ")
		}
		pct := 100 * float64(score) / float64(teamScores[ids[0]])
		teamRows = append(teamRows, fmt.Sprintf("%3d  %6.2f%%  %15s  %4d    %-36s", i+1, pct, comma(score), id, name))
	}
	lines = append(lines[:12:12], append(teamRows, lines[12:]...)...)
	lines = append(lines[:7:7], append(rows, lines[7:]...)...)
	return []byte(strings.Join(lines, "\r\n"))
}

func activeRaw(rec []byte, o int) [4]byte { return [4]byte(rec[o : o+4]) }

func (r *ActiveResult) write(w []byte, record, offset int, b [4]byte) {
	i := (record-1)*RecordSize + offset
	r.WorldFields[i] = b
	copy(w[i:], b[:])
}

// The sole measured personal deployment has an unreachable first target.
// DOS records the failure but deposits at that lower target, where the same
// descending scan reactivates it and crosses HQ.
func (r *ActiveResult) moveEstate(w []byte, origin int, s *activeStream, timer [4]byte) ([]string, error) {
	var graph [3001][6]int
	for sector := 1; sector <= 3000; sector++ {
		for i := range graph[sector] {
			graph[sector][i], _ = integer(activeRaw(w[(50+sector)*RecordSize:], 41+4*i))
		}
	}
	force, _ := integer(activeRaw(w[(50+origin)*RecordSize:], 81))
	s.next()
	s.next() // physical HQ and transferred garrison
	var lines []string
	for pass := 0; pass < 2; pass++ {
		s.next()
		s.rng.RandomizeMBF(timer)
		target := int(s.next()*3000) + 1
		path, ok := mercenaryPath(&graph, origin, target)
		for _, o := range []int{81, 85} {
			r.write(w, 51+origin, o, [4]byte{0, 0, 0x28, 0})
		}
		if pass == 0 && !ok && target < origin {
			lines = append(lines, fmt.Sprintf("*** Error - Sector path not found - from sector %d to sector  %d", origin, target))
			origin = target
			continue
		}
		if pass == 1 && ok && len(path) >= 3 && path[1] == 101 && path[2] == 1114 {
			lines = append(lines, fmt.Sprintf(" *** %d Mercenaries attacking %d fighters beloning to The Xannor!", force, r.HQForce))
			force, r.HQForce = mercenaryCombat(force, r.HQForce, s.next)
			if force == 0 {
				return append(lines, " *** The Mercenaries Lost!"), nil
			}
		}
		break
	}
	return nil, fmt.Errorf("unqualified estate continuation")
}

// scanShips consumes the same arrival stream for isolated and chained controls.
// The ship victory control consumes 49 more draws after slot 2 destroys
// the group. Finish scanning this sector, but never enter the next one.
func (result *ActiveResult) scanShips(before, p []byte, stream *activeStream, sector, force int, transferred *[]int, lines *[]string) int {
	return result.encounterShips(before, p, stream, sector, force, transferred, lines, 0)
}

// In the measured group-20 arrivals, the full sector scan precedes
// combat with the chosen leader. No second detection roll follows it.
func (result *ActiveResult) encounterShips(before, p []byte, stream *activeStream, sector, force int, transferred *[]int, lines *[]string, strikeID int) int {
	for id := 2; id <= 51; id++ {
		rec := p[(id-2)*RecordSize : (id-1)*RecordSize]
		get := func(o int) int { return int(portSingleValue(activeRaw(rec, o))) }
		put := func(o, n int) { b := encode(n); copy(rec[o:], b[:]) }
		if strikeID != 0 {
			if id != strikeID || force == 0 || get(85) == 0 || get(57) != sector {
				continue
			}
		} else {
			roll := stream.next()
			// Later BRUN comparison tracing admits equality on ordinary arrival.
			if force == 0 || get(85) == 0 || get(57) != sector || roll < float32(portSingleValue(activeRaw(rec, 125)))-.33 {
				continue
			}
		}
		if result.BeforeFighters == 0 {
			result.BeforeFighters = stream.rng.State()
		}
		initial, fighters, shields := force, get(61), get(53)
		f, h := fighters, shields
		for force > 0 && f > 0 {
			n := shipBatch(force, f)
			if stream.next() > .5 {
				force -= n
			} else {
				f -= n
			}
		}
		for force > 0 && h > 0 {
			n := shipBatch(force, h)
			if stream.next() >= .5 {
				h -= n
			} else {
				force -= n
			}
		}
		// Cancellation retains the starting mantissa. Initially empty
		// fighter fields take the source negative zero literal.
		if f > 0 {
			put(61, f)
		} else if fighters == 0 {
			copy(rec[61:], []byte{0, 0, 0x80, 0})
		} else {
			rec[64] = 0
		}
		// DOS leaves the old field on complete depletion.
		if h > 0 {
			put(53, h)
		}
		send := func(text string) { result.Radio = append(result.Radio, activeMail(id, -1, text)...) }
		if fighters > f {
			send(fmt.Sprintf("Ha! We kilt %d of yoor fyterz hoo-man slyme!", fighters-f))
		}
		if shields > h {
			send(fmt.Sprintf("Peh! Whee maik yoor wheak sheeldz %d unitz!", h))
		}
		suffix := fmt.Sprintf("(Xannor Lost) - Shields: %d", h)
		if f == 0 && h == 0 {
			put(45, -1)
			put(57, 0)
			put(117, 0)
			if get(89) > 0 {
				team := 51 + get(89)
				for _, o := range []int{109, 113, 117, 121} {
					if activeRaw(before[(team-1)*RecordSize:], o) == encode(id) {
						result.write(before, team, o, [4]byte{0, 0, 128, 0})
					}
				}
				copy(rec[89:], []byte{0, 0, 128, 0})
			}
			for r := 3052; r <= 4051; r++ {
				if activeRaw(before[(r-1)*RecordSize:], 97) == encode(id) {
					result.write(before, r, 97, encode(0))
					result.write(before, r, 89, encode(0))
				}
			}
			for r := 52; r <= 3051; r++ {
				if activeRaw(before[(r-1)*RecordSize:], 85) == encode(id) {
					result.write(before, r, 85, encode(-2))
					result.EstateForce += int(portSingleValue(activeRaw(before[(r-1)*RecordSize:], 81)))
					*transferred = append(*transferred, r-51)
				}
			}

			suffix = "(Player Killed)"
		}
		if get(45) == -1 {
			send("HA! We kilt yoo yoo hoo-man slyme bull!")
		}
		*lines = append(*lines, fmt.Sprintf(" *** %s: lost %d, dstrd %d %s", slotName(rec), initial-force, fighters-f, suffix))
	}
	return force
}

func (result *ActiveResult) blockedHQ(before []byte, s *activeStream, in LotterySchedule, firstRemaining int) ([]string, error) {
	hq := before[1164*RecordSize:]
	for o := 41; o <= 61; o += 4 {
		if hq[o+3] != 0 {
			return nil, fmt.Errorf("HQ has an exit")
		}
	}
	initial, _ := integer(activeRaw(hq, 81))
	result.HQForce = initial
	pick := func(caller uint16, timer [4]byte, bound int) int {
		s.seed(1, caller, timer)
		return int(s.next()*float32(bound)) + 1
	}
	top := 7 + pick(0x26a8, in.Top, 2993)
	var events []string
	for group := 2; group <= 20; group++ {
		timer := in.Remaining
		if group < firstRemaining {
			timer = in.First
		}
		// Allocation takes four draws. Failed routes leave all physical force
		// at HQ, but consume both choices and the complete player scan.
		s.seed(2, 0x31a3, timer)
		for range 4 {
			s.next()
		}
		target := pick(0x320a, timer, 3000)
		candidate := pick(0x3284, timer, 3000)
		if target == 1114 {
			return nil, fmt.Errorf("unqualified retarget")
		}
		sector := before[(50+candidate)*RecordSize:]
		if portSingleValue(activeRaw(sector, 93)) > 1 {
			return nil, fmt.Errorf("occupied candidate")
		}
		for id := 2; id <= 51; id++ {
			rec := result.Players[(id-2)*RecordSize:]
			roll := s.next()
			if rec[88] != 0 && portSingleValue(activeRaw(rec, 57)) == float64(candidate) && roll > float32(portSingleValue(activeRaw(rec, 125))) {
				return nil, fmt.Errorf("active pursuit")
			}
		}
		if group == 20 {
			target = top
		}
		events = append(events, fmt.Sprintf("*** Error - Sector path not found - from sector 1114 to sector  %d", target))
	}
	s.next() // the single physical HQ desertion gate
	result.award(before, s, [3][4]byte{in.Selection, in.Selection, in.Selection})
	return events, nil
}

func playerMaintenanceNews(news, before, players []byte) []byte {
	var lines []string
	for i := 0; i < 50; i++ {
		old := before[(i+1)*RecordSize:]
		if old[88] != 0 && players[i*RecordSize+88] == 0 {
			lines = append(lines, fmt.Sprintf(" *** %s deleted from game", slotName(old)))
		} else if cloakExpired(old, players[i*RecordSize:]) {
			lines = append(lines, fmt.Sprintf(" *** Cloaking Device Energy Expired for %s!", slotName(old)))
		}
	}
	if len(lines) > 0 {
		news = bytes.Replace(news, []byte("\r\n"), []byte("\r\n"+strings.Join(lines, "\r\n")+"\r\n"), 1)
	}
	return news
}
