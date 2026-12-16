// Package qbplayer contains player rules shared by DOS replay and playable maintenance.
package qbplayer

// DailyCloak applies the source SINGLE subtraction to a named slot. Negative
// values are legacy full-energy markers. Expiry skips that day's deletion test.
func DailyCloak(value float32) (remaining float32, expired bool) {
	if value < 0 {
		value = 1
	}
	remaining = max(0, value-float32(.05))
	return remaining, value > 0 && remaining == 0
}
