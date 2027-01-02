package qbmaint

import (
	"fmt"
	"math/bits"
)

// The award forecast can replace the costs in the private service
// copy, but cannot change the sequence or the transfer widths.
type awardScan struct {
	rows    []awardService
	index   int
	invalid bool
}

func (s *awardScan) emit(e awardService) {
	if s.index >= len(s.rows) {
		s.invalid = true
		return
	}
	r := &s.rows[s.index]
	if r.Function != e.Function || r.Size != e.Size || r.Stack != e.Stack || e.Core == 0 || e.Cursor >= e.Core {
		s.invalid = true
		return
	}
	*r = e
	s.index++
}

func (s *awardScan) read(work int64) {
	s.emit(awardService{66, 0, 37644, 163, 0})
	s.emit(awardService{63, 137, 37652, uint32(work), 0})
}
func (s *awardScan) write(work, cursor uint32) {
	s.emit(awardService{66, 0, 37644, 17, 0})
	s.emit(awardService{64, 137, 37652, work, cursor})
}

// Service range from the first base seek to the final idle read.
const scanCount = 38051 - 22657

func recordStep(record int) int64 {
	shift := bits.Len(uint(record)) - 1
	return candidateAlignment(shift) - 3*int64(shift)
}

// Incrementing the physical record number changes both the alignment
// and the carry path. The last twelve records share a high word with 3051.
func forwardWork(record int) int64 {
	return 419 + recordStep(record) + boolCycle(record&(record+1) == 0) + travelCompare(record+1, 3051)
}

func (a *awardExecution) baseScan(balance int, get func(int, int) int) error {
	const offset = 22657 - 19949
	if balance != 100 || len(a.path) <= offset+scanCount {
		return fmt.Errorf("unsupported hiring balance or path")
	}
	s := &a.scan
	s.rows = a.path[offset : offset+scanCount]
	// Retain only the DOS service identities, including movement rows.
	for i := range s.rows {
		s.rows[i].Core, s.rows[i].Cursor = 0, 0
	}
	for sector := 1; sector <= 3000; sector++ {
		rec := sector + 51
		link := get(rec, 93)
		if link == 99 {
			s.read(854)
			s.read(839)
			s.write(1150, 0)
			if s.invalid || s.index != 25529-22657 {
				return fmt.Errorf("award base search extent")
			}
			return nil
		}
		s.read(forwardWork(rec) + 315 + 165*boolCycle(sector == 1) + 4*boolCycle(link == 100))
	}
	return fmt.Errorf("missing Mercenary Base")
}

// One ten-credit tax hires one fighter. The placement draw excludes
// sector one. The report seeks through the final 128-byte text block.
func (s *awardScan) hire(state uint32, sector int, line string) error {
	if state >= 1<<24 || int(float32(state)/float32(1<<24)*2999)+2 != sector || sector != 1139 || len(line) != 69 {
		return fmt.Errorf("unqualified award hire")
	}
	draw := scaledDrawWork(state, 2999)
	s.emit(awardService{44, 0, 37644, uint32(1932 + draw), 0})
	s.read(1135)
	s.write(1305, 1243)
	for i := 1; i < len(line); i++ {
		s.emit(awardService{64, 1, 37638, 190, 128})
	}
	for _, e := range []awardService{
		{64, 1, 37638, 305, 235}, {64, 1, 37638, 25, 0}, {64, 1, 37640, 220, 0},
		{25, 0, 37620, 1098, 0}, {25, 0, 37612, 958, 0}, {61, 0, 37632, 20, 0}, {68, 0, 37634, 23, 0},
		{66, 0, 37628, 26, 0}, {66, 0, 37628, 163, 0}, {63, 128, 37626, 38, 0},
	} {
		s.emit(e)
	}
	for range 126 {
		s.emit(awardService{66, 0, 37628, 45, 0})
	}
	for _, e := range []awardService{
		{66, 0, 37628, 49, 0}, {66, 0, 37628, 5205, 0}, {64, uint8(len(line) + 2), 37630, 20, 0},
		{64, 1, 37630, 19, 0}, {64, 0, 37630, 13, 0}, {62, 0, 37632, 616, 0},
	} {
		s.emit(e)
	}
	if s.invalid {
		return fmt.Errorf("award hiring report extent")
	}
	return nil
}

func (s *awardScan) desert(sector, force int, state uint32, first bool) {
	work := forwardWork(sector+51) + 84*boolCycle(sector == 1)
	if force > 0 {
		work += 281 + scaledDrawWork(state, 100) + 198*boolCycle(first) + boolCycle(float32(state)/float32(1<<24)*100 > float32(force))
	}
	if sector == 3000 {
		work = 822
	}
	s.read(work)
}

// Decrementing a power of two normalizes the difference one bit
// further. The count at record 53 includes the loop limit comparison.
func (s *awardScan) idle(sector, force, owner int, state uint32, first bool) {
	record := sector + 51
	if sector == 1 {
		s.emit(awardService{66, 0, 37644, 163, 0})
		s.emit(awardService{63, 137, 37652, 697, 627})
		return
	}
	if force > 0 && owner == -2 {
		s.read(782 + drawWork(state) + 282*boolCycle(first) + 3*int64(11-bits.Len(uint(record))))
		s.write(uint32(160+81*boolCycle(first)), 0)
		return
	}
	work := 514 + recordStep(record)
	work += 8*boolCycle(record&(record-1) == 0) + boolCycle(record == 53) + 5*boolCycle(force > 0) + 195*boolCycle(sector == 3000)
	s.read(work)
}
