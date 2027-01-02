package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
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
	var peak, burstDrift int64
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
		if delta(day.forecast.reportStart, trace.Burst[0][0]) > 6054 {
			t.Error(key, "entry error exceeds one character")
		}
		burstDrift = max(burstDrift, delta(day.forecast.reportStart, trace.Burst[0][0]))
	}
	t.Log("maximum entry and pursuit drift", burstDrift, peak)
	if peak > 80_000 {
		t.Fatal("excessive pursuit drift")
	}
}

func TestAwardReportBounds(t *testing.T) {
	if awardReportStart(102_335_071) != 0 || awardReportStart(102_690_323) != 0 {
		t.Fatal("extrapolated outside calibrated work range")
	}
}
