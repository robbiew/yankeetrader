package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestAwardWorkDOS(t *testing.T) {
	data, err := os.ReadFile("testdata/pursuit_checks.gz")
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	raw, err := io.ReadAll(r)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "2e94b9a598c6b6b977092668cdcc56d6a3d724ac106b6058a9ed7854cfb520a4" {
		t.Fatal("changed award checks", err)
	}
	programs, err := awardPrograms()
	if err != nil {
		t.Fatal(err)
	}
	controls := deletionTraces[candidateObservation](t, "candidate_paths", "135321285c196b6997650e755ef567f308dde6284dd9a4133947a1b46487b3a1", 8)
	total, retries := 0, 0
	for _, n := range []int{0, 50, 10, 24, 39, 11, 37, 43} {
		var path []awardService
		switch n {
		case 0:
			path = programs[:42146]
		case 50:
			path = programs[42146:]
		default:
			end := (42146 + 6*n) * 12
			path, err = decodeAwardWork(raw[:end])
			if err != nil {
				t.Fatal(err)
			}
			raw = raw[end:]
		}
		// Replay each run's own work independently. The digest covers every
		// DOS entry including the seeks and reads inside each retry.
		h := sha256.New()
		a := startAward(path)
		helpers, local := 0, 0
		for i, e := range path {
			h.Write(binary.LittleEndian.AppendUint32(nil, uint32(a.at)))
			if e.family() != 0 {
				helpers++
				if i+3 < len(path) && path[i+1].Function == 66 && path[i+2].Function == 63 && path[i+2].Size == 137 && path[i+3].family() != 0 {
					local++
				}
			}
			a.step()
		}
		if helpers != 331 || local != 288 || !bytes.Equal(h.Sum(nil), raw[:32]) {
			t.Errorf("mail%d service positions, helpers %d, retries %d", n, helpers, local)
		}
		h.Reset()
		checkCandidateWork(t, n, path, controls[fmt.Sprintf("mail%d", n)], h)
		if !bytes.Equal(h.Sum(nil), raw[:32]) {
			t.Errorf("mail%d rescheduled positions", n)
		}
		raw = raw[32:]
		total += len(path)
		retries += local
	}
	if len(raw) != 0 {
		t.Fatal("unused checks")
	}
	t.Log(total, "service positions,", retries, "retry intervals")
}

func TestAwardWorkGuard(t *testing.T) {
	if _, err := decodeAwardWork([]byte{1}); err == nil {
		t.Fatal("partial row accepted")
	}
	for _, path := range [][]awardService{nil, {{Function: 44, Stack: 37642, Core: 1}}} {
		if _, err := startAward(path).next(1, 0); err == nil {
			t.Fatal("missing or mismatched helper")
		}
	}
}

// Hold the guest work fixed and vary only the available grant. A draw
// clips the read delay, while a millisecond also clips the byte debit.
func TestAwardWorkClipping(t *testing.T) {
	read := awardService{Function: 63, Size: 137, Core: 100}
	cursor := awardService{Function: 64, Size: 1, Core: 190, Cursor: 128}
	for _, tc := range []struct {
		start int64
		row   awardService
		want  int64
	}{
		{15_900_000, read, 1953 + 548 + 100},
		{15_999_900, read, 100 + 100},
		{21_560_261, read, 100 + 548 + 100},
		{21_560_129, cursor, 4 + 100 + 190},
	} {
		a := startAward([]awardService{tc.row})
		a.at = tc.start
		a.step()
		if got := a.at - tc.start; got != tc.want {
			t.Errorf("start %d: got %d want %d", tc.start, got, tc.want)
		}
	}
}
