package qbmaint

import (
	"bytes"
	"fmt"
	"maps"
	"math"
	"math/bits"
	"slices"
	"testing"
)

func messageFiles(base map[string][]byte, count int, text string) map[string][]byte {
	files := maps.Clone(base)
	msg := bytes.Clone(base["YTRMSG.DAT"])
	msg = append(msg, bytes.Repeat(msg[:86], count-2)...)
	if text != "original" {
		for j := 0; j < count; j++ {
			fill := byte('A' + j)
			if text == "blank" {
				fill = ' '
			}
			for i := 12; i < 84; i++ {
				msg[j*86+i] = fill
			}
		}
	}
	files["YTRMSG.DAT"] = msg
	return files
}

func TestNovemberMessagePaths(t *testing.T) {
	runs := loadCallbacks(t, "message_paths", 25, "7e03a1bce668ba9c12374f52b7da68680010a1576fe86c2643b3dd5b857a0059")
	base := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")["14000"].Before
	p, calls := forecastInputs(t, clockControls(t))
	for key, r := range runs {
		t.Run(key, func(t *testing.T) {
			var n int64
			var count int
			var text string
			if _, err := fmt.Sscanf(key, "%d-%d-%s", &n, &count, &text); err != nil {
				t.Fatal(err)
			}
			if text == "loader" {
				checkLoaderQueue(t, n, r)
				return
			}
			files := messageFiles(base, count, text)
			got, err := predictMessageLaunch(n, files, calls, p)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.positions, r.Positions[firstTimerCall:]) || len(r.Files) != 6 || len(r.Sites) != PortCount || len(r.Work) != 2+4*count {
				t.Fatal("launch mismatch")
			}
			for _, w := range r.Work {
				actual := int(w[0])
				i := setupIndex(actual, count-2)
				cost := setupLoop(i).Core
				if cost == 0 {
					cost = p.setup[i].cost()
				}
				if cost+messageDelta(actual, count-2) != w[1]+w[2] {
					t.Fatal("instruction path", w)
				}
				checkMessageBranches(t, actual, count, w[3:])
			}
			if n == 6000 && count == 2 {
				checkLateBranches(t, r, files["YTDATA.DAT"])
			}
			for j, h := range modelNovemberHeap(count - 2) {
				want := []int64{int64(h.date), int64(h.timer), int64(h.seek)}
				if j == PortCount-1 {
					want = want[:2]
				}
				if !slices.Equal(want, r.Sites[j]) {
					t.Fatal(j+1, want, r.Sites[j])
				}
			}
			pos := slices.Delete(slices.Clone(got.positions), 359-firstTimerCall, 359-firstTimerCall+4*(count-2))
			checkForecastPorts(t, key, files["YTDATA.DAT"], n, pos, r.Ports, r.Last)
		})
	}
	for _, i := range []int{0, 12, 83, 84, 5*86 - 1} {
		f := messageFiles(base, 5, "full")
		f["YTRMSG.DAT"][i] ^= 1
		if _, err := predictMessageLaunch(6500, f, calls, p); err == nil {
			t.Fatal("changed message", i)
		}
	}
	for _, n := range []int64{6000, 6250, 6475, 6750, 7000, 14749} {
		if _, err := predictMessageLaunch(n, messageFiles(base, 5, "full"), calls, p); err == nil {
			t.Fatal("unsupported combination", n)
		}
	}
}

func checkMessageBranches(t *testing.T, i, count int, sites []int64) {
	t.Helper()
	if i == 349 && count > 2 && sites[0] != int64(16-bits.Len(uint(count*86))) {
		t.Fatal(i, sites)
	}
	if i == 350 && sites[1]*4 != messageDelta(350, count-2) {
		t.Fatal(i, sites)
	}
	if i < 354 || i%2 != 0 {
		return
	}
	current := (i - 350) / 4
	width, next := bits.Len(uint(current)), bits.Len(uint(current+1))
	shifts := 24 - next
	if current == count {
		shifts = 0
	}
	if sites[2] != int64(shifts) || sites[3] != int64(width-1) || sites[4] != boolCycle(next != width) {
		t.Fatal(i, sites)
	}
}

func checkLateBranches(t *testing.T, r callbackRun, b []byte) {
	t.Helper()
	if len(r.Writes) != 11 {
		t.Fatal("missing clock prefixes")
	}
	for j, w := range r.Writes {
		advance := r.Positions[w[0]] * 1193182 / (65536000 * 6000)
		tick := (setTicks(86399) + advance) % biosDayTicks
		prior := portSingleValue([4]byte(b[PortStart+(int(w[0])-885)/6*RecordSize+101:]))
		sites := clockSites(tick, prior, false)
		if advance != int64(40+j) || !slices.Equal(sites[:4], w[1:5]) {
			t.Fatal(w, sites)
		}
		gap := 7 - bits.Len64(uint64(tick*6553600/1193182%100))
		seconds := float64(tickSeconds(tick))
		minute := float64(float32(seconds / 60))
		_, pe := math.Frexp(prior)
		_, de := math.Frexp(minute - prior)
		want := []int64{boolCycle(gap > 0), boolCycle(gap > 0), int64(gap), 2 - boolCycle(minute*60 == seconds), int64(pe - de)}
		if !slices.Equal(w[5:], want) {
			t.Fatal(w, want)
		}
	}
}

func checkLoaderQueue(t *testing.T, n int64, r callbackRun) {
	t.Helper()
	b, err := novemberBoot(n, 60)
	if err != nil || b.shell != r.Positions[0] || b.seek != r.Positions[25] || b.copyStart != r.Positions[102] || b.video != r.Positions[120] || b.timer != r.Positions[122] {
		t.Fatal(b, err, r.Positions[102], r.Positions[120], r.Positions[122])
	}
	deadline := loaderDeadline(n, b.shell)
	if deadline != r.Work[0][0] || (deadline > r.Positions[97]) != (r.Work[0][1] == 0x209dc4) {
		t.Fatal("deadline", deadline, r.Work)
	}
	var missed []int
	if i := loaderMiss(n, b.shell, b.seek); i != 0 {
		missed = append(missed, i)
	}
	if !slices.Equal(missed, r.Missed) {
		t.Fatal("grant", missed, r.Missed)
	}
}
