package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"sync"
)

// Two observed service paths, with no BIOS ticks, positions or I/O delays.
// Only the award profile uses them. The intermediate runs are test data.
//
//go:embed pursuit_work.gz
var awardWorkData []byte

// Each row records DOS function, returned bytes, stack site, normal-core
// cycles and (when present) the offset of the four cursor writes.
type awardService struct {
	Function, Size uint8
	Stack          uint16
	Core, Cursor   uint32
}

func decodeAwardWork(raw []byte) ([]awardService, error) {
	if len(raw)%12 != 0 {
		return nil, fmt.Errorf("partial award service")
	}
	rows := make([]awardService, len(raw)/12)
	if err := binary.Read(bytes.NewReader(raw), binary.LittleEndian, rows); err != nil {
		return nil, err
	}
	return rows, nil
}

var awardPrograms = sync.OnceValues(func() ([]awardService, error) {
	r, err := gzip.NewReader(bytes.NewReader(awardWorkData))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(raw) != (42146+42446)*12 || fmt.Sprintf("%x", sha256.Sum256(raw)) != "28ce89cd0173573231dfabba97a4841c26d693b371fc588acab88a2731ebe0f1" {
		return nil, fmt.Errorf("changed award service paths")
	}
	return decodeAwardWork(raw)
})

// Repeat the retained message quartet and the deletion scan pair. The
// last record exits each loop through a different path. Use the nearer
// endpoint for port work, then the original mobile path for every case.
func awardPath(extra int) ([]awardService, error) {
	if extra < 0 || extra > 50 {
		return nil, fmt.Errorf("unsupported award mail workload")
	}
	rows, err := awardPrograms()
	if err != nil {
		return nil, err
	}
	base, long := rows[:42146], rows[42146:]
	if extra == 0 {
		return base, nil
	}
	const (
		retain  = 246   // write of last original message
		cleanup = 6982  // write during ownership cleanup
		port    = 7240  // first port TIMER
		mobile  = 16617 // first mobile TIMER
		shift   = 4 * 50
		total   = shift + 2*50
	)
	out := make([]awardService, 0, len(base)+6*extra)
	out = append(out, long[:retain]...)
	for range extra {
		out = append(out, long[retain:retain+4]...)
	}
	out = append(out, long[retain+shift])
	out = append(out, base[retain+1:cleanup]...)
	first := cleanup + shift
	out = append(out, long[first:first+2]...)
	for i := 1; i < extra; i++ {
		out = append(out, long[first+2:first+4]...)
	}
	out = append(out, long[cleanup+total])
	out = append(out, base[cleanup+1:port]...)
	if extra <= 50-extra {
		out = append(out, base[port:mobile]...)
	} else {
		out = append(out, long[port+total:mobile+total]...)
	}
	return append(out, base[mobile:]...), nil
}

const awardRate int64 = 2_000_000

type awardExecution struct {
	queue                           novemberPIC
	at                              int64
	path                            []awardService
	report                          int64
	last                            uint8
	mobile, pending                 bool
	extra                           int
	candidates, retries, interrupts int
}

func startAward(path []awardService) *awardExecution {
	b := launchNovember(awardRate, 60)
	p := novemberVideoQueue()
	// The loader callback remains pending at the first application TIMER.
	p.nodes = append([]NovemberEvent{{0x209dc4, float64(loaderDeadline(awardRate, b.shell))/float64(awardRate) - float64(p.tick)}}, p.nodes...)
	return &awardExecution{queue: p, at: b.timer, path: path, extra: (len(path) - 42146) / 6}
}

// Debit actual transfer bytes and independently clip external port I/O
// to the current PIC grant. Core work already includes decoder restarts
// and interrupt service on the source path.
func (a *awardExecution) step() {
	e := a.path[0]
	a.path = a.path[1:]
	if a.mobile {
		a.mobileStep(e)
		return
	}
	a.transfer(e)
	if e.Cursor != 0 {
		_, left := a.queue.enter(awardRate, a.at+int64(e.Cursor))
		a.at += min(left, 4*(awardRate/1365))
	}
	a.at += int64(e.Core)
}

func (a *awardExecution) transfer(e awardService) {
	if a.last == 62 && e.Function == 64 && e.Size == 1 && e.Stack == 37598 {
		a.report = a.at
	}
	a.last = e.Function
	if e.Function == 63 || e.Function == 64 {
		used, left := a.queue.enter(awardRate, a.at)
		debit := 4 * int64(e.Size)
		if e.Function == 63 {
			debit += min(left, awardRate/1024)
		}
		a.at += min(awardRate-used, debit)
	}
}

func (e awardService) family() int {
	if e.Function == 44 {
		switch e.Stack {
		case 37644:
			return 1
		case 37642:
			return 2
		}
	}
	return 0
}

func (a *awardExecution) next(family int, caller uint16) (int64, error) {
	if a.pending {
		return 0, fmt.Errorf("unconsumed pursuit retry")
	}
	for len(a.path) > 0 {
		f, at := a.path[0].family(), a.at
		if f != 0 && !a.mobile {
			exits, err := mobileExits()
			if err != nil {
				return 0, err
			}
			if err := a.beginMobile(exits); err != nil {
				return 0, err
			}
			if err := awardAppends(a.path, a.extra); err != nil {
				return 0, err
			}
		}
		if f != 0 && caller == 0x3284 && len(a.path) > 1 {
			if family != 1 || !candidatePath(a.path) {
				return 0, fmt.Errorf("candidate retry family")
			}
			a.pending = true
			return at, nil
		}
		a.step()
		if f != 0 {
			if f != family {
				return 0, fmt.Errorf("award helper family mismatch")
			}
			return at, nil
		}
	}
	return 0, fmt.Errorf("award service path exhausted")
}

// Four records remain after retention. Each of the eight mobile appends
// seeks to EOF, converts the byte length and divides by 86. The second
// seek includes two dispatches per bit of the new ordinal and the same
// quotient normalization as the retention loop. The first open is cold.
func awardAppends(path []awardService, extra int) error {
	appends := 0
	for i, e := range path {
		if e.Function != 66 || e.Stack != 37580 {
			continue
		}
		if i+3 >= len(path) || path[i+1].Function != 66 || path[i+2].Function != 66 || path[i+3].Function != 64 || path[i+3].Size != 86 {
			return fmt.Errorf("unexpected award append")
		}
		count := 4 + extra + appends
		path[i].Core = uint32(88 + 7*(16-bits.Len(uint(count*86))))
		path[i+1].Core = uint32(605+2*bits.Len(uint(count+1))) + uint32(messageQuotient(count))
		if appends == 0 {
			path[i+1].Core += 135
		}
		appends++
	}
	if appends != 8 {
		return fmt.Errorf("expected eight award appends, got %d", appends)
	}
	return nil
}

// Group 10 can end its search on either tick. For tick 37 reuse the
// 50-copy route's 29 travel reads. Each set bit identifies one failed
// decoder decrement in that source read (checked against candidate_paths).
const travelRestarts = 0b10100101010101001010101010100
const travelFirst = 18044 // mobile service offset of the first second-sector read

func lateAwardTravel(afterCandidate []awardService) error {
	programs, err := awardPrograms()
	if err != nil {
		return err
	}
	const longMobile = 42146 + 16917 // short program followed by long setup
	// 41 services between the candidate triple and the first travel read.
	for i := range 29 {
		j := 41 + 4*i
		src := programs[longMobile+travelFirst+4*i]
		if j >= len(afterCandidate) || !travelRead(src) || !travelRead(afterCandidate[j]) {
			return fmt.Errorf("unexpected late award travel read %d", i)
		}
		afterCandidate[j].Core = src.Core - uint32((travelRestarts>>i)&1)
	}
	return nil
}

func travelRead(e awardService) bool {
	return e.Function == 63 && e.Size == 137 && e.Stack == 37614 && e.Cursor == 0
}
