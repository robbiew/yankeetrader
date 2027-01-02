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

//go:embed award_leader.gz
var leaderData []byte

var awardPrograms = sync.OnceValues(func() ([]awardService, error) {
	return loadServices(awardWorkData, 42146+42446, "28ce89cd0173573231dfabba97a4841c26d693b371fc588acab88a2731ebe0f1")
})
var leaderProgram = sync.OnceValues(func() ([]awardService, error) {
	return loadServices(leaderData, 18144, "3f95810254cb708e220ba26d1a9bb21157519adc90fdcece1cd794174c7f4270")
})

func loadServices(data []byte, count int, digest string) ([]awardService, error) {
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(raw) != count*12 || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		return nil, fmt.Errorf("changed award service paths")
	}
	return decodeAwardWork(raw)
}

// Repeat the retained message quartet and the deletion scan pair. The
// last record exits each loop through a different path. Adjust the base port
// scan for heap allocation work before replaying the mobile path.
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
		retain  = 246  // write of last original message
		cleanup = 6982 // write during ownership cleanup
		port    = 7240 // first port TIMER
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
	out = append(out, base[cleanup+1:]...)
	original, changed := awardHeap(0), awardHeap(extra)
	for j := range changed {
		// Each port has DATE, TIMER, seek/write and seek/read. The
		// next DATE buffer is allocated during the preceding read.
		for k, cost := range changed[j].extra {
			offset := 0
			if k < 6 {
				offset = -1
			} else if k == 18 {
				offset = 4
			}
			row := &out[port+6*extra+6*j+offset]
			work := int64(row.Core) + cost - original[j].extra[k]
			if work <= 0 {
				return nil, fmt.Errorf("invalid port work at %d", j+1)
			}
			row.Core = uint32(work)
		}
	}
	return out, nil
}

const awardRate int64 = 2_000_000

type awardExecution struct {
	scan                            awardScan
	tailPositions                   []int64
	searches                        [19]uint32
	battles                         [7]uint32
	queue                           novemberPIC
	at                              int64
	path                            []awardService
	report                          int64
	last                            uint8
	mobile, pending                 bool
	extra                           int
	candidates, retries, interrupts int
	travelGroups, travelSteps       int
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
			// The old last helper was only a timestamp boundary. Replace
			// it with the full retry and a private copy of the remaining work.
			leader, err := leaderProgram()
			if err != nil {
				return 0, err
			}
			a.path = append(a.path[:len(a.path)-1], leader...)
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
		// In the forecast only, reschedule the final cursor write.
		// The zero-copy template has no restart here. Direct replays
		// already include the original decoder charge.
		if !a.mobile && len(a.path) > 3 && a.path[3].family() != 0 && a.path[0].Cursor != 0 {
			a.mobileStep(a.path[0])
			a.path = a.path[1:]
		} else {
			a.step()
		}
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

// Keep the current TIME service pending until its draw has supplied
// the target and the mutable world has supplied the movement route.
func (a *awardExecution) nextTail(clocks []ContinuationClock, i int) error {
	callers := [...]uint16{0x4546, 0x48cf, 0x48cf, 0x48cf, 0x53b4, 0x5442, 0x549f}
	if len(clocks) != len(callers) || i != len(a.tailPositions) || i >= len(clocks) || len(a.path) == 0 || i == 0 && !a.complete() {
		return fmt.Errorf("incomplete award tail")
	}
	if i <= 4 && (a.scan.invalid || a.scan.index == 0 || i < 4 && a.scan.index >= len(a.scan.rows) || i == 4 && a.scan.index != scanCount) {
		return fmt.Errorf("invalid scan at %d", i)
	}
	if i > 0 {
		a.step()
	}
	for len(a.path) > 0 && a.path[0].family() == 0 {
		a.step()
	}
	if len(a.path) == 0 || clocks[i].Caller != callers[i] || clocks[i].Family != 1 || a.path[0].family() != 1 {
		return fmt.Errorf("missing award tail helper %d", i)
	}
	if i < 4 && &a.scan.rows[a.scan.index] != &a.path[0] {
		return fmt.Errorf("scan drift at helper %d", i)
	}
	a.tailPositions = append(a.tailPositions, a.at)
	clocks[i].Timer = (&deletionClock{cycles: a.at}).read()
	if i == len(clocks)-1 && (len(a.path) != 1 || a.interrupts != 1) {
		return fmt.Errorf("unexpected lottery boundary")
	}
	return nil
}
