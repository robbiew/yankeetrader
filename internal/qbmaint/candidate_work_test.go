package qbmaint

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"slices"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

type candidateObservation struct {
	Exits      string
	Candidates []int
	Dispatch   [][5]int
}

func checkCandidateWork(t *testing.T, n int, path []awardService, control candidateObservation, h hash.Hash) {
	t.Helper()
	a := startAward(path)
	for len(a.path) > 0 && a.path[0].family() == 0 {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(a.at)))
		a.step()
	}
	exits, err := hex.DecodeString(control.Exits)
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		original, err := mobileExits()
		if err != nil || !bytes.Equal(original, exits) {
			t.Fatal("changed decoder source")
		}
	}
	startIndex := len(path) - len(a.path)
	if err := a.beginMobile(exits); err != nil {
		t.Fatal(err)
	}
	// Compare the inferred append and travel costs with each run's
	// independent foreground work before advancing the scheduler.
	aPath := a.path
	inferred := slices.Clone(a.path)
	if err := awardAppends(inferred, n); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(inferred, a.path) {
		t.Fatal("mail append or travel work", n)
	}
	base := readObservations(t, "award_309", "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a")["309"].Before
	mail := base["YTRMSG.DAT"]
	base["YTRMSG.DAT"] = append(bytes.Clone(mail), bytes.Repeat(mail[258:344], n)...)
	day, err := activeDay(base, 309, activeDeleteAward)
	if err != nil {
		t.Fatal(err)
	}
	native := travelControls(t)["mail0"]
	routes := native.Routes
	// Erase all measured travel costs before regenerating them.
	for i, e := range inferred {
		if e.Stack == 37602 && e.Function == 66 {
			for k := range 4 {
				inferred[i+k].Core = 0
			}
		}
	}
	var travel awardExecution
	dispatch := control.Dispatch
	helper, candidates := 0, 0
	for len(a.path) > 0 {
		if candidatePath(a.path) && day.Seeds[helper].Clock.Caller == 0x3284 {
			seed := day.Seeds[helper]
			rng := qbrng.New(seed.SeededState)
			candidate := int(rng.Float32()*3000) + 1
			if candidates >= len(control.Candidates) || candidate != control.Candidates[candidates] {
				t.Fatal(n, helper, "candidate mismatch")
			}
			state := rng.State()
			group, attempt := candidates+1, 1
			if candidates >= 7 {
				group, attempt = 8+(candidates-7)/25, 1+(candidates-7)%25
			}
			if group < 8 || attempt == 25 {
				if group >= 8 {
					for range 50 {
						rng.Float32()
					}
				}
				travel.path = inferred[len(inferred)-len(a.path)+3:]
				force := 2 // only group 14 has a single fighter
				if group == 14 {
					force = 1
				}
				if err := travel.travel(group, force, routes[group-1], rng.State()); err != nil {
					t.Fatal(err)
				}
			}
			costs := candidateCosts(state, candidate, group, attempt, seed.Clock.Timer == portSingleBytes(tickSeconds(37)), [2]float32{.2, .2})
			for k, want := range costs {
				j := startIndex + len(exits) - len(a.path) + k
				if got := int64(a.path[k].Core); got != want {
					t.Fatalf("mail%d candidate %d service %d work %d, DOS %d", n, candidates, k, want, got)
				}
				// Replay from the generated work even when the stored
				// service record is available for the comparison above.
				a.path[k].Core = uint32(want)
				if k == 2 && a.path[3].family() == 0 {
					if a.path[k].Cursor != uint32(want)-62 {
						t.Fatal("candidate cursor timing")
					}
					a.path[k].Cursor = uint32(want) - 62
				}
				if len(dispatch) > 0 && dispatch[0][0] == j {
					row := dispatch[0]
					dispatch = dispatch[1:]
					if int64(row[1]+row[2]) != want || k == 2 && group >= 8 && row[3] != 50 || k == 0 && row[4] != int((state>>23)&state&1) {
						t.Fatal("instruction mismatch", j, row)
					}
				}
			}
			candidates++
		}
		if a.path[0].family() != 0 {
			helper++
		}
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(a.at)))
		a.step()
	}
	// The last group travels after the clock forecast ends. Check it
	// separately from helper 331 through the leader encounter seek.
	rng := qbrng.New(day.Seeds[330].SeededState)
	for range 51 {
		rng.Float32()
	}
	tail, err := travelWork(19, 16, routes[18], rng.State())
	if err != nil || len(tail) != 25 {
		t.Fatal("last travel", err)
	}
	for j, row := range tail {
		for k, cost := range row {
			if cost != native.Tail[4*j+k] {
				t.Fatal("last travel cost", j, k, cost, native.Tail[4*j+k])
			}
		}
	}
	if travel.travelSteps != 457 || travel.travelGroups != 18 {
		t.Fatal("incomplete travel")
	}
	for j, e := range inferred {
		if e != aPath[j] {
			t.Fatalf("mail%d travel service %d got %v want %v", n, j, e, aPath[j])
		}
	}
	// Finish the retained post-mobile services with their original work.
	a.mobile = false
	a.path = path[startIndex+len(exits):]
	for len(a.path) > 0 {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(a.at)))
		a.step()
	}
	if helper != 331 || candidates != 306 || len(dispatch) != 0 || a.interrupts != 1 {
		t.Fatalf("mail%d incomplete candidate accounting", n)
	}
}

func TestCandidateGuards(t *testing.T) {
	path := []awardService{{Function: 44, Stack: 37644, Core: 1}, {Function: 66, Core: 1}, {Function: 63, Size: 137, Core: 1}, {Function: 44, Stack: 37644, Core: 1}}
	a := startAward(path)
	if err := a.beginMobile([]byte{0, 0, 1, 0}); err == nil {
		t.Fatal("accepted negative or empty foreground work")
	}
	if err := a.beginMobile(make([]byte, len(path))); err != nil {
		t.Fatal(err)
	}
	if _, err := a.next(1, 0x3284); err != nil {
		t.Fatal(err)
	}
	if _, err := a.next(1, 0x3284); err == nil {
		t.Fatal("skipped an unresolved candidate")
	}
	if err := a.candidate(1, 1, 8, 25, [2]float32{}); err == nil {
		t.Fatal("accepted terminal path for a retry")
	}
}
