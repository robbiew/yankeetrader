package qbmaint

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"testing"
)

func propagationControls(t *testing.T) map[string]callbackRun {
	return loadCallbacks(t, "propagation", 9, "7f1d4ee5907c7e347f2ca0ed8210d3787c09840be4308584ecce7c77ef9c5c44")
}

func TestNovemberBootDOS(t *testing.T) {
	seen := map[[2]int]bool{}
	check := func(n, l int, pos []int64) {
		t.Helper()
		b, err := novemberBoot(int64(n), l)
		timer, e := EstimateNovemberBoot(n, l)
		if err != nil || e != nil || timer != pos[122] {
			t.Fatal(n, l, timer, pos[122], err, e)
		}
		for i, v := range map[int]int64{0: b.shell, 6: b.mount, 8: b.exit, 9: b.date, 13: b.exec, 14: b.loader, 23: b.read, 25: b.seek, 120: b.video, 122: b.timer} {
			if pos[i] != v {
				t.Fatalf("%d/%d call %d got %d want %d", n, l, i, v, pos[i])
			}
		}
		seen[[2]int{n, l}] = true
	}
	keyed := func(key string, pos []int64) {
		var n, l int
		if _, err := fmt.Sscanf(key, "%d-%d", &n, &l); err != nil {
			t.Fatal(err)
		}
		check(n, l, pos)
	}
	for n, r := range ordinaryControls(t) {
		check(n, 60, r.Positions)
	}
	for key, calls := range launchControls(t).Rows {
		var pos []int64
		for _, c := range calls {
			pos = append(pos, c.position())
		}
		keyed(key, pos)
	}
	for key, r := range queueControls(t) {
		if len(r.Positions) > 0 {
			keyed(key, r.Positions)
		}
	}
	for key, r := range callbackControls(t) {
		if len(r.Positions) > 0 {
			keyed(key, r.Positions)
		}
	}
	for key, r := range resumeControls(t) {
		var pos []int64
		for _, e := range r.Events {
			pos = append(pos, (e[1]+1)*e[4]-e[2]-e[3])
		}
		keyed(key, pos)
	}
	for key, r := range propagationControls(t) {
		if len(r.Positions) == 0 {
			continue
		}
		if len(r.Files) != 6 || len(r.Writes) == 0 {
			t.Fatal(key)
		}
		keyed(key, r.Positions)
	}
	if len(seen) != 117 {
		t.Fatal("unique launches", len(seen))
	}
}

// Negative control for replayNovemberGuest. Starting the scan without
// processing pre-scan debits reproduces the original 28 differences.
func TestNovemberPropagationDOS(t *testing.T) {
	runs := callbackControls(t)
	maps.Copy(runs, loadCallbacks(t, "callbacks_held", 2, "1881989d3764dc8270be793e445cd53d768cfdf84c1a7353296a53867935283c"))
	for key, row := range propagationControls(t) {
		if len(row.Entries) > 0 {
			runs[key] = row
		}
	}
	count, drift := 0, 0
	for key, ref := range resumeControls(t) {
		row := runs[key]
		n := ref.Events[0][4]
		pos := make([]int64, 1998)
		for j := range pos {
			e := ref.Events[887+6*(j/2)+2*(j%2)]
			pos[j] = (e[1]+1)*n - e[2] - e[3]
		}
		free, err := propagateNovember(n, pos, nil)
		if err != nil {
			t.Fatal(key, err)
		}
		var seeded []novemberDispatch
		for j, r := range free {
			e := ref.Events[887+6*(j/2)+2*(j%2)]
			if !slices.Equal([]int64{r.tick, r.cycles, r.left}, e[len(e)-3:]) {
				t.Fatal(key, j, "dispatch", r, e[len(e)-3:])
			}
			if len(row.Entries) == 0 {
				continue
			}
			q := row.Entries[j]
			var nodes []NovemberEvent
			for _, v := range q.Nodes {
				nodes = append(nodes, NovemberEvent{v.Handler, queueTime(t, v.Time)})
			}
			if j == 0 {
				if len(row.Entries) != 1998 || !maps.Equal(row.Files, ref.Files) {
					t.Fatal(key)
				}
				seeded, err = propagateNovember(n, pos, &novemberPIC{done: q.Done, nodes: nodes})
				if err != nil {
					t.Fatal(key, err)
				}
			} else {
				count++
			}
			s := seeded[j]
			want, err := NovemberDeadline(n, r.cycles+r.left, q.Done, nodes)
			if err != nil || s.deadline != want {
				t.Fatal(key, j, s.deadline, want, err)
			}
			if s.done != q.Done || !slices.Equal(s.nodes, nodes) || s.tick != r.tick || s.cycles != r.cycles || s.left != r.left {
				t.Fatal(key, j, s, nodes)
			}
			if r.done != q.Done {
				t.Fatal(key, j, "scanline")
			}
			if !slices.Equal(r.nodes, nodes) {
				drift++
				if len(r.nodes) != len(nodes) {
					t.Fatal(key, j)
				}
				for a, node := range nodes {
					if node != r.nodes[a] && (node.Handler != drawLine || r.nodes[a].Handler != drawLine || math.Abs(node.Time-r.nodes[a].Time) > 1e-14) {
						t.Fatal(key, j, node, r.nodes[a])
					}
				}
			}
		}
	}
	if count != 15976 || drift != 28 {
		t.Fatal("propagated", count, "cold queue mismatches", drift)
	}
}

func TestNovemberPropagationLimits(t *testing.T) {
	for _, x := range [][2]int{{9999, 60}, {15001, 60}, {10000, 35}, {10000, 68}} {
		if got, err := EstimateNovemberBoot(x[0], x[1]); got != 0 || err == nil {
			t.Fatal(x)
		}
	}
	pos := make([]int64, 1998)
	for i := range pos {
		pos[i] = int64(10001 + i*1000)
	}
	for _, bad := range []int64{0, 9999, 10547, 20000000} {
		pos[1] = bad
		if got, err := propagateNovember(10000, pos, nil); got != nil || err == nil {
			t.Fatal(bad)
		}
	}
}
