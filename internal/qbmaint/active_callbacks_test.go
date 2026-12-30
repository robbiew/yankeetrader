package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"testing"
)

type callbackRun struct {
	Following  string
	Footprints map[int]instructionPath
	Paths      []struct {
		Cost       int64
		IRQ, Spans []int64
	}

	Mail        string
	InputMail   string `json:"input_mail"`
	Ports, Last string
	FinalDate   []int64 `json:"final_date"`
	Sites       [][]int64
	Missed      []int
	Work        [][]int64
	Heads       [][]string
	Files       map[string]string
	Positions   []int64
	Writes      [][]int64
	Entries     []struct {
		Done, Lines     int
		Interval, Frame string
		Nodes           []struct {
			Handler uint32
			Arg     int
			Time    string
		}
	}
}

func callbackControls(t *testing.T) map[string]callbackRun {
	t.Helper()
	return loadCallbacks(t, "callbacks", 11, "6a83f096b210550a1c3d70576535699ac507fe79de1954e2a06162d7cfeeb2bb")
}

func loadCallbacks(t *testing.T, name string, count int, hash string) map[string]callbackRun {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	runs, err := decodeCallbacks(b, hash)
	if err != nil || len(runs) != count {
		t.Fatal(name, err, len(runs))
	}
	return runs
}

func decodeCallbacks(b []byte, hash string) (map[string]callbackRun, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	raw, err := io.ReadAll(z)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != hash {
		return nil, fmt.Errorf("changed callback observations")
	}
	var runs map[string]callbackRun
	if err = json.Unmarshal(raw, &runs); err != nil {
		return nil, err
	}
	return runs, nil
}

func TestNovemberCallbackCompression(t *testing.T) {
	raw := []byte(`{"example":{}}`)
	digest := fmt.Sprintf("%x", sha256.Sum256(raw))
	for _, level := range []int{gzip.NoCompression, gzip.BestCompression} {
		var b bytes.Buffer
		w, err := gzip.NewWriterLevel(&b, level)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		if rows, err := decodeCallbacks(b.Bytes(), digest); err != nil || len(rows) != 1 {
			t.Fatal(level, err)
		}
		if _, err := decodeCallbacks(b.Bytes(), "wrong"); err == nil {
			t.Fatal("bad digest")
		}
		if _, err := decodeCallbacks(b.Bytes()[:b.Len()-1], digest); err == nil {
			t.Fatal("missing trailer")
		}
	}
}

func TestNovemberMountIOAnchor(t *testing.T) {
	for _, target := range []int{52, 54} {
		if _, err := EstimateNovemberMountIO(15000, 52, target, 115089, 115090, 119634, 188683); err == nil {
			t.Fatal("invalid exit accepted", target)
		}
	}
	if got, err := EstimateNovemberMountIO(15000, 52, 52, 104178, 115090, 119634, 188683); err != nil || got != 188683 {
		t.Fatal(got, err)
	}
}

func TestNovemberCallbackDOS(t *testing.T) {
	runs, queues, prior := callbackControls(t), queueControls(t), resumeControls(t)
	held := loadCallbacks(t, "callbacks_held", 2, "1881989d3764dc8270be793e445cd53d768cfdf84c1a7353296a53867935283c")
	for key, row := range held {
		runs[key] = row
		queues[key] = queueRun{Heads: row.Heads}
	}
	changed := 0
	for _, key := range []string{"14750-60-empty", "13311-54-quarter", "13312-54-quarter", "10000-37-half", "15000-52-empty", "14625-55-quarter"} {
		r, q, ref := runs[key], queues[key], prior[key]
		if len(q.Heads) != 1998 || len(r.Entries) != 1998 || !maps.Equal(r.Files, ref.Files) {
			t.Fatal(key)
		}
		for j, row := range r.Entries {
			if len(q.Heads[j]) != 2 || row.Lines != 400 || row.Frame != "60abd1b53f892c40" || row.Interval != "9e0b57792145a03f" || len(row.Nodes) == 0 || row.Nodes[0].Time != q.Heads[j][0] {
				t.Fatal(key, j)
			}
			e := ref.Events[887+6*(j/2)+2*(j%2)]
			_, budget, err := NovemberResume(e[4], e[1], e[2], e[3], e[0] == 63)
			if err != nil {
				t.Fatal(err)
			}
			var nodes []NovemberEvent
			for _, event := range row.Nodes {
				if event.Arg != 0 {
					t.Fatal(key, j, "callback argument")
				}
				nodes = append(nodes, NovemberEvent{event.Handler, queueTime(t, event.Time)})
			}
			got, err := NovemberDeadline(e[4], budget, row.Done, nodes)
			if err != nil || math.Float64bits(got) != math.Float64bits(queueTime(t, q.Heads[j][1])) {
				t.Fatal(key, j, got, err)
			}
			if got != nodes[0].Time {
				changed++
			}
			cycles, left, err := NovemberQueueSplit(e[4], budget, got)
			if err != nil || cycles != e[len(e)-2] || left != e[len(e)-1] {
				t.Fatal(key, j, cycles, left, err)
			}
		}
	}
	if changed != 9974 {
		t.Fatal(changed)
	}
}

func TestNovemberCallbackLimits(t *testing.T) {
	events := []NovemberEvent{{drawLine, 0}, {verticalTimer, 1.5}, {pitTimer, 4}}
	if got, err := NovemberDeadline(10000, 10000, 399, events); err != nil || got != 1.5 {
		t.Fatal(got, err)
	}
	for _, bad := range [][]NovemberEvent{nil, events[:2], {events[1], events[0], events[2]}, {{0, 0}, events[1], events[2]}, {{drawLine, math.NaN()}, events[1], events[2]}, {events[0], events[0], events[1], events[2]}} {
		if _, err := NovemberDeadline(10000, 10000, 399, bad); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestNovemberCursorDOS(t *testing.T) {
	runs, queues, prior := callbackControls(t), queueControls(t), resumeControls(t)
	for _, key := range []string{"14875-49-mixed", "15000-51-empty", "15000-52-empty", "15000-53-empty", "15000-54-empty", "15000-55-empty", "15000-56-empty"} {
		var n, length int
		if _, err := fmt.Sscanf(key, "%d-%d-", &n, &length); err != nil {
			t.Fatal(err)
		}
		r := runs[key]
		p := r.Positions
		rate := int64(n)
		if len(r.Writes) != 216 || len(p) != 6880 || len(r.Files) != 6 {
			t.Fatal(key)
		}
		if old, ok := queues[key]; ok && (!slices.Equal(old.Positions, p) || !maps.Equal(old.Files, r.Files)) {
			t.Fatal("changed control", key)
		}
		at := p[8]
		for j, x := range r.Writes {
			if j%4 == 0 {
				at += cursorGap(j / 4)
			}
			if len(x) != 8 || x[0] != 1 || x[1] != 0x3d4+int64(j%2) || (x[2]+1)*rate-x[3]-x[4] != at || x[5] != x[2] || x[4] != x[7] {
				t.Fatal(key, j, x)
			}
			debit := min((rate-at%rate)%rate, rate/1365)
			if x[3]-x[6] != debit {
				t.Fatal(key, j, debit, x)
			}
			at += debit
		}
		if at+5 != p[9] || novemberDateCall(rate, p[8]) != p[9] {
			t.Fatal(key, at, p[9])
		}
		if n == 15000 {
			old := prior["15000-52-empty"]
			pos := func(i int) int64 { v := old.Events[i]; return (v[1]+1)*rate - v[2] - v[3] }
			timer, err := EstimateNovemberMountIO(n, 52, length, pos(8), pos(13), pos(23), pos(122))
			if err != nil || timer != p[122] {
				t.Fatal(key, timer, p[122], err)
			}
		}
	}
}
