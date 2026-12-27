package qbmaint

import "fmt"

const wandererPair = "524aed495397f6ce14431c6d0add7e4c75bf48db323fd19a5cef53811f695466"

var pairedProfiles = map[int]activeProfile{2: activePair2, 3: activePair3, 4: activePair4}

// ReplayOutbreakChain covers the measured Wanderer/Base pairs and both
// Base/Xannoron outbreak orders. The second launch is fixed at 00:00:02.
// Intermediate files never come from the caller or an observation archive.
func ReplayOutbreakChain(before map[string][]byte, second int) ([]ActiveDay, error) {
	return replayOutbreak(before, second, 311)
}

// ReplayOutbreakThrough312 continues all five admitted starts through
// November 8 at 00:00:02 using only the previous day's computed files.
func ReplayOutbreakThrough312(before map[string][]byte, second int) ([]ActiveDay, error) {
	return replayOutbreak(before, second, 312)
}

func replayOutbreak(before map[string][]byte, second, last int) ([]ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return nil, err
	}
	var profile activeProfile
	switch digest {
	case wandererPair:
		var ok bool
		profile, ok = pairedProfiles[second]
		if !ok {
			return nil, fmt.Errorf("unqualified Wanderer clock")
		}
	case "086edfd7b859bb16c5905db00e68655fa5557d2fe497c05571eaecba01ffbc72":
		profile = activeCivilPlague
	case "2043725071571d0dd1147085b775b72ea8f52ed49a250ed220c0f99184d79f48":
		profile = activePlagueCivil
	default:
		return nil, fmt.Errorf("unqualified outbreak world")
	}
	if mixedSchedules[mixedDay{profile, 310}].startSecond() != second {
		return nil, fmt.Errorf("unqualified outbreak time")
	}
	return activeDaysFrom310(before, profile, last)
}

// Fingerprints identify complete starting worlds. A zero or missing entry
// cannot select a schedule, even when another clock has the same world.
var pursuitSchedules = map[string]map[int]activeProfile{
	"69bb9bf99aed70583d616c665d7cf86c51e43f517e4a92ab0d212a9f6657dec6": {2: activeLeader2321},
	"15c67859c605541fcef97a76794da81cf0f47f2d33af6edf5696f227fff53138": {2: activeLeader854},
	"0843eb86fc3565060dfb1f526adaee6bb84c2f2fd4250f9f6fef6e0d26591404": {2: activeProtected},
	"4a5cf018e53a88a37e8043e7173fe0f0e2571aaabdb43e03769d9975e5bbb247": {2: activeHunt, 3: activeHuntThree, 4: activeHuntFour},
	"4fb96e898192e69bdd7fa58a89c4fe8e3dffe6547d6c136cf79330e4e7cc4895": {2: activeHunt},
	"b6082422a5fffb592ce18c3608575868c4dbdc4f2c332b6022e5ca4c4e4ac405": {2: activeHunt, 3: activeHuntThree, 4: activeHuntFour},               // s2500000
	"3d33ec5ccaec6ef88ebaa997498629b43226aea5b39bf8f637171b6010463919": {2: activeHunt},                                                      // s2500001
	"26ba7c06377226095a438253931fa5c952d6c20a94b62c8e1a57eca86d184725": {2: activeHunt},                                                      // v66
	"88174dc340ddb53eea3aab1bf16f94c5b25fd0c213804a39679d02e274cdcfb6": {2: activeHunt},                                                      // v89
	"a6adc3a404ac226e93cde58ff853e1d70dd6f4e808cebea53b72c8a81f74e377": {2: activeHunt},                                                      // visible
	"0b2fec5b99d9a3b45ba1fbe39d304c77e4a257295d4aa21c0cdc3a89ac722713": {2: activeMineReturn, 3: activeFallbackThree, 4: activeFallbackFour}, // s2499999
	"7bd4e7128613f5eeb66f8b70a332533d7fe1ebb21e6a0ceb4c0a1153bb437afa": {2: activeMineReturn},                                                // v90
	"667d66380450014f04eaca9da8b070a515cb16bde5a6e4b5ef363dbf1fc4171f": {2: activeMineReturn},                                                // v100
	"0a513d3234beeaceedd54d97e035d4f72114c03a96bbfece1358ea4c3a349412": {2: activeMineReturn},                                                // v150
	"646c606d65bba6b3132e1ac1eb5acd3bfd942ef5e7b4e1c7f91a374c97fb6ea8": {2: activeMineReturn},                                                // hidden
	"538f8a0317d0bb88e2c1bf7e303dae3fb3979a993b29cb282ba4677ecd795e3c": {2: activeFleet18},                                                   // g18
	"0a00926177fe7b57780b1376081de366b10e1b807a805d055cd933e901453a30": {2: activeFleet19},                                                   // g19
	"356bc27d8305f06f549726040db6ae57c33b2f8fe7c511f32099ab75f0bf96ed": {2: activeHuntQuiet, 6: activeHuntSix},                               // tie2
	"f42b3e54bb0c3acceae9dd5e9f87443311ca471749d26c97697c200177a760e5": {2: activeHuntQuiet},                                                 // swap2
	"286f48ea947e5b624d06516ce89a789591972efc9c0a7801914d62139b023c8e": {2: activeHuntQuiet},                                                 // same2
	"b4c8dbcffbf5c9b5d6596834c6a48f74d4a0b1b35b808c8cd046facbff27f99a": {2: activeHuntQuiet},                                                 // q2
	"ebcbc7b4386285d4e76a34867531277213f82e9f2ab93a95be59cfb4b729ba4d": {2: activeHuntQuiet},                                                 // slot2
	"3e83e26e794a4d600b143614a3aecf5ccf8c755332c4691c440d880be98861ea": {2: activeHunt},                                                      // slotTie2
	"4dfe0867def767f0b2372db25a136449e013514d0d2e22862ff438090b6c8a00": {2: activeMineReturn},                                                // tieHidden2
	"e1e8ad63cd729ba6f0cc1af2214d048b250026cfb5a1676905aae086cdcbc88e": {2: activeHuntQuiet},                                                 // tieOther2
	"e9fcaa869263e636ec852783ede7d99dc90aff069d0ca739b58c097ad26b4f63": {3: activeFallbackThree, 4: activeHuntFour},                          // cloak .875
}

// ReplayLeaderPursuit preserves the original second-2 entry point.
func ReplayLeaderPursuit(before map[string][]byte) (ActiveDay, error) {
	return ReplayLeaderPursuitAt(before, 2)
}

// ReplayLeaderPursuitAt covers day 310 at measured launch seconds of
// 00:00 on November 6. The clock selects timing only, never the target.
func ReplayLeaderPursuitAt(before map[string][]byte, second int) (ActiveDay, error) {
	digest, err := activeFingerprint(before)
	if err != nil {
		return ActiveDay{}, err
	}
	profile, ok := pursuitSchedules[digest][second]
	if !ok {
		return ActiveDay{}, fmt.Errorf("unqualified pursuit world or clock")
	}
	return activeDay(before, 310, profile)
}

// leaderPosition separates DOS's second targeting draw from detection.
// In quiescent snapshots the cached sector was read from the same record.
// Only the redirected DOS probe independently varies the cached operand.
func leaderPosition(live, cached int, roll float32) int {
	if roll > .25 {
		return cached
	}
	return live
}

// Group 20 retains the original target even when an earlier group kills
// the selected player. Capture the state after the 50 arrival draws.
type leaderArrival struct {
	id, target, current int
	state               uint32
}
