package qbmaint

import (
	"slices"
	"testing"
)

func TestAwardMovementDOS(t *testing.T) {
	data := readObservations(t, "award_309", "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a")["309"].Before["YTDATA.DAT"]
	var warps [3001][6]int
	for sector := 1; sector <= 3000; sector++ {
		for j := range warps[sector] {
			offset := (50+sector)*RecordSize + 41 + 4*j
			warps[sector][j], _ = integer([4]byte(data[offset : offset+4]))
		}
	}
	program, err := leaderProgram()
	if err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct{ index, origin, target, force, state, steps, records int }{
		{33012, 2368, 426, 97337, 2379174, 15, 84},
		{35556, 1139, 1789, 1, 9999440, 35, 120},
		{37104, 426, 1865, 97337, 10427466, 22, 97},
	} {
		route, _, work := fleetPath(&warps, tc.origin, tc.target, true)
		if len(route) != tc.steps+1 {
			t.Fatal("route", i)
		}
		native := program[tc.index-19946:][:tc.records]
		a := awardExecution{path: slices.Clone(native), tailPositions: make([]int64, i+2)}
		for j := range a.path {
			a.path[j].Core = 0
			a.path[j].Cursor = 0
		}
		if err := a.move(route, work, tc.force, uint32(tc.state)); err != nil {
			t.Fatal(err)
		}
		for j, e := range a.path {
			if e != native[j] {
				t.Errorf("%d service %d: got %+v want %+v", i, j, e, native[j])
			}
		}
	}
}

func TestAwardFormattingDOS(t *testing.T) {
	// The cold call at loss 3 has an additional 30 binding dispatches.
	for loss, want := range map[int]int64{3: 573, 125: 621, 444: 633, 104: 603, 272: 627, 4: 585, 48: 636, 1: 555, 97337: 753} {
		if got := decimalWork(loss); got != want {
			t.Errorf("%d got %d want %d", loss, got, want)
		}
	}
	if decimalWork(0) != 0 || decimalWork(1<<17) != 0 {
		t.Fatal("unqualified number")
	}
}

func TestAwardMovementBounds(t *testing.T) {
	a := awardExecution{tailPositions: make([]int64, 2)}
	for _, r := range [][]int{nil, {2368}, {2368, 0}, {2368, 426}, {2368, 427}} {
		if a.move(r, 1000, 97337, 2379174) == nil {
			t.Fatal("accepted incomplete movement", r)
		}
	}
}
