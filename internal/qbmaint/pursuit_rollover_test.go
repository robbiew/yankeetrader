package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"math"
	"testing"
)

type pursuitTrace struct {
	deletionTrace
	Burst   [][2]int64
	Message int64
}

func TestPursuitRolloverDOS(t *testing.T) {
	traces := deletionTraces[pursuitTrace](t, "pursuit_rollover", "0c7c7992c3de365351c61dcff3ed26008776e91a0aac1fb3c78b0bd4f65adc83", 57)
	base := readObservations(t, "award_309", "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a")["309"].Before
	mail := base["YTRMSG.DAT"]
	delta := func(a, b int64) int64 { return max(a-b, b-a) }
	var peak, burstDrift, retryDrift int64
	var retries, exact, within int
	for i := range len(traces) {
		count := i
		key := fmt.Sprintf("mail%d", count)
		message := bytes.Clone(mail[3*86 : 4*86])
		if i >= 51 {
			count = []int{23, 24, 25, 26, 27, 40}[i-51]
			key = fmt.Sprintf("text%d", count)
			sender := encode(2)
			copy(message[8:12], sender[:])
			copy(message[12:84], fmt.Sprintf("%-72s", "Independent rollover control"))
		}
		trace := traces[key]
		if len(trace.Before) != 6 || len(trace.After) != 6 || len(trace.Burst) != 43 {
			t.Fatal(key, "incomplete observation")
		}
		before := maps.Clone(base)
		before["YTRMSG.DAT"] = append(bytes.Clone(mail), bytes.Repeat(message, count)...)
		for name, data := range before {
			if fmt.Sprintf("%x", sha256.Sum256(data)) != trace.Before[name] {
				t.Fatal(key, "input", name)
			}
		}
		if count > 0 {
			if _, err := ReplayDeletionChain(before); err == nil {
				t.Fatal(key, "admitted experimental mail")
			}
		}
		day, err := activeDay(before, 309, activeDeleteAward)
		if err != nil {
			t.Fatal(key, err)
		}
		checkAwardClocks(t, key, day, trace.deletionTrace)
		if day.forecast == nil || day.forecast.reportStart == 0 || len(day.forecast.positions) != 331 {
			t.Fatal(key, "missing pursuit estimate")
		}
		if day.arrival.id != 0 {
			t.Fatal(key, "unexpected live leader target")
		}
		checkSearchAndCombat(t, day.forecast.award)
		scan := day.forecast.award.scan
		native, err := leaderProgram()
		if err != nil || scan.index != 38051-22657 {
			t.Fatal(key, scan.index, err)
		}
		for j, got := range scan.rows[:scan.index] {
			if want := native[22657-19946+j]; got != want {
				t.Fatalf("%s scan %d got %v want %v", key, j+22657, got, want)
			}
		}

		if len(day.forecast.award.tailPositions) != 7 {
			t.Fatal(key, "incomplete hiring and lottery")
		}
		for i, pos := range day.forecast.award.tailPositions {
			if pos != trace.Samples[i+331][1] {
				t.Fatalf("%s tail %d drift %d", key, i, pos-trace.Samples[i+331][1])
			}
		}
		for i, pos := range day.forecast.positions {
			peak = max(peak, delta(pos, trace.Samples[i][1]))
			if pos != trace.Samples[i][1] {
				t.Fatalf("%s mobile helper %d drift %d", key, i+1, pos-trace.Samples[i][1])
			}
			if i > 0 && day.Seeds[i-1].Clock.Caller == 0x3284 && day.Seeds[i].Clock.Caller == 0x3284 {
				predicted := pos - day.forecast.positions[i-1]
				observed := trace.Samples[i][1] - trace.Samples[i-1][1]
				diff := delta(predicted, observed)
				retries++
				if diff == 0 {
					exact++
				}
				if diff <= 1 {
					within++
				}
				retryDrift = max(retryDrift, diff)
			}
		}
		// Replay independently from the DOS burst entry to isolate the cost
		// of writing the report from error in the preceding player scan.
		burst := awardReportWrites(trace.Burst[0][0])
		for i, s := range trace.Burst {
			if delta(burst[i], s[0]) > 1 {
				t.Errorf("%s write %d drift %d", key, i, burst[i]-s[0])
				break
			}
			if i < 41 && trace.Burst[i+1][0]-s[0] != min(s[1], 5991)+63 {
				t.Errorf("%s write %d slice", key, i)
			}
		}
		if delta(burst[42]+7664, trace.Message) > 12 {
			t.Error(key, "message position")
		}
		if day.forecast.reportStart != trace.Burst[0][0] {
			t.Error(key, "entry mismatch")
		}
		burstDrift = max(burstDrift, delta(day.forecast.reportStart, trace.Burst[0][0]))
	}
	t.Log("maximum entry and pursuit drift", burstDrift, peak)
	t.Log("retries, exact, within one cycle, maximum error", retries, exact, within, retryDrift)
	if retries != 57*288 || exact != retries || within != retries || retryDrift != 0 {
		t.Fatal("retry accuracy regression")
	}
	if peak != 0 {
		t.Fatal("excessive pursuit drift")
	}
}

func TestAwardReportBounds(t *testing.T) {
	for _, n := range []int{-1, 51} {
		if _, err := awardPath(n); err == nil {
			t.Fatal("extrapolated outside observed work range")
		}
	}
}

// Historical isolated burst check, separate from the work replay.

// Each ordinary character uses up to 5,991 cycles of the current slice
// plus a 63-cycle return path. The last transfer and message append have
// different tails. The interval is the existing text-mode scanline clock.
func awardReportWrites(start int64) [43]int64 {
	const phase = 102_281_644.0 // measured draw deadline in the pinned launch
	line := math.Float64frombits(0x3fa0452179570b9e) * 2_000_000
	deadline := phase + (math.Floor((float64(start)-phase)/line)+1)*line
	var writes [43]int64
	writes[0] = start
	for i, at := range writes[:42] {
		end := int64(math.Round(deadline))
		if i == 41 {
			// Final character before the line terminator.
			writes[i+1] = min(at+6_169, end+71)
		} else {
			writes[i+1] = min(at+5_991, end) + 63
		}
		if writes[i+1] >= end {
			deadline += line
		}
	}
	return writes
}

// Compare each derived interval with the original DOS foreground work,
// separately from the scheduler's accumulated position.
func checkSearchAndCombat(t *testing.T, got *awardExecution) {
	t.Helper()
	path, err := awardPath(0)
	if err != nil {
		t.Fatal(err)
	}
	exits, err := mobileExits()
	if err != nil {
		t.Fatal(err)
	}
	ref := awardExecution{path: path[16617:]}
	if err := ref.beginMobile(exits); err != nil {
		t.Fatal(err)
	}
	tail, err := leaderProgram()
	if err != nil {
		t.Fatal(err)
	}
	rows := append(ref.path[:len(ref.path)-1], tail...)
	for j, index := range []int{6995, 7359, 7655, 8034, 8437, 8815, 9188, 17626, 17858, 18040, 18272, 18489, 18681, 18931, 19090, 19302, 19536, 19764, 19987} {
		if got.searches[j] != rows[index].Core {
			t.Fatalf("route %d got %d want %d", j+1, got.searches[j], rows[index].Core)
		}
	}
	for j, index := range []int{7105, 7397, 7777, 8180, 8559, 8933, 9282} {
		if got.battles[j] != rows[index].Core {
			t.Fatalf("combat %d got %d want %d", j+1, got.battles[j], rows[index].Core)
		}
	}
}

func TestAwardLeaderBounds(t *testing.T) {
	// The defenders lose 512 fighters while the battle is still active.
	if _, _, err := fighterWork(499, 1000, 1); err == nil {
		t.Fatal("accepted ten-bit loss count")
	}
	for _, v := range [][2]int{{0, 1}, {500, 1}, {1, 1001}, {1, 0}} {
		if _, _, err := fighterWork(v[0], v[1], 1); err == nil {
			t.Fatal(v)
		}
	}
	a := awardExecution{}
	if a.nextTail(make([]ContinuationClock, 7), 0) == nil || a.search(1, 1, 1, 2, 1, 1) == nil || a.combat(8, 1, 1, 1) == nil {
		t.Fatal("accepted incomplete award")
	}
}

func TestAwardScanGuards(t *testing.T) {
	a := awardExecution{}
	if a.baseScan(100, nil) == nil {
		t.Fatal("accepted short path")
	}
	a.path = make([]awardService, 22657-19949+scanCount+1)
	if a.baseScan(99, nil) == nil {
		t.Fatal("accepted different tax path")
	}
	row := awardService{63, 137, 37652, 100, 0}
	for _, bad := range []awardService{{64, 137, 37652, 100, 0}, {63, 128, 37652, 100, 0}, {63, 137, 37644, 100, 0}, {63, 137, 37652, 100, 100}} {
		s := awardScan{rows: []awardService{row}}
		s.emit(bad)
		if !s.invalid || s.index != 0 || s.rows[0] != row {
			t.Fatal("accepted changed service", bad)
		}
	}
}
