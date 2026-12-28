package qbmaint

import "fmt"

// NovemberIRQ separates IRQ0 handler time from its containing DOS
// interval. Service runs from CPU_Interrupt entry until CPU_IRET entry.
// Delay is measured from the nominal PIT edge rounded down. It is
// already part of foreground execution and must not be subtracted.
type NovemberIRQ struct {
	NextCall                   int
	Delay, Service, Foreground int64
}

// IsolateNovemberIRQs consumes observed port call positions and markers
// [next call index, event, position]. An interrupt event is 256+vector,
// a return is -1. The pinned host nests INT 1Ch inside INT 08h.
// Only single, complete IRQs between consecutive calls are admitted.
func IsolateNovemberIRQs(rate int, calls []int64, markers [][3]int64) ([]NovemberIRQ, error) {
	if rate < 10000 || rate > 15000 || len(calls) != 6880 {
		return nil, fmt.Errorf("expected a full November DOS trace")
	}
	var previous int64
	for i, p := range calls {
		if p <= previous || p >= 2000*int64(rate) {
			return nil, fmt.Errorf("invalid DOS position %d", i)
		}
		previous = p
	}
	period := int64(rate) * 65536000
	count := int(calls[len(calls)-1] * 1193182 / period)
	if count == 0 || len(markers) != count*4 {
		return nil, fmt.Errorf("incomplete timer markers")
	}
	out := make([]NovemberIRQ, count)
	prior := int64(884)
	for i := range out {
		m := markers[4*i : 4*i+4]
		j := m[0][0]
		if j <= prior || j >= int64(len(calls)) {
			return nil, fmt.Errorf("invalid IRQ interval %d", i)
		}
		prior = j
		last := calls[j-1]
		for k, fn := range [...]int64{264, 284, -1, -1} {
			if m[k][0] != j || m[k][1] != fn || m[k][2] <= last || m[k][2] >= calls[j] {
				return nil, fmt.Errorf("invalid nested interrupt %d", i)
			}
			last = m[k][2]
		}
		delay := m[0][2] - int64(i+1)*period/1193182
		if delay < 0 || delay >= int64(rate) {
			return nil, fmt.Errorf("invalid PIT phase %d", i)
		}
		service := m[3][2] - m[0][2]
		out[i] = NovemberIRQ{NextCall: int(j), Delay: delay, Service: service, Foreground: calls[j] - calls[j-1] - service}
	}
	return out, nil
}
