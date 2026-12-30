package qbmaint

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestNovemberGuestDOS(t *testing.T) {
	runs := loadCallbacks(t, "guest_cost", 8, "4a6c086ad5e28bab15856d36f6a43ade4e47e342a026f2d04782ff05fadac0fe")
	prior := resumeControls(t)
	queues := callbackControls(t)
	maps.Copy(queues, loadCallbacks(t, "callbacks_held", 2, "1881989d3764dc8270be793e445cd53d768cfdf84c1a7353296a53867935283c"))
	for k, v := range propagationControls(t) {
		if len(v.Entries) > 0 {
			queues[k] = v
		}
	}
	controls := clockControls(t)
	for key, row := range runs {
		profile := clockInputs(t, controls, key)
		if !maps.Equal(controls[key].Files, row.Files) {
			t.Fatal(key)
		}
		ref, q := prior[key], queues[key]
		var n int64
		var length int
		if _, err := fmt.Sscanf(key, "%d-%d", &n, &length); err != nil || len(q.Entries) != 1998 || !maps.Equal(row.Files, ref.Files) {
			t.Fatal(key, err)
		}
		work := make([]guestWork, len(row.Work))
		for i, x := range row.Work {
			if len(x) != 4 {
				t.Fatal(key, i)
			}
			work[i] = guestWork{x[0], x[1], x[2], x[3]}
		}
		if _, err := replayNovemberGuest(n, length, work, profile); err != nil {
			t.Fatal(key, err)
		}
		badProfile := profile
		badProfile.setup = maps.Clone(profile.setup)
		changed := badProfile.setup[firstTimerCall]
		changed.Visits = slices.Clone(changed.Visits)
		changed.Visits[0][1]++
		badProfile.setup[firstTimerCall] = changed
		if out, err := replayNovemberGuest(n, length, work, badProfile); err == nil || out.positions != nil {
			t.Fatal(key, "accepted changed setup")
		}
		badProfile = profile
		badProfile.ports = slices.Clone(profile.ports)
		badProfile.ports[49] ^= 1
		if out, err := predictNovemberGuest(n, length, work, badProfile); err == nil || out.positions != nil {
			t.Fatal(key, "accepted changed inventory")
		}
		// No interval receives its observed elapsed core cost.
		for i := range work {
			work[i].Core = 0
		}
		got, err := replayNovemberGuest(n, length, work, profile)
		if err != nil {
			t.Fatal(key, err)
		}
		if len(got.positions) != 6758 || len(got.dispatches) != 1998 {
			t.Fatal(key)
		}
		for j, pos := range got.positions {
			i := firstTimerCall + j
			e := ref.Events[i]
			if want := (e[1]+1)*n - e[2] - e[3]; pos != want {
				t.Fatal(key, i, pos, want)
			}
		}
		for j, d := range got.dispatches {
			e := ref.Events[887+6*(j/2)+2*(j%2)]
			if !slices.Equal([]int64{d.tick, d.cycles, d.left}, e[len(e)-3:]) {
				t.Fatal(key, j, "dispatch")
			}
			var nodes []NovemberEvent
			for _, v := range q.Entries[j].Nodes {
				nodes = append(nodes, NovemberEvent{v.Handler, queueTime(t, v.Time)})
			}
			if d.done != q.Entries[j].Done || !slices.Equal(d.nodes, nodes) {
				t.Fatal(key, j, "entry queue", d.nodes, nodes)
			}
			want, err := NovemberDeadline(n, d.cycles+d.left, d.done, nodes)
			if err != nil || want != d.deadline {
				t.Fatal(key, j, d.deadline, want, err)
			}
		}
		for _, i := range []int{
			0,
			firstWriteCall - 1 - firstTimerCall, // unexpected I/O on the first write seek
			firstWriteCall - firstTimerCall,
			firstWriteCall + 2 - firstTimerCall,
		} {
			bad := slices.Clone(work)
			switch i {
			case 0:
				bad[i].Core = 1
			case firstWriteCall - firstTimerCall:
				bad[i].Bytes--
			default:
				bad[i].IO++
			}
			if out, err := replayNovemberGuest(n, length, bad, profile); err == nil || out.positions != nil {
				t.Fatal(key, i, "accepted corrupted work")
			}
		}
	}
}
