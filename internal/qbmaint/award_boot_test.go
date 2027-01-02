package qbmaint

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestAwardBootDOS(t *testing.T) {
	data, err := os.ReadFile("testdata/award_boot.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "b134868889f23bd8badfe808a6257fa2aeb320d6864a27d1cf2730f7c142de56" {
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
	b := launchNovember(awardRate, 60)
	for i, got := range map[int]int64{0: b.shell, 6: b.mount, 8: b.exit, 9: b.date, 13: b.exec, 14: b.loader, 23: b.read, 24: b.read + awardRate/1024 + 4*65024 + 31, 25: b.seek, 102: b.copyStart, 120: b.video, 122: b.timer} {
		if got != trace.Positions[i] {
			t.Errorf("DOS call %d got %d want %d", i, got, trace.Positions[i])
		}
	}
	if loaderDeadline(awardRate, b.shell) != trace.Deadline {
		t.Fatal("loader callback")
	}
	if _, err := EstimateNovemberBoot(int(awardRate), 60); err == nil {
		t.Fatal("extended public launch range")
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
