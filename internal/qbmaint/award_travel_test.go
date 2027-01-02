package qbmaint

import (
	"fmt"
	"reflect"
	"testing"
)

type awardTravelObservation struct {
	Cursors    [][3]int
	Routes     [][]int
	Tail       []uint32
	CursorWork int
}

func travelControls(t *testing.T) map[string]awardTravelObservation {
	return deletionTraces[awardTravelObservation](t, "award_travel", "f2e3817d1e708b71bfb7a8d0144abe8a48313ccdae0b6c763e48970331980bd1", 4)
}

func TestAwardHeapDOS(t *testing.T) {
	controls := travelControls(t)
	for _, n := range []int{0, 1, 2, 50} {
		trace := controls[fmt.Sprintf("mail%d", n)]
		if len(trace.Cursors) != PortCount || len(trace.Routes) != 19 || !reflect.DeepEqual(trace.Routes, controls["mail0"].Routes) {
			t.Fatal(n, "bad trace")
		}
		if len(trace.Tail) != 100 || !reflect.DeepEqual(trace.Tail, controls["mail0"].Tail) {
			t.Fatal("changed final travel")
		}
		path, err := awardPath(n)
		if err != nil {
			t.Fatal(err)
		}
		a := startAward(path)
		for len(a.path) > 3 && a.path[3].family() == 0 {
			a.step()
		}
		e := a.path[0]
		a.transfer(e)
		a.runCore(e.Cursor)
		_, left := a.queue.enter(awardRate, a.at)
		if int(e.Core)+int(boolCycle(left <= 4*(awardRate/1365))) != trace.CursorWork {
			t.Fatal(n, "final cursor restart")
		}
		for j, h := range awardHeap(n) {
			if got := [3]int{h.date, h.timer, h.seek}; got != trace.Cursors[j] {
				t.Fatalf("mail%d port %d got %x want %x", n, j+1, got, trace.Cursors[j])
			}
		}
	}
}

func TestAwardTravelGuards(t *testing.T) {
	for _, route := range [][]int{nil, {0}, {3001}} {
		if _, err := travelWork(1, 6, route, 1); err == nil {
			t.Fatal("accepted invalid route", route)
		}
	}
	path := []awardService{{Function: 66, Stack: 37602}, {Function: 63, Stack: 37610, Size: 137}, {Function: 66, Stack: 37606}, {Function: 63, Stack: 37614, Size: 137}}
	a := awardExecution{path: append(path, path...)}
	if a.travel(1, 6, []int{712}, 1) == nil {
		t.Fatal("accepted extra sector")
	}
	a.path = path
	path[3].Size = 136
	if a.travel(1, 6, []int{712}, 1) == nil {
		t.Fatal("accepted partial read")
	}
}
