package qbmaint

import "fmt"

// NovemberClipping counts 137-byte transfers whose handler debit exceeded
// the remaining millisecond budget. A negative CPU_Cycles alone is
// insufficient because CPU_CycleLeft may still cover the debit.
type NovemberClipping struct {
	Writes, LongestWrites, Reads, LongestReads int
}

// MeasureNovemberClipping audits the 999 write/read pairs between the first
// and last port TIMER on the pinned DOSBox host. Events contain AH, PIC,
// CPU_Cycles, CPU_CycleLeft and rate at entry. Transfer rows append AX,
// PIC, CPU_Cycles, CPU_CycleLeft and the change in CPU_IODelayRemoved.
// Absolute positions alone lose the split between the two cycle counters.
func MeasureNovemberClipping(rate int, positions []int64, events [][]int64) (NovemberClipping, error) {
	var out NovemberClipping
	if rate < 10000 || rate > 15000 || len(events) != 6880 || len(positions) != len(events) {
		return out, fmt.Errorf("expected full November transfer trace")
	}
	var streak [2]int
	var previous int64
	for i, e := range events {
		if len(e) < 5 || e[4] != int64(rate) ||
			positions[i] <= previous || positions[i] >= 2000*int64(rate) ||
			e[1] < 0 || e[1] >= 2000 || e[2] < 0 || e[3] < 0 ||
			e[2] > e[4] || e[3] > e[4]-e[2] ||
			(e[1]+1)*e[4]-e[2]-e[3] != positions[i] {
			return NovemberClipping{}, fmt.Errorf("invalid entry %d", i)
		}
		previous = positions[i]
		if i < 884 {
			continue
		}
		step := (i - 884) % 6
		if e[0] != [...]int64{42, 44, 66, 64, 66, 63}[step] {
			return NovemberClipping{}, fmt.Errorf("invalid call %d", i)
		}
		if step != 3 && step != 5 {
			continue
		}
		debit := novemberTransferDebit(int64(rate), e[2], step == 5)
		total, longest, index := &out.Writes, &out.LongestWrites, 0
		if step == 5 {
			total, longest, index = &out.Reads, &out.LongestReads, 1
		}
		if len(e) != 10 || e[5] != RecordSize || e[6] != e[1] || e[7] != e[2]-debit || e[8] != e[3] || e[9] != debit {
			return NovemberClipping{}, fmt.Errorf("invalid transfer %d", i)
		}
		if debit > e[2]+e[3] {
			*total += 1
			streak[index]++
			*longest = max(*longest, streak[index])
		} else {
			streak[index] = 0
		}
	}
	return out, nil
}
