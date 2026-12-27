// Package overcrowding shares the planetary event rules between gameplay
// and DOS replay. Each caller owns its ledger, rounding and reporting policy.
package overcrowding

type Event uint8

const (
	Quiet Event = iota
	Plague
	CivilWar
)

// Select consumes three eager rolls, even on quiet worlds. Civil war
// supersedes plague. Explicit conversions preserve SINGLE rounding in replay.
func Select[T float32 | float64](production, ground T, rolls [3]T) Event {
	if T(rolls[2]*ground) > 1_000_000 {
		return CivilWar
	}
	if T(rolls[0]*production) > T(T(rolls[1]*1_000_000)+100_000) {
		return Plague
	}
	return Quiet
}

// Damage applies the three independent rate reductions and warehouse caps.
// The caller draws for ground loss and then, only on civil war, the bank.
func Damage[T float32 | float64](rates, stock *[3]T, draw func() T) {
	for i := range rates {
		rates[i] *= draw()
		stock[i] = min(stock[i], 10*rates[i])
	}
}
