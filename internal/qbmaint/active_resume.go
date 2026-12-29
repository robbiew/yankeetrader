package qbmaint

import "fmt"

// On the pinned host a read also consumes up to one 1024th
// of the millisecond budget, before the four cycles per byte.
func novemberTransferDebit(rate, cycles int64, read bool) int64 {
	debit := int64(4 * RecordSize)
	if read {
		debit += min(rate/1024, cycles)
	}
	return debit
}

// NovemberResume predicts the PIC millisecond and combined guest budget
// on the first successful queue dispatch after a 137-byte port transfer.
// Input is the measured handler entry, before the debit. It does not
// predict the next event's split between CPU_Cycles and CPU_CycleLeft.
func NovemberResume(rate, pic, cycles, left int64, read bool) (int64, int64, error) {
	if rate < 10000 || rate > 15000 || pic < 0 || pic >= 2000 || cycles < 0 || cycles > rate || left < 0 || left > rate-cycles {
		return 0, 0, fmt.Errorf("invalid November transfer entry")
	}
	balance := cycles + left - novemberTransferDebit(rate, cycles, read)
	if balance <= 0 {
		return pic + 1, rate, nil
	}
	return pic, balance, nil
}
