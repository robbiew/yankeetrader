package qbmaint

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"testing"
)

// Reconstruct the schedule from predicted calls alone, including the
// final pair. The digest and final record are output checks only.
func checkForecastPorts(t *testing.T, key string, b []byte, n int64, p []int64, hash, last string) {
	t.Helper()
	checkShiftedPorts(t, key, b, n, p, hash, last, 0)
}

func checkShiftedPorts(t *testing.T, key string, b []byte, n int64, p []int64, hash, last string, removed int) {
	t.Helper()
	if len(p) != 6880-firstTimerCall-removed {
		t.Fatal(key, len(p))
	}
	clocks := []int64{p[0], p[131-firstTimerCall], p[657-firstTimerCall-removed], p[658-firstTimerCall-removed]}
	for i := firstDateCall - firstTimerCall - removed; i < len(p); i += 6 {
		clocks = append(clocks, p[i], p[i+1])
	}
	scan, err := reconstructNovemberClocks(int(n), clocks)
	if err != nil {
		t.Fatal(key, err)
	}
	m := new(midnightTiming)
	for j, day := range scan.Ports.Days {
		if day == 311 && m.dateChange == 0 {
			m.dateChange = j + 1
		}
		if portSingleValue(scan.Ports.TimerMinutes[j]) < 1 && m.timerWrap == 0 {
			m.timerWrap = j + 1
		}
	}
	partial := !fullNovemberLayout(b[PortStart : PortStart+PortCount*RecordSize])
	block, _, err := portEconomy(b, scan.Ports, portProfile{survivor: true, hiring: true, titled: true, partial: partial, midnight: m})
	if err != nil {
		t.Fatal(key, err)
	}
	balance, ok := integer([4]byte(b[treasuryOffset:]))
	if !ok {
		t.Fatal(key, "invalid treasury")
	}
	net := encode(balance - hiringTax(balance))
	copy(block[treasuryOffset-PortStart:], net[:])
	if last != "" && fmt.Sprintf("%x", block[len(block)-RecordSize:]) != last {
		t.Fatal(key, "final port mismatch")
	}
	if fmt.Sprintf("%x", sha256.Sum256(block)) != hash {
		t.Fatal(key, "port block mismatch")
	}
}

func TestNovemberLateClocks(t *testing.T) {
	runs := loadCallbacks(t, "late_clocks", 4, "96d4c4704b2410ee4660a4bbc2865e02df037d2f75500bd04f62763cc9ee4787")
	checkLateClocks(t, runs, 37)
}

func TestNovemberExtendedClocks(t *testing.T) {
	runs := loadCallbacks(t, "extended_clocks", 5, "d37bcadce1919101c1f2938c9fedd7b4c47dcb775013caf1df3fc4e61805074c")
	checkLateClocks(t, runs, 44)
}

func checkLateClocks(t *testing.T, runs map[string]callbackRun, limit int64) {
	t.Helper()
	base, _ := ordinaryBase(t)
	profile, calls := forecastInputs(t, clockControls(t))
	seen := map[int64]int{}
	for key, r := range runs {
		var n int64
		var mode string
		if _, err := fmt.Sscanf(key, "%d-60-%s", &n, &mode); err != nil {
			t.Fatal(key, err)
		}
		b := base
		if mode != "base" {
			b = partialWorld(t, base, mode)
		}
		profile.ports = b[PortStart : PortStart+PortCount*RecordSize]
		got, err := predictNovemberGuest(n, 60, calls, profile)
		if err != nil || len(r.Positions) != 6880 || !slices.Equal(got.positions, r.Positions[firstTimerCall:]) {
			t.Fatal(key, "forecast", err)
		}
		if limit == 44 {
			boot, err := novemberBoot(n, 60)
			if err != nil || boot.video != r.Positions[120] || boot.copyStart != r.Positions[102] {
				t.Fatal(key, "loader", err)
			}
			losses := int64(0)
			for _, i := range r.Missed {
				if i < 120 {
					losses++
				}
			}
			if boot.video-r.Positions[102] != 14022+n/1024+n/1365+losses {
				t.Fatal(key, "failed checks", r.Missed)
			}
		}
		cost, sites := datePath(PortCount)
		if !slices.Equal(r.FinalDate, append([]int64{cost}, sites[:]...)) {
			t.Fatal(key, r.FinalDate)
		}
		checkTimerArithmetic(t, key, n, profile.ports, r.Positions, r.Work)
		for _, s := range r.Sites {
			if len(s) != 6 || s[0] < 891 || s[0] > 6873 || (s[0]-885)%6 != 0 {
				t.Fatal(key, s)
			}
			advance := got.positions[s[0]-firstTimerCall] * 1193182 / (65536000 * n)
			prior := portSingleValue([4]byte(profile.ports[(s[0]-885)/6*RecordSize+101:]))
			actual := clockSites((setTicks(86399)+advance)%biosDayTicks, prior, false)
			if advance < 31 || advance > limit || !slices.Equal(actual[:], s[1:]) {
				t.Fatal(key, s, advance, actual)
			}
			seen[advance]++
		}
		if len(r.Last) != 2*RecordSize || len(r.Files) != 6 {
			t.Fatal(key)
		}
		checkForecastPorts(t, key, b, n, got.positions, r.Ports, r.Last)
		if _, err := predictNovemberGuest(n, 59, calls, profile); err == nil {
			t.Fatal(key, "unqualified mount")
		}
		if _, err := EstimateNovemberBoot(int(n), 60); err == nil {
			t.Fatal(key, "public boot range")
		}
	}
	if int64(len(seen)) != limit-30 {
		t.Fatal(seen)
	}
}

func TestNovemberLateClockBounds(t *testing.T) {
	_, ports := ordinaryBase(t)
	profile, calls := forecastInputs(t, clockControls(t))
	profile.ports = ports
	for _, rate := range []int64{5999, 6100, 6400, 6749, 6800, 7200, 7999, 8100, 8500, 9500, 9999} {
		if _, err := predictNovemberGuest(rate, 60, calls, profile); err == nil {
			t.Fatal("unqualified base rate", rate)
		}
	}
	// Tick 38 still fits the slower run's safety bound, but falls beyond
	// the observed first second following the midnight wrap.
	var scan timerScan
	const at = 2090 * 8000
	if _, err := scan.novemberTimer(999, ports[:RecordSize], 8000, at-3347, at); err == nil {
		t.Fatal("accepted tick 38")
	}
	const later = 2480 * 6750
	if _, err := scan.novemberTimer(999, ports[:RecordSize], 6750, later-3347, later); err == nil {
		t.Fatal("accepted tick 45")
	}
}

func TestNovemberSetupShape(t *testing.T) {
	profile, calls := forecastInputs(t, clockControls(t))
	_, profile.ports = ordinaryBase(t)
	if len(profile.setup) != 64 {
		t.Fatal(len(profile.setup))
	}
	if _, err := predictNovemberGuest(12000, 60, calls, profile); err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{122, 377} {
		p := profile
		p.setup = maps.Clone(profile.setup)
		if i == 122 {
			delete(p.setup, i)
		} else {
			p.setup[i] = p.setup[122]
		}
		if _, err := predictNovemberGuest(12000, 60, calls, p); err == nil {
			t.Fatal("accepted malformed profile")
		}
	}
	calls[377-firstTimerCall].Function = 63
	if _, err := predictNovemberGuest(12000, 60, calls, profile); err == nil {
		t.Fatal("accepted changed seek")
	}

}

func TestNovemberSlowerClocks(t *testing.T) {
	runs := loadCallbacks(t, "slower_clocks", 3, "b1cc74987eda7cdd220ecaabcf06f7047c75d21398415e78606eec159bd6e772")
	checkLateClocks(t, runs, 50)
	for key, r := range runs {
		var n int64
		if _, err := fmt.Sscanf(key, "%d-60-base", &n); err != nil {
			t.Fatal(err)
		}
		b, err := novemberBoot(n, 60)
		if err != nil || b.seek != r.Positions[25] || b.copyStart != r.Positions[102] || b.video != r.Positions[120] || b.timer != r.Positions[122] {
			t.Fatal(key, b, err)
		}
		misses := int64(0)
		for _, i := range r.Missed {
			if i < 120 {
				misses++
			}
		}
		if b.video-r.Positions[102] != loaderDisplay(n/1024, n/1365)+misses {
			t.Fatal(key, r.Missed)
		}
	}
}
