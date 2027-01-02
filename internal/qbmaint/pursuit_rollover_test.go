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
		for i, pos := range day.forecast.positions {
			peak = max(peak, delta(pos, trace.Samples[i][1]))
			if i >= 2 && pos != trace.Samples[i][1] {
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
	if peak > 9_388 {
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
