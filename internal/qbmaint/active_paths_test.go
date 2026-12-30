package qbmaint

import (
	"math/bits"
	"reflect"
	"testing"
)

func guestPaths(t *testing.T) map[string]callbackRun {
	t.Helper()
	return loadCallbacks(t, "guest_paths", 2, "2bdbd74e7c4266ec691854bef758214150ac89f89a8c0bc2124c42c04f9a49b0")
}

func TestNovemberGuestPaths(t *testing.T) {
	runs := guestPaths(t)
	ref := runs["14750-60-empty"]
	for key, r := range runs {
		if len(r.Footprints) != 206 || len(r.Work) != 17 || len(r.Writes) != 20 || len(r.Files) != 6 ||
			!reflect.DeepEqual(r.Footprints, ref.Footprints) || !reflect.DeepEqual(r.Writes, ref.Writes) || !reflect.DeepEqual(r.Work, ref.Work) {
			t.Fatal(key, "inconsistent paths")
		}
		var before, display int64
		for i := 25; i < 122; i++ {
			cost := r.Footprints[i].cost()
			if cost <= 0 {
				t.Fatal(i)
			}
			switch {
			case i < 102:
				before += cost
			case i < 120:
				display += cost
			case i == 120 && cost != 671, i == 121 && cost != 316:
				t.Fatal(i, cost)
			}
		}
		// The observed corrections outside the REP handler are two
		// refunds at 97 and a refund at 102. Scheduler losses are separate.
		if before+71*4*4-2 != loaderBeforeCopy(0) || display-1 != loaderDisplay(0, 0) {
			t.Fatal(key, before, display)
		}
		for _, x := range r.Writes {
			port := int(x[0]-887)/6 + 1
			path := novemberWrite(port)
			if x[1] != path.first || x[2] != path.first+474 || x[3] != path.first+945 || x[7]+x[8] != path.cost || x[4] != 612+x[6] {
				t.Fatal(key, port, x, path)
			}
			if port > 1 && x[5] != writeAlignment(bits.Len(uint(port))-1) || x[6] != writeAlignment(12-bits.Len(uint(port+1))) {
				t.Fatal(port, x)
			}
		}
		for _, x := range r.Work {
			index := int(x[0]) - firstDateCall
			step := novemberHeap[index/6]
			var costs []int64
			switch index % 6 {
			case 0:
				costs = step.extra[:6]
			case 1:
				costs = step.extra[6:18]
			case 5:
				costs = step.extra[18:]
			default:
				t.Fatal(x)
			}
			if len(x) != len(costs)+1 {
				t.Fatal(key, x)
			}
			for j, cost := range costs {
				if x[j+1] != 27+cost {
					t.Fatal(key, index/6+1, j, x[j+1], cost)
				}
			}
		}
	}
}

func TestNovemberPathAccounting(t *testing.T) {
	path := instructionPath{Visits: [][2]int64{{1, 10}, {3, 4}}, Repeats: []int64{0, 1, 7}}
	if path.cost() != 27 {
		t.Fatal(path.cost())
	}
	for _, invalid := range []instructionPath{
		{Visits: [][2]int64{{2, 1}, {2, 4}}},
		{Visits: [][2]int64{{1, 1}}, Repeats: []int64{5, 6}},
		{Visits: path.Visits, Repeats: []int64{-1}},
		{Visits: path.Visits, Repeats: []int64{65536}},
	} {
		if invalid.cost() != 0 {
			t.Fatal(invalid)
		}
	}
}
