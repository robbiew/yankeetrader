package qbmaint

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestAwardBootDOS(t *testing.T) {
	checkLaunch(t, "award_boot", awardRate, 60, "b134868889f23bd8badfe808a6257fa2aeb320d6864a27d1cf2730f7c142de56")
	if _, err := EstimateNovemberBoot(int(awardRate), 60); err == nil {
		t.Fatal("extended public launch range")
	}
}

func TestLoaderBoundaryDOS(t *testing.T) {
	checkLaunch(t, "loader_boundary", 10858, 36, "e9a509404a9a63f778650fc34f6c6bb677ddb76533be98a0c184107a0c763a72")
}

func checkLaunch(t *testing.T, name string, rate int64, length int, digest string) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		t.Fatal("changed DOS launch")
	}
	var trace struct {
		Positions []int64
		Reads     [2][2]int
		Deadline  int64
	}
	if err := json.Unmarshal(data, &trace); err != nil {
		t.Fatal(err)
	}
	if len(trace.Positions) != 123 || trace.Reads != [2][2]int{{65024, 65024}, {6224, 5144}} {
		t.Fatal("unexpected loader reads")
	}
	b := launchNovember(rate, length)
	for i, got := range map[int]int64{
		0: b.shell, 6: b.mount, 8: b.exit, 9: b.date, 13: b.exec,
		14: b.loader, 23: b.read, 24: b.secondRead, 25: b.seek,
		102: b.copyStart, 120: b.video, 122: b.timer,
	} {
		if got != trace.Positions[i] {
			t.Errorf("DOS call %d got %d want %d", i, got, trace.Positions[i])
		}
	}
	if rate == awardRate && loaderDeadline(rate, b.shell) != trace.Deadline {
		t.Fatal("loader callback")
	}
}

func TestAwardPathGuards(t *testing.T) {
	if awardAppends([]awardService{{Function: 66, Stack: 37580}}, 0) == nil || awardAppends(nil, 0) == nil {
		t.Fatal("accepted incomplete appends")
	}
	if lateAwardTravel(nil) == nil || lateAwardTravel(make([]awardService, 154)) == nil {
		t.Fatal("accepted invalid travel scan")
	}
}
