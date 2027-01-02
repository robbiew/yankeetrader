package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"
)

func TestAwardHiringControls(t *testing.T) {
	raw, err := os.ReadFile("testdata/hiring_controls.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "c6a6d01917f7aee8eb85f438824e2c9340ece9766be61cda60908898066b55e2" {
		t.Fatal(err, "control digest")
	}
	var trace struct {
		Boards   map[string]map[string]string
		Controls map[string]struct {
			Before, After map[string]string
			Tail          [][2]int
		}
	}
	if err := json.Unmarshal(raw, &trace); err != nil {
		t.Fatal(err)
	}
	base := readObservations(t, "award_309", "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a")["309"].Before
	for _, tc := range [][2]int{{90, 0}, {1000, 0}, {200, 0}, {900, 0}, {100, 1}, {100, 10}, {100, 50}, {100, 100}} {
		b, n := tc[0], tc[1]
		key := fmt.Sprintf("%d-%d", b, n)
		t.Run(key, func(t *testing.T) {
			before := maps.Clone(base)
			w := bytes.Clone(base["YTDATA.DAT"])
			before["YTDATA.DAT"] = w
			put := func(offset, value int) { v := encode(value); copy(w[offset:], v[:]) }
			put(treasuryOffset, b)
			if n > 0 {
				put(3049*RecordSize+81, n)
				put(3049*RecordSize+85, 44)
			}
			check := func(files map[string][]byte, digests map[string]string) {
				if len(files) != 6 || len(digests) != 6 {
					t.Fatal("file count")
				}
				for name, data := range files {
					if fmt.Sprintf("%x", sha256.Sum256(data)) != digests[name] {
						t.Error("mismatch", name)
					}
				}
			}
			want := trace.Controls[key]
			check(before, want.Before)
			if got, err := ReplayDeletionChain(before); err == nil || got != nil {
				t.Fatal("experimental control admitted")
			}
			row, err := activeDay(before, 309, activeHireControl)
			if err != nil {
				t.Fatal(err)
			}
			check(row.Files, want.After)
			news := row.Files["YTNEWS.DAT"]
			if bytes.Contains(news, []byte("belonging to T  joined the mercs!")) != (n == 1 || n == 10) {
				t.Fatal("desertion outcome")
			}
			if bytes.Contains(news, []byte("government has hired")) != (b >= 100) {
				t.Fatal("hiring threshold")
			}
			if b == 1000 {
				for strength := 97338; strength <= 97343; strength++ {
					put((50+2368)*RecordSize+81, strength)
					holdout, err := activeDay(before, 309, activeHireControl)
					if err != nil {
						t.Fatal(strength, err)
					}
					check(holdout.Files, trace.Boards[fmt.Sprint(strength)])
				}
			}
			if len(row.Seeds) != 331+len(want.Tail) {
				t.Fatal(len(row.Seeds))
			}
			for i, c := range want.Tail {
				clock := row.Seeds[i+331].Clock
				if (c[0] != 37644 && c[0] != 37642) || clock.Family != (37646-c[0])/2 || clock.Timer != portSingleBytes(tickSeconds(int64(c[1]))) {
					t.Fatal(i, c, clock)
				}
			}
		})
	}
}

func TestAwardHiringBounds(t *testing.T) {
	base := readObservations(t, "award_309", "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a")["309"].Before
	for _, tc := range [][3]int{{300, 0, 0}, {200, 1, 44}, {100, 1, 4}, {100, 11, 44}} {
		before := maps.Clone(base)
		w := bytes.Clone(base["YTDATA.DAT"])
		before["YTDATA.DAT"] = w
		for offset, n := range map[int]int{treasuryOffset: tc[0], 3049*RecordSize + 81: tc[1], 3049*RecordSize + 85: tc[2]} {
			v := encode(n)
			copy(w[offset:], v[:])
		}
		if row, err := activeDay(before, 309, activeHireControl); err == nil || row.Files != nil {
			t.Fatal("accepted unsupported hire", tc)
		}
	}
}
