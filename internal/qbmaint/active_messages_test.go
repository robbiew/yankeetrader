package qbmaint

import (
	"bytes"
	"maps"
	"slices"
	"testing"
)

func TestNovemberInputPaths(t *testing.T) {
	runs := loadCallbacks(t, "input_paths", 8, "177022dce5e5106f72730c47838657b619b8b0f66f655277c1c7f9f5198967b8")
	base := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")["14000"].Before
	p, calls := forecastInputs(t, clockControls(t))
	for key, r := range runs {
		t.Run(key, func(t *testing.T) {
			files := maps.Clone(base)
			added := 0
			switch key {
			case "n12":
				files["YTNAME.DAT"] = []byte("AAAAAAAAAAAA,Dummy,Dummy,Dummy\r\n\x1a")
			case "t200":
				news := files["YTNEWS.DAT"]
				files["YTNEWS.DAT"] = bytes.Join([][]byte{news[:len(news)-1], bytes.Repeat([]byte("X"), 200), []byte("\r\n\x1a")}, nil)
			default:
				added = int(key[1] - '0')
				msg := files["YTRMSG.DAT"]
				files["YTRMSG.DAT"] = append(bytes.Clone(msg), bytes.Repeat(msg[:86], added)...)
			}
			got, err := predictNovemberFiles(files, calls, p)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.positions, r.Positions[firstTimerCall:]) || len(r.Files) != 6 || len(r.Sites) != PortCount || len(r.Work) != firstDateCall-firstTimerCall+4*added {
				t.Fatal("launch mismatch")
			}
			for j, w := range r.Work {
				actual := firstTimerCall + j
				i := setupIndex(actual, added)
				cost := setupLoop(i).Core
				if cost == 0 {
					cost = p.setup[i].cost()
				}
				cost += messageDelta(actual, added)
				if w[0] != got.costs[j].Function || cost != w[1] {
					t.Fatalf("setup %d got %d %d want %v", actual, got.costs[j].Function, cost, w)
				}
			}
			for j, h := range modelNovemberHeap(added) {
				want := []int64{int64(h.date), int64(h.timer), int64(h.seek)}
				if j == PortCount-1 {
					want = want[:2]
				}
				if !slices.Equal(want, r.Sites[j]) {
					t.Fatal(j+1, want, r.Sites[j])
				}
			}
			// Strip only the inserted quartets to use the base clock indices.
			pos := slices.Delete(slices.Clone(got.positions), 359-firstTimerCall, 359-firstTimerCall+4*added)
			checkForecastPorts(t, key, base["YTDATA.DAT"], 14750, pos, r.Ports, r.Last)
		})
	}
	files := maps.Clone(base)
	for _, b := range [][]byte{nil, make([]byte, 3*86), append(bytes.Clone(base["YTRMSG.DAT"]), make([]byte, 86)...), bytes.Repeat(base["YTRMSG.DAT"], 5)} {
		files["YTRMSG.DAT"] = b
		if _, err := predictNovemberFiles(files, calls, p); err == nil {
			t.Fatal("invalid message file")
		}
	}
	files["YTNAME.DAT"] = []byte("AAAAAAAAAAAA,Dummy,Dummy,Dummy\r\n\x1a")
	msg := base["YTRMSG.DAT"]
	files["YTRMSG.DAT"] = append(bytes.Clone(msg), msg[:86]...)
	if _, err := predictNovemberFiles(files, calls, p); err == nil {
		t.Fatal("combined variants")
	}
	files["YTNAME.DAT"] = base["YTNAME.DAT"]
	files["YTRMSG.DAT"] = base["YTRMSG.DAT"]
	files["YTNEWS.DAT"] = append(bytes.Clone(base["YTNEWS.DAT"]), 'X')
	if _, err := predictNovemberFiles(files, calls, p); err == nil {
		t.Fatal("data after EOF")
	}
}
