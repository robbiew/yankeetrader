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

// November deletion profiles use a per-run cycle budget. Other mixed
// profiles specify when each helper family's timer advances. Routing
// determines the number and order of calls, including all candidate retries.
// Explicit series take precedence over single-transition schedules.
type mixedTiming struct {
	hireControl bool
	forecast    bool
	budget      *deletionClock
	midnight    *midnightTiming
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
	{activeDelete, 310}:         {forecast: true, moves: 3},
	{activeDeferredDelete, 312}: {forecast: true, moves: 4, mineAfter: 4, selection: true},
	{activeHireControl, 309}:    {forecast: true, hireControl: true},
	{activeDeleteAward, 309}:    {forecast: true, moves: 3, selection: true, award: true},
	{activeDeleteAward, 310}:    {forecast: true, moves: 4, selection: true},

	{activeDeleteFleet, 309}:    {forecast: true, moves: 2},
	{activeDeleteFleet, 310}:    {forecast: true, moves: 3, mineAfter: 3, selection: true},
	{activeDeferredDelete, 310}: {forecast: true, moves: 3},
	{activeDeferredDelete, 311}: {forecast: true, moves: 2},
	{activeDeletePair, 309}:     {forecast: true, moves: 3},
	{activeDeletePair, 310}:     {forecast: true, moves: 3},

	{activeDelete, 311}:        {forecast: true, moves: 2},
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
	{activeCross14, 310}: {midnight: crossing(866, 866, "00:00:08"), moves: 5,
		economyTicks: timerSeries{{24, 86398.86}, {71, 86398.91}, {118, 86398.97}, {165, 86399.02}, {212, 86399.08},
			{257, 86399.13}, {304, 86399.19}, {351, 86399.24}, {399, 86399.30}, {446, 86399.35},
			{491, 86399.41}, {538, 86399.46}, {585, 86399.52}, {632, 86399.57}, {679, 86399.63},
			{724, 86399.68}, {772, 86399.74}, {819, 86399.79}, {866, 0.00}, {914, 0.05},
			{960, 0.10}, {1002, 0.16}},
		helperTicks: [2]timerSeries{{{1, 0.21}, {5, 0.60}, {7, 0.76}, {9, 1.04}, {11, 1.37},
			{13, 1.70}, {15, 1.86}, {17, 2.14}, {19, 2.47}, {21, 2.63},
			{23, 2.96}, {25, 3.24}, {27, 3.57}, {29, 3.89}, {31, 4.22},
			{33, 4.44}, {35, 4.77}, {37, 5.10}, {39, 5.43}, {41, 6.20},
			{42, 6.31}, {43, 6.48}, {44, 6.70}, {45, 6.86}}, {{1, 0.21}, {2, 1.70}, {3, 1.86}, {4, 2.14}, {5, 2.47},
			{6, 2.63}, {7, 2.96}, {8, 3.24}, {9, 3.57}, {10, 3.89},
			{11, 4.44}, {12, 4.77}, {13, 5.10}, {14, 5.43}}}},
	{activeCross1475, 310}: {midnight: crossing(915, 916, "00:00:08"), moves: 4,
		economyTicks: timerSeries{{26, 86398.86}, {75, 86398.91}, {125, 86398.97}, {175, 86399.02}, {225, 86399.08},
			{272, 86399.13}, {322, 86399.19}, {372, 86399.24}, {422, 86399.30}, {470, 86399.35},
			{519, 86399.41}, {569, 86399.46}, {618, 86399.52}, {668, 86399.57}, {716, 86399.63},
			{766, 86399.68}, {816, 86399.74}, {866, 86399.79}, {915, 0.00}, {964, 0.05},
			{1004, 0.10}},
		helperTicks: [2]timerSeries{{{1, 0.16}, {5, 0.71}, {7, 1.04}, {9, 1.15}, {11, 1.42},
			{13, 1.70}, {15, 2.03}, {17, 2.36}, {19, 2.69}, {21, 3.02},
			{23, 3.35}, {25, 3.68}, {27, 4.00}, {29, 4.33}, {31, 4.66},
			{33, 4.77}, {35, 5.10}, {37, 5.49}, {39, 5.82}, {41, 6.53},
			{42, 6.70}, {43, 7.03}, {44, 7.36}}, {{1, 0.16}, {2, 1.70}, {3, 2.03}, {4, 2.36}, {5, 2.69},
			{6, 3.02}, {7, 3.35}, {8, 3.68}, {9, 4.00}, {10, 4.33},
			{11, 4.77}, {12, 5.10}, {13, 5.49}, {14, 5.82}}}},
	{activeCross161, 310}: {midnight: crossing(1002, 1002, "00:00:05"), moves: 4,
		economyTicks: timerSeries{{29, 86398.86}, {84, 86398.91}, {139, 86398.97}, {194, 86399.02}, {247, 86399.08},
			{302, 86399.13}, {357, 86399.19}, {412, 86399.24}, {466, 86399.30}, {519, 86399.35},
			{573, 86399.41}, {628, 86399.46}, {683, 86399.52}, {735, 86399.57}, {790, 86399.63},
			{845, 86399.68}, {900, 86399.74}, {952, 86399.79}, {1002, 0.00}},
		helperTicks: [2]timerSeries{{{1, 0.05}, {5, 0.49}, {7, 0.60}, {11, 0.87}, {13, 1.15},
			{15, 1.20}, {19, 1.53}, {21, 1.70}, {23, 1.86}, {25, 2.14},
			{27, 2.19}, {29, 2.25}, {31, 2.52}, {33, 2.63}, {35, 2.91},
			{37, 3.18}, {39, 3.46}, {41, 4.17}, {42, 4.28}, {43, 4.50},
			{44, 4.77}}, {{1, 0.05}, {2, 1.15}, {3, 1.20}, {5, 1.53}, {6, 1.70},
			{7, 1.86}, {8, 2.14}, {9, 2.19}, {10, 2.25}, {11, 2.63},
			{12, 2.91}, {13, 3.18}, {14, 3.46}}}},
	{activeMid100, 310}: {midnight: midnightReports(310, "2026-11-06", "24:00:00"), moves: 2, selection: true, economyTicks: timerSeries{{263, 86398.86}, {597, 86398.91}, {931, 86398.97}}, helperTicks: [2]timerSeries{
		{{1, 86398.97}, {5, 86399.02}, {9, 86399.08}, {13, 86399.13}, {15, 86399.19}, {19, 86399.24}, {23, 86399.30}, {27, 86399.35}, {35, 86399.41}, {37, 86399.46}, {41, 86399.57}, {42, 86399.63}, {43, 86399.68}},
		{{1, 86398.97}, {2, 86399.13}, {3, 86399.19}, {5, 86399.24}, {7, 86399.30}, {9, 86399.35}, {12, 86399.41}, {13, 86399.46}},
	}},
	{activeMid80, 310}: {midnight: midnightReports(311, "2026-11-07", "00:00:00"), moves: 5, economyTicks: timerSeries{{210, 86398.86}, {475, 86398.91}, {741, 86398.97}, {PortCount + 2, 86399.02}}, helperTicks: [2]timerSeries{
		{{1, 86399.02}, {5, 86399.13}, {7, 86399.19}, {9, 86399.24}, {11, 86399.30}, {15, 86399.35}, {23, 86399.41}, {25, 86399.46}, {27, 86399.52}, {33, 86399.57}, {35, 86399.63}, {39, 86399.68}, {41, 86399.79}, {43, 0.00}, {44, 0.05}, {45, 0.10}},
		{{1, 86399.02}, {2, 86399.30}, {3, 86399.35}, {7, 86399.41}, {8, 86399.46}, {9, 86399.52}, {11, 86399.57}, {12, 86399.63}, {14, 86399.68}},
	}},
	{activeMid50, 310}: {midnight: midnightReports(311, "2026-11-07", "00:00:01"), moves: 3, economyTicks: timerSeries{{125, 86398.86}, {292, 86398.91}, {460, 86398.97}, {626, 86399.02}, {792, 86399.08}, {958, 86399.13}}, helperTicks: [2]timerSeries{
		{{1, 86399.13}, {5, 86399.30}, {7, 86399.41}, {11, 86399.46}, {13, 86399.52}, {17, 86399.57}, {19, 86399.63}, {21, 86399.68}, {23, 86399.79}, {25, 0.00}, {27, 0.05}, {29, 0.10}, {31, 0.16}, {33, 0.21}, {35, 0.27}, {37, 0.32}, {39, 0.38}, {41, 0.65}, {42, 0.76}, {43, 0.82}},
		{{1, 86399.13}, {2, 86399.52}, {4, 86399.57}, {5, 86399.63}, {6, 86399.68}, {7, 86399.79}, {8, 0.00}, {9, 0.05}, {10, 0.10}, {11, 0.21}, {12, 0.27}, {13, 0.32}, {14, 0.38}},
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
		seconds := t.helperTicks[family-1].at(ordinal, early)
		// The midnight helper reads a zero exponent with a retained mantissa.
		if seconds == 0 && t.midnight != nil {
			return [4]byte{0, 0, 0x48, 0}
		}
		return portSingleBytes(seconds)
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
	if t.midnight != nil {
		return 86398.80, 86398.86
	}
	return launchTicks(t.startSecond())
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
	if t.budget != nil {
		// The award execution schedules its seven calls in activeDay.
		if t.budget.award != nil {
			return clocks
		}
		// Other short tails fit in a single PIT tick.
		for i := range clocks {
			clocks[i].Timer = t.budget.read()
		}
	} else if len(t.helperTicks[0]) > 0 || day >= 311 || t.timedTail {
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
