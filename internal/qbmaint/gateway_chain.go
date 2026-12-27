package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// GatewayDay owns all six files. Draws and FinalState belong to this DOS invocation.
type GatewayDay struct {
	Day, Draws       int
	FinalState       uint32
	LotteryCandidate int // selected player record, zero when the draw skips selection
	Files            map[string][]byte
}

type gatewayScenario struct {
	family                                string
	stock                                 float32
	mines, guard, owner, governor, attack int
	second                                int
}

// The controls declare these edits, never child outcomes or combat rolls.
// The original parent has 97,337 Mercenaries at sector 2368.
var gatewayCases = map[string]gatewayScenario{
	"empty":                     {family: "gateway"},
	"pickup":                    {family: "gateway", stock: 37.0},
	"mine-pickup":               {family: "gateway", stock: 37.0, mines: 1},
	"guarded-pickup":            {family: "gateway", stock: 37.0, guard: 37, owner: -1},
	"mine-guarded":              {family: "gateway", stock: 37.0, mines: 1, guard: 37, owner: -1},
	"fatal-before-pickup":       {family: "gateway", stock: 37.0, mines: 3, attack: 1},
	"quarter":                   {family: "stock", stock: 0.25},
	"half":                      {family: "stock", stock: 0.5},
	"three-quarter":             {family: "stock", stock: 0.75},
	"odd-half":                  {family: "stock", stock: 1.5},
	"even-half":                 {family: "stock", stock: 2.5},
	"large-below":               {family: "stock", stock: 189528.484375},
	"large-half":                {family: "stock", stock: 189528.5},
	"large-above":               {family: "stock", stock: 189528.515625},
	"large-odd-half":            {family: "stock", stock: 189529.5},
	"below-one":                 {family: "stock", stock: 0.9999999403953552},
	"above-one":                 {family: "stock", stock: 1.0000001192092896},
	"signed-boundary-half":      {family: "stock", stock: 32767.5},
	"one-versus-37-whole":       {family: "defender_stock", stock: 37.0, guard: 37, owner: -1, attack: 1, second: 2},
	"one-versus-37-empty":       {family: "defender_stock", guard: 37, owner: -1, attack: 1, second: 2},
	"37-versus-1000-whole":      {family: "defender_stock", stock: 37.0, guard: 1000, owner: -1, attack: 37, second: 2},
	"balanced-37-whole":         {family: "defender_stock", stock: 37.0, guard: 37, owner: -1, attack: 37, second: 2},
	"friendly-one-empty":        {family: "friendly_stock", guard: 1, owner: -2},
	"friendly-empty":            {family: "friendly_stock", guard: 37, owner: -2},
	"friendly-half":             {family: "friendly_stock", stock: 0.5, guard: 37, owner: -2},
	"friendly-whole":            {family: "friendly_stock", stock: 37.0, guard: 37, owner: -2},
	"friendly-odd-half":         {family: "friendly_stock", stock: 1.5, guard: 37, owner: -2},
	"friendly-large":            {family: "friendly_stock", stock: 189528.5, guard: 37, owner: -2},
	"friendly-owned-whole":      {family: "friendly_stock", stock: 37.0, guard: 37, owner: -2, governor: -2},
	"friendly-large-force":      {family: "friendly_stock", stock: 37.0, guard: 97337, owner: -2},
	"second-two-whole":          {family: "departed_stock", stock: 37.0, guard: 37, owner: -2, second: 2},
	"second-four-whole":         {family: "departed_stock", stock: 37.0, guard: 37, owner: -2, second: 4},
	"second-six-whole":          {family: "departed_stock", stock: 37.0, guard: 37, owner: -2, second: 6},
	"second-eight-whole":        {family: "departed_stock", stock: 37.0, guard: 37, owner: -2, second: 8},
	"second-two-half":           {family: "departed_stock", stock: 0.5, guard: 37, owner: -2, second: 2},
	"second-four-owned":         {family: "departed_stock", stock: 37.0, guard: 37, owner: -2, governor: -2, second: 4},
	"second-four-empty":         {family: "departed_stock", guard: 37, owner: -2, second: 4},
	"second-four-half":          {family: "departed_stock", stock: 0.5, guard: 37, owner: -2, second: 4},
	"neutral-one-empty":         {family: "neutral_owner_stock", guard: 1, second: 2},
	"neutral-whole":             {family: "neutral_owner_stock", stock: 37.0, guard: 37, second: 2},
	"neutral-half":              {family: "neutral_owner_stock", stock: 0.5, guard: 37, second: 2},
	"neutral-mine-whole":        {family: "neutral_owner_stock", stock: 37.0, mines: 1, guard: 37, second: 2},
	"friendly-mine-second-two":  {family: "neutral_owner_stock", stock: 37.0, mines: 1, guard: 37, owner: -2, second: 2},
	"friendly-mine-second-four": {family: "neutral_owner_stock", stock: 37.0, mines: 1, guard: 37, owner: -2, second: 4},
}

// GatewayDays returns zero for an unknown scenario.
func GatewayDays(name string) int {
	c, ok := gatewayCases[name]
	if !ok {
		return 0
	}
	if c.family == "gateway" || c.family == "defender_stock" {
		return 5
	}
	return 4
}

// Apply only the declared research edits to a copy of the computed day 308.
func (c gatewayScenario) install(parent map[string][]byte) (map[string][]byte, error) {
	files := maps.Clone(parent)
	w := bytes.Clone(parent["YTDATA.DAT"])
	files["YTDATA.DAT"] = w
	get := func(r, o int) float64 { a := (r-1)*RecordSize + o; return portSingleValue([4]byte(w[a : a+4])) }
	if get(1, 81) != 308 || get(2419, 81) != 97337 || get(2419, 85) != -2 || get(4054, 85) != 0 {
		return nil, fmt.Errorf("gateway parent deployment")
	}
	for _, o := range []int{81, 85, 93, 129} {
		if get(3051, o) != 0 {
			return nil, fmt.Errorf("occupied gateway")
		}
	}
	put := func(r, o, n int) { a := (r-1)*RecordSize + o; v := encode(n); copy(w[a:], v[:]) }
	for o := 41; o <= 61; o += 4 {
		put(2419, o, 3000)
	}
	put(3047, 45, 2368)
	put(3049, 49, 2368)
	put(3050, 53, 2368)
	planet := w[4053*RecordSize : 4054*RecordSize]
	clear(planet)
	copy(planet, fmt.Sprintf("%-41s", "Gateway Cache"))
	put(4054, 41, 308)
	put(4054, 77, 500000)
	put(4054, 85, 13)
	stock := portSingleBytes(c.stock)
	copy(planet[129:], stock[:])
	put(3051, 81, c.guard)
	put(4054, 73, c.governor)
	put(3051, 85, c.owner)
	put(3051, 93, 3)
	put(3051, 129, c.mines)
	if c.attack != 0 {
		put(2419, 81, c.attack)
	}
	return files, nil
}

// ReplayGatewayChain accepts only the pinned original files and source clocks.
// Child worlds and RNG endpoints are never supplied by the caller.
func ReplayGatewayChain(before map[string][]byte, name string, days []EvolvedOccupiedDayInputs) ([]GatewayDay, error) {
	c, ok := gatewayCases[name]
	if !ok || len(days) != GatewayDays(name) || fmt.Sprintf("%x", sha256.Sum256(before["YTDATA.DAT"])) != "0e5d8934af1be3debc72708ecdd3e2825a2c4000398253fc8b793340907669a6" {
		return nil, fmt.Errorf("gateway scenario, original or duration")
	}
	prefix, err := ReplayEvolvedOccupiedChain(before, days[:3])
	if err != nil {
		return nil, err
	}
	result := occupiedRows(prefix)
	files, err := c.install(prefix[2].Files)
	if err != nil {
		return nil, err
	}
	for i, d := range days[3:] {
		if d.Day != 309+i || d.Creation != nil || len(d.TailHelpers) > 256 {
			return nil, fmt.Errorf("gateway day or clocks")
		}
		row, err := c.advance(files, d)
		if err != nil {
			return nil, fmt.Errorf("gateway day %d: %w", d.Day, err)
		}
		result = append(result, row)
		files = row.Files
	}
	return result, nil
}

func (c gatewayScenario) advance(before map[string][]byte, d EvolvedOccupiedDayInputs) (GatewayDay, error) {
	var zero GatewayDay
	for _, day := range d.Ports.Days {
		if day != d.Day {
			return zero, fmt.Errorf("port day mismatch")
		}
	}
	date := fmt.Sprintf("2026-11-%02d", d.Day-304)
	news := fmt.Sprintf("00:00:%02d", c.second)
	score := news
	if c.family == "friendly_stock" || (c.family == "gateway" && c.guard > 0 && d.Day == 309) {
		score = "00:00:01"
	}
	if d.Reports.NewsDate != date || d.Reports.ScoreDate != date || d.Reports.NewsClock != news || d.Reports.ScoreClock != score {
		return zero, fmt.Errorf("publication clocks")
	}
	world := bytes.Clone(before["YTDATA.DAT"])
	block, _, err := ReplaySurvivorPorts(world, d.Ports)
	if err != nil {
		return zero, err
	}
	copy(world[PortStart:], block)
	var profile *gatewayScenario
	if c.family != "gateway" {
		profile = &c
	}
	world, p, err := replayOccupiedChildPlanets(world, EvolvedPlanetInputs{State: d.InitialState, Clocks: d.Planets}, gatewayChild, profile)
	if err != nil {
		return zero, err
	}
	world, m, err := replayOccupiedHomeMobile(world, ContinuationInputs{State: p.FinalState, Helpers: d.HomeHelpers}, gatewayChild, profile)
	if err != nil {
		return zero, err
	}
	h := d.TailHelpers
	var lottery []ContinuationClock
	if n := len(h); n > 0 && h[n-1].Caller == 0x53b4 {
		lottery = h[n-1:]
		h = h[:n-1]
	}
	in := EvolvedTailInputs{State: m.FinalState, Helpers: h}
	world, s, err := c.mercenary(world, in)
	if err != nil {
		return zero, err
	}
	state, draws, candidate, err := gatewayLottery(s.FinalState, lottery)
	if err != nil {
		return zero, err
	}
	world, err = ReplayInactiveRanks(world, d.Day)
	if err != nil {
		return zero, err
	}
	files, err := gatewayReports(before, world, d.Reports, m, s)
	if err != nil {
		return zero, err
	}
	files["YTDATA.DAT"] = world
	return GatewayDay{Day: d.Day, Draws: p.Draws + m.Draws + s.Draws + draws, FinalState: state, Files: files, LotteryCandidate: candidate}, nil
}

// The inactive player scan has already rejected every named candidate.
func gatewayLottery(state uint32, h []ContinuationClock) (uint32, int, int, error) {
	rng := qbrng.New(state)
	if rng.Float32() < .5 {
		if len(h) != 0 {
			return 0, 0, 0, fmt.Errorf("unused lottery clock")
		}
		return rng.State(), 1, 0, nil
	}
	if len(h) != 1 || h[0].Family != 1 || h[0].Caller != 0x53b4 || portSingleValue(h[0].Timer) < 0 || portSingleValue(h[0].Timer) >= 60 {
		return 0, 0, 0, fmt.Errorf("lottery clock")
	}
	rng.RandomizeMBF(h[0].Timer)
	candidate := int(float32(rng.Float32()*50)) + 2
	return rng.State(), 2, candidate, nil
}

// Report only computed movement, casualties and stock transfers.
type gatewayLedger struct {
	GatewayMercenaryStats
	captured    bool
	transferred int
	defeat      *MercenaryDefenseStats
	hiring      *hiringLedger
}

func (c gatewayScenario) mercenary(w []byte, in EvolvedTailInputs) ([]byte, gatewayLedger, error) {
	var s gatewayLedger
	var err error
	switch c.family {
	case "stock":
		var a ClearGatewayStockStats
		w, a, err = ReplayClearGatewayStockMercenary(w, in)
		s.Draws, s.FinalState, s.Pickup, s.FinalForce, s.captured = a.Draws, a.FinalState, &a.Pickup, a.Pickup.Force, true
	case "defender_stock":
		var a DefenderStockStats
		w, a, err = ReplayDefenderStockMercenary(w, in)
		s.Draws, s.FinalState, s.defeat = a.Draws, a.FinalState, a.Battle
		if a.Battle != nil {
			s.Losses = a.Battle.Losses
		}
	case "friendly_stock":
		var a FriendlyStockStats
		w, a, err = ReplayFriendlyStockMercenary(w, in)
		s.Draws, s.FinalState, s.Pickup, s.FinalForce = a.Draws, a.FinalState, &a.Pickup, a.Pickup.Force
	case "departed_stock":
		var a DepartedStockStats
		w, a, err = ReplayDepartedStockMercenary(w, in)
		s.Draws, s.FinalState, s.Pickup, s.FinalForce, s.captured = a.Draws, a.FinalState, &a.Pickup, a.PhysicalForce, a.Captured
	case "neutral_owner_stock":
		var a NeutralOwnerStockStats
		w, a, err = ReplayNeutralOwnerStockMercenary(w, in)
		s.Draws, s.FinalState, s.Pickup, s.FinalForce, s.captured = a.Draws, a.FinalState, &a.Pickup, a.PhysicalForce, a.Captured
		s.transferred, s.Losses = a.NeutralTransferred, a.Losses
		if a.Mine != nil {
			s.Mines = []GatewayMineStats{*a.Mine}
		}
	case "gateway":
		if c.guard != 0 {
			w, s.GatewayMercenaryStats, err = ReplayGatewayVictoryMercenary(w, in)
		} else {
			w, s.GatewayMercenaryStats, err = ReplayUnguardedGatewayMercenary(w, in)
			s.captured = s.Pickup != nil
		}
	default:
		err = fmt.Errorf("unknown gateway family")
	}
	return w, s, err
}

func occupiedRows(prefix []EvolvedOccupiedDayResult) []GatewayDay {
	var result []GatewayDay
	for _, r := range prefix {
		final, draws := r.Tail.FinalState, r.Ports.RNGDraws+r.Planets.Draws+r.Mobile.Draws+r.Tail.Draws
		if v := r.Initial; v != nil {
			final = v.Tail.FinalState
			draws = v.Planets.Draws + v.Routing.Draws + v.Tail.Draws
		}
		candidate := r.Tail.Candidate
		if r.Initial != nil {
			candidate = r.Initial.Tail.Candidate
		}
		result = append(result, GatewayDay{Day: r.Day, Draws: draws, FinalState: final, Files: r.Files, LotteryCandidate: candidate})
	}
	return result
}
