package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func readPrediction(t *testing.T, name, hash string, out any) {
	t.Helper()
	b, err := os.ReadFile("testdata/prediction_" + name + ".json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
		t.Fatal("prediction controls", name, err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatal(err)
	}
}

func TestPredictStartup(t *testing.T) {
	var cases map[string]struct {
		Start   map[string][]byte
		Economy string
	}
	readPrediction(t, "start", "f8bfd28217e7370e36f788ef909f201df2fd0999feee3328bf3c0b05a7fce72e", &cases)
	for second := 1; second <= 59; second++ {
		row := cases[strconv.Itoa(second)]
		timer, err := PredictStartupTimer(second)
		stop := observation{Traces: map[string]map[string][]byte{"85": row.Start}}
		stop.check(t, "85", 5)
		if err != nil || timer != [4]byte(stop.sample(t, "85")) {
			t.Errorf("second %d startup %x %v", second, timer, err)
		}
		early, _ := launchTicks(second)
		minute := portSingleBytes(early / 60)
		if fmt.Sprintf("%x", sha256.Sum256(bytes.Repeat(minute[:], PortCount+4))) != row.Economy {
			t.Errorf("second %d scan clocks", second)
		}
	}
	for _, s := range []int{-1, 0, 60, 3600} {
		if _, err := PredictStartupTimer(s); err == nil {
			t.Fatal("unsupported launch", s)
		}
	}
}

func TestPredictCivil(t *testing.T) {
	var cases map[string]struct {
		Archive string
		Files   map[string]map[string]string
	}
	readPrediction(t, "rates", "d6336d073b3fc4d4b295ffcbf617ec49c76de78f37c4773d715be2d0773fc78a", &cases)
	for endpoint, sample := range map[string]string{"370200": "370100", "379800": "379900"} {
		if !reflect.DeepEqual(cases[endpoint], cases[sample]) {
			t.Fatal("endpoint and midpoint disagree", endpoint)
		}
	}
	base := readObservations(t, "timing_375000", "b6ffc0851677613165be31b00c9bd2fd2a6a986f7e9f6afbcecd27c779970f41")["310"].Before
	for _, tc := range []struct {
		rate, reference int
		probes          bool
	}{
		{370100, 370000, true}, {374625, 375000, false}, {374750, 375000, true}, {374875, 375000, false}, {379900, 380000, true},
	} {
		key := strconv.Itoa(tc.rate)
		t.Run(key, func(t *testing.T) {
			obs := cases[key]
			for _, population := range []int{5000000, 5100000} {
				before := map[string][]byte{}
				for k, v := range base {
					before[k] = bytes.Clone(v)
				}
				raw := encode(population)
				copy(before["YTDATA.DAT"][4149*RecordSize+77:], raw[:])
				prior, _ := activeFingerprint(before)
				row, err := PredictCivilMaintenance(before, tc.rate)
				if err != nil {
					t.Fatal(err)
				}
				after, _ := activeFingerprint(before)
				want := obs.Files[strconv.Itoa(population)]
				if prior != after || len(row.Files) != 6 || len(want) != 6 {
					t.Fatal("mutation or incomplete files")
				}
				for name, b := range row.Files {
					if fmt.Sprintf("%x", sha256.Sum256(b)) != want[name] {
						t.Error(population, name)
					}
				}
				if population == 5000000 && tc.probes {
					d := readObservations(t, fmt.Sprintf("timing_%d", tc.reference), obs.Archive)["310"]
					verifyCivil(t, d, row)
				}
				if out, err := ReplayCivilMaintenance(before, 3, tc.rate); err == nil || out.Files != nil {
					t.Fatal("prediction leaked into exact replay")
				}
			}
		})
	}
	for _, n := range []int{0, 369999, 370000, 370200, 372000, 373000, 374500, 375000, 377500, 379800, 380000, 380001} {
		if out, err := PredictCivilMaintenance(base, n); err == nil || out.Files != nil {
			t.Fatal("unsupported bracket", n)
		}
	}
	base["YTDATA.DAT"][0] ^= 1
	if out, err := PredictCivilMaintenance(base, 374750); err == nil || out.Files != nil {
		t.Fatal("changed input")
	}
}

func TestPredictLaunchClock(t *testing.T) {
	var cases map[string]struct {
		Start   map[string][]byte
		Economy string
	}
	readPrediction(t, "daytime", "58b8ff48ae9654534dd2ec2e24906069c46fa599bee6e8678a21e555ed7acaef", &cases)
	if len(cases) != 30 {
		t.Fatal(len(cases))
	}
	for key, row := range cases {
		second, err := strconv.Atoi(key)
		if err != nil || second < 60 {
			t.Fatal(key)
		}
		clock, err := PredictLaunchClock(second)
		stop := observation{Traces: map[string]map[string][]byte{"85": row.Start}}
		stop.check(t, "85", 5)
		if err != nil || clock.Startup != [4]byte(stop.sample(t, "85")) {
			t.Errorf("second %d startup %x %v", second, clock.Startup, err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(bytes.Repeat(clock.TimerMinutes[:], PortCount+4))) != row.Economy {
			t.Errorf("second %d scan clocks", second)
		}
	}
	for _, s := range []int{-1, 0, 86400} {
		if _, err := PredictLaunchClock(s); err == nil {
			t.Fatal(s)
		}
	}
}

func TestPredictPortTransitions(t *testing.T) {
	var cases map[string]struct{ Changes map[int]string }
	readPrediction(t, "scan", "a9996f285a29eca8bc880ba2adc8e7093190b78aba9a275e5678e49c5499b51c", &cases)
	count, total, maximum := 0, 0, 0
	for _, rate := range []int{10000, 15000, 10500, 11500, 12500, 13500, 14250, 14900} {
		estimate, err := EstimatePortTransitions(rate)
		changes := cases[strconv.Itoa(rate)].Changes
		// At 10500 the model predicts one extra tick before the end.
		expected := len(changes)
		if rate == 10500 {
			expected++
			if len(estimate) != expected || estimate[expected-1].First != 998 {
				t.Fatal("unexpected scan tail", estimate)
			}
		}
		if err != nil || len(estimate) != expected {
			t.Fatalf("%d: %d vs %d %v", rate, len(estimate), len(changes), err)
		}
		k := 0
		for i := 1; i <= PortCount; i++ {
			stamp, ok := changes[i]
			if !ok {
				continue
			}
			day := 310
			if k >= 19 {
				day++
			}
			if fmt.Sprintf("%x%x", encode(day), estimate[k].Minutes) != stamp {
				t.Fatalf("%d transition %d got %x want %s", rate, k, estimate[k].Minutes, stamp)
			}
			delta := estimate[k].First - i
			if delta < 0 {
				delta = -delta
			}
			if k == 0 && delta != 0 || k == 19 && delta > 2 {
				t.Fatal(rate, k, delta)
			}
			if rate != 10000 && rate != 15000 && k > 0 {
				count++
				total += delta
				if delta > maximum {
					maximum = delta
				}
			}
			k++
		}
	}
	if count != 141 || total != 124 || maximum != 4 {
		t.Fatal(count, total, maximum)
	}
	for _, rate := range []int{9999, 15001} {
		if out, err := EstimatePortTransitions(rate); err == nil || out != nil {
			t.Fatal(rate)
		}
	}
}
