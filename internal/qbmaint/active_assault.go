package qbmaint

import (
	"bytes"
	"fmt"

	"github.com/robbiew/yankeetrader/internal/qbmbf"
	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// replayPersonalPlanet follows the slot-64 ground and production loops.
// Its caller has validated the complete active world and the current link.
func replayPersonalPlanet(before []byte, in NeutralGroundInputs, record, ground int) ([]byte, NeutralGroundStats, error) {
	w := bytes.Clone(before)
	at := (record - 1) * RecordSize
	put := func(o int, v [4]byte) { copy(w[at+o:], v[:]) }
	event := NeutralGroundStats{InitialForce: in.Force, RawForce: in.Force, InitialState: in.State, InitialGround: ground, Ground: ground}
	rng := qbrng.New(in.State)
	draw := func() float32 { event.Draws++; return rng.Float32() }
	for event.Ground > 0 && event.RawForce > 0 {
		event.Ground--
		event.RawForce -= int(draw()*1000) + 1
	}
	var rates [3]float32
	for i := range rates {
		rates[i] = float32(portSingleValue(activeRaw(w[at:], 45+i*4)))
	}
	for event.RawForce > 0 && max(rates[0], rates[1], rates[2]) > 0 {
		if event.Draws > 100000 {
			return nil, NeutralGroundStats{}, fmt.Errorf("planet production round limit")
		}
		// DOS checks the moving group's nonzero location, not its remaining strength.
		batch := 1
		if max(rates[0], rates[1], rates[2]) > 500 {
			batch = 450
		}
		if event.rounds == 0 {
			event.firstGate = rng.State()
		}
		event.rounds++
		if draw() < .5 {
			if event.damageRounds == 0 {
				event.firstDamage = rng.State()
			}
			event.damageRounds++
			for i := range rates {
				product, ok := qbmbf.MultiplySingle(portSingleBytes(draw()), encode(batch))
				if !ok {
					return nil, NeutralGroundStats{}, fmt.Errorf("planet damage product")
				}
				damage, err := qbmbf.DivideSingle(product, encode(3))
				if err != nil {
					return nil, NeutralGroundStats{}, err
				}
				rate, ok := qbmbf.SubtractSingle(portSingleBytes(rates[i]), damage)
				if !ok {
					return nil, NeutralGroundStats{}, fmt.Errorf("planet rate subtraction")
				}
				rates[i] = float32(portSingleValue(rate))
			}
		} else {
			event.RawForce -= batch
		}
	}
	for i, v := range rates {
		v = max(0, v)
		put(45+4*i, portSingleBytes(v))
		o := 57 + i*4
		if portSingleValue(activeRaw(w[at:], o)) > float64(10*v) {
			put(o, portSingleBytes(10*v))
		}
	}
	// Only depletion writes the DOS zero mantissas. A neutral planet
	// with no garrison retains its existing bytes through further attacks.
	if event.Ground == 0 && ground > 0 {
		put(77, [4]byte{0, 0, 0x60, 0})
		put(73, [4]byte{0, 0, 0x20, 0})
	} else if event.Ground > 0 {
		put(77, encode(event.Ground))
	}
	if max(rates[0], rates[1], rates[2]) <= 0 {
		event.destroyed = true
		put(85, [4]byte{0, 0, 0x20, 0})
		copy(w[(50+in.Sector)*RecordSize+93:], []byte{0, 0, 0x20, 0})
	}
	event.Force = max(0, event.RawForce)
	event.FinalState = rng.State()
	return w, event, nil
}
