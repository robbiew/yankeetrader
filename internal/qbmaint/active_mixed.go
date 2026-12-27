package qbmaint

type timerTick struct {
	first   int // one-based physical update or family-local helper ordinal
	seconds float32
}

type timerSeries []timerTick

func (ticks timerSeries) at(ordinal int, initial float32) float32 {
	for _, tick := range ticks {
		if tick.first > ordinal {
			break
		}
		initial = tick.seconds
	}
	return initial
}

// Mixed profiles specify when each helper family's timer advances. Routing
// determines the number and order of calls, including all candidate retries.
// Explicit series take precedence over single-transition schedules.
type mixedTiming struct {
	// The clock carries across all port slots and then occupied planets only.
	economyTicks          timerSeries
	helperTicks           [2]timerSeries
	scoreDelay            int
	firstLate, secondLate int
	moves                 int
	mineAfter             int
	second                int
	selection, award      bool
	timedTail             bool
}

type mixedDay struct {
	profile activeProfile
	day     int
}

// The third and fourth planet transitions share one helper schedule
// at 373000 and 375000 cycles. The 374500 control repeats the latter.
// A matching planet timestamp alone cannot select the helper schedule.
func scanTiming(first int) mixedTiming {
	return mixedTiming{second: 3, moves: 4, selection: true, economyTicks: timerSeries{{PortCount + first, 3.02}}, helperTicks: [2]timerSeries{
		{{1, 3.02}, {15, 3.07}, {41, 3.13}, {44, 3.18}},
		{{1, 3.02}, {3, 3.07}},
	}}
}

var mixedSchedules = map[mixedDay]mixedTiming{
	{activeHuntSix, 310}:       {second: 6, firstLate: 38, moves: 1},
	{activeHuntQuiet, 310}:     {firstLate: 38, moves: 1},
	{activeHuntThree, 310}:     {second: 3, firstLate: 40, moves: 4},
	{activeFallbackThree, 310}: {second: 3, firstLate: 41, moves: 1},
	{activeHuntFour, 310}:      {second: 4, firstLate: 32, moves: 3},
	{activeFallbackFour, 310}:  {second: 4, firstLate: 33, moves: 2, selection: true},
	{activeMineReturn, 310}:    {firstLate: 39, moves: 1, selection: true},
	{activeFleet18, 310}:       {firstLate: 38, secondLate: 2, moves: 5, selection: true, mineAfter: 4},
	{activeFleet19, 310}:       {firstLate: 38, secondLate: 1, moves: 4, selection: true},
	{activeCivilPlague, 312}:   {firstLate: 31, secondLate: 3, moves: 1, selection: true},
	{activePlagueCivil, 312}:   {firstLate: 41, moves: 2},
	{activePair2, 312}:         {firstLate: 39, moves: 5},
	{activePair3, 312}:         {firstLate: 41, moves: 5},
	{activePair4, 312}:         {firstLate: 41, moves: 4},
	{activeProtected, 310}:     {firstLate: 39, moves: 1},
	{activeHunt, 310}:          {firstLate: 38, moves: 3},
	{activePair2, 311}:         {firstLate: 23, secondLate: 11, moves: 6, selection: true},
	{activePair3, 311}:         {firstLate: 37, moves: 3},
	{activeCivilPlague, 311}:   {firstLate: 41, moves: 4, selection: true, award: true},
	{activePlagueCivil, 311}:   {firstLate: 37, secondLate: 11, moves: 3, selection: true},
	{activeLeader854, 310}:     {firstLate: 28, moves: 4},
	{activeCivilPlague, 310}:   {second: 4, firstLate: 29, secondLate: 10, moves: 3},
	{activePlagueCivil, 310}:   {second: 3, firstLate: 35, secondLate: 12, moves: 4},
	{activeLeader2321, 310}:    {firstLate: 19, timedTail: true, moves: 1, selection: true},
	{activePair4, 311}:         {firstLate: 33, secondLate: 1, moves: 3},
	{activeNeutralPair, 310}:   {firstLate: 27, secondLate: 9, moves: 4},
	{activePair2, 310}:         {firstLate: 25, secondLate: 8, moves: 4},
	{activePair3, 310}:         {second: 3, firstLate: 41, moves: 5},
	{activePair4, 310}:         {second: 4, firstLate: 37, secondLate: 13, moves: 3, selection: true},
	{activeScan370, 311}:       {firstLate: 39, moves: 4},
	{activeScan373, 311}:       {firstLate: 39, moves: 4},
	{activeScan375, 311}:       {firstLate: 39, moves: 4},
	{activeScan380, 311}:       {firstLate: 35, moves: 6},
	{activeSlow200, 311}:       {firstLate: 41, moves: 3, selection: true},
	{activeSlow400, 311}:       {firstLate: 35, moves: 2},
	{activeSlow100, 311}:       {firstLate: 41, moves: 4, selection: true},
	{activeCivil2, 311}:        {firstLate: 31, moves: 1, selection: true},
	{activeCivil4, 311}:        {firstLate: 36, secondLate: 14, moves: 4, selection: true},
	{activeCivil3, 311}:        {firstLate: 42, moves: 7},
	{activeScan370, 310}: {second: 3, moves: 4, selection: true, economyTicks: timerSeries{{PortCount + 2, 3.02}}, helperTicks: [2]timerSeries{
		{{1, 3.02}, {15, 3.07}, {39, 3.13}, {44, 3.18}},
		{{1, 3.02}, {3, 3.07}, {14, 3.13}},
	}},
	{activeScan373, 310}: scanTiming(3),
	{activeScan375, 310}: scanTiming(4),
	{activeScan380, 310}: {second: 3, moves: 5, selection: true, economyTicks: timerSeries{{PortCount + 4, 3.02}}, helperTicks: [2]timerSeries{
		{{1, 3.02}, {17, 3.07}, {37, 3.13}, {42, 3.18}},
		{{1, 3.02}, {4, 3.07}, {13, 3.13}},
	}},
	{activeSlow400, 310}: {second: 3, moves: 3, helperTicks: [2]timerSeries{
		{{1, 3.02}, {17, 3.07}, {39, 3.13}, {43, 3.18}},
		{{1, 3.02}, {4, 3.07}, {14, 3.13}},
	}},
	{activeSlow200, 310}: {second: 3, moves: 4, economyTicks: timerSeries{{543, 3.02}}, helperTicks: [2]timerSeries{
		{{1, 3.02}, {5, 3.07}, {9, 3.13}, {19, 3.18}, {29, 3.24}, {33, 3.29}, {41, 3.35}, {43, 3.40}},
		{{1, 3.02}, {2, 3.13}, {5, 3.18}, {10, 3.24}, {11, 3.29}},
	}},
	{activeSlow100, 310}: {second: 3, moves: 3, selection: true, scoreDelay: 1, economyTicks: timerSeries{{265, 3.02}, {600, 3.07}, {935, 3.13}}, helperTicks: [2]timerSeries{
		{{1, 3.13}, {5, 3.24}, {11, 3.29}, {13, 3.35}, {19, 3.40}, {23, 3.46}, {25, 3.51}, {33, 3.57}, {41, 3.68}, {42, 3.73}, {43, 3.78}},
		{{1, 3.13}, {2, 3.35}, {5, 3.40}, {7, 3.46}, {8, 3.51}, {11, 3.57}},
	}},
	{activeCivil2, 310}:        {firstLate: 41, moves: 2, selection: true, award: true},
	{activeCivil3, 310}:        {second: 3, firstLate: 41, moves: 8, selection: true, award: true},
	{activeCivil4, 310}:        {second: 4, firstLate: 27, secondLate: 9, moves: 2},
	{activeRaid97337, 309}:     {firstLate: 20, secondLate: 2, moves: 4},
	{activeRaid900, 309}:       {firstLate: 20, secondLate: 2, moves: 4, selection: true},
	{activeLateDestroyed, 310}: {second: 3, firstLate: 41, moves: 5},
	{activeLateSurvivor, 310}:  {second: 3, firstLate: 39, secondLate: 14, moves: 3, selection: true},
	{activeP501, 309}:          {firstLate: 101, secondLate: 3, moves: 2},
	{activeP2, 309}:            {firstLate: 223, moves: 4},
	{activeRaid5, 309}:         {firstLate: 20, secondLate: 2, moves: 2, selection: true},
	{activeRaid351, 309}:       {firstLate: 20, secondLate: 2, moves: 4, selection: true},
	{activeP2, 310}:            {firstLate: 37, secondLate: 6, moves: 2},
	{activeS2, 310}:            {firstLate: 37, secondLate: 6, moves: 2},
	{activeP501, 310}:          {firstLate: 42, moves: 5},
	{activeS501, 310}:          {firstLate: 42, moves: 5},
	{activeC501, 310}:          {firstLate: 42, moves: 5},
	{activeC501, 309}:          {firstLate: 101, secondLate: 3, moves: 2},
	{activeS2, 309}:            {firstLate: 223, moves: 4},
	{activeS501, 309}:          {firstLate: 101, secondLate: 3, moves: 2},
	{activeM2364, 309}:         {firstLate: 20, secondLate: 2, moves: 2},
	{activeM2364, 310}:         {firstLate: 29, moves: 1, selection: true, award: true},
	{activeSecond1, 309}:       {firstLate: 109, secondLate: 2, moves: 6},
	{activeSecond5000, 309}:    {firstLate: 31, moves: 4, selection: true},
	{activeHold100, 310}:       {firstLate: 32, secondLate: 1, moves: 5},
	{activeBase200, 310}:       {firstLate: 29, secondLate: 13, moves: 3},
	{activeFallen, 310}:        {firstLate: 29, secondLate: 13, moves: 3},
	{activeMix100, 310}:        {firstLate: 36, secondLate: 7, moves: 5, selection: true},
	{activeFallen, 309}:        {firstLate: 20, secondLate: 2, moves: 3},
	{activeGuard1, 309}:        {firstLate: 20, secondLate: 2, moves: 3},
	{activeGuard5, 309}:        {firstLate: 146, secondLate: 2, moves: 3},
	{activeGuard100, 309}:      {firstLate: 285, moves: 2, selection: true},
	{activeBase5, 309}:         {firstLate: 20, secondLate: 2, moves: 4},
	{activeBase200, 309}:       {firstLate: 20, secondLate: 2, moves: 3},
	{activeDesert, 309}:        {firstLate: 39, moves: 7},
	{activeHold100, 309}:       {firstLate: 39, moves: 6, selection: true},
	{activeMix100, 309}:        {firstLate: 33, moves: 4, selection: true},
	{activeMix5, 309}:          {firstLate: 35, moves: 4, mineAfter: 2},
}

func (t mixedTiming) timer(family, ordinal int) [4]byte {
	tick := t.firstLate
	if family == 2 {
		tick = t.secondLate
	}
	early, late := t.seconds()
	if len(t.helperTicks[family-1]) > 0 {
		return portSingleBytes(t.helperTicks[family-1].at(ordinal, early))
	}
	if tick != 0 && ordinal >= tick {
		return portSingleBytes(late)
	}
	return portSingleBytes(early)
}
func (t mixedTiming) startSecond() int {
	if t.second == 0 {
		return 2
	}
	return t.second
}
func (t mixedTiming) seconds() (float32, float32) {
	switch t.startSecond() {
	case 6:
		return 5.98, 6.04
	case 4:
		return 3.95, 4.00
	case 3:
		return 2.96, 3.02
	}
	return 1.97, 2.03
}
func (t mixedTiming) tail(day int, seeds []ContinuationSeed) []ContinuationClock {
	var clocks []ContinuationClock
	_, seconds := t.seconds()
	late := portSingleBytes(seconds)
	if day == 309 {
		clocks = append(clocks, ContinuationClock{1, 0x4546, late})
	}
	for i := 1; i <= t.moves; i++ {
		clocks = append(clocks, ContinuationClock{1, 0x48cf, late})
		if i == t.mineAfter {
			clocks = append(clocks, ContinuationClock{2, 0x4aa4, late})
		}
	}
	if t.selection {
		clocks = append(clocks, ContinuationClock{1, 0x53b4, late})
	}
	if t.award {
		for _, caller := range lotteryCallers[1:] {
			clocks = append(clocks, ContinuationClock{1, caller, late})
		}
	}
	// Continue each counter across the mobile and hiring phases.
	// Earlier single-tick profiles specify a uniformly late tail.
	// Days 311 and 312 can advance partway through Mercenary movement.
	if len(t.helperTicks[0]) > 0 || day >= 311 || t.timedTail {
		var calls [3]int
		for _, seed := range seeds {
			calls[seed.Clock.Family]++
		}
		for i, c := range clocks {
			calls[c.Family]++
			clocks[i].Timer = t.timer(c.Family, calls[c.Family])
		}
	}
	return clocks
}
