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

// PursuitDetected checks the single chosen leader after daily cloak wear.
// The caller draws once even below the score threshold. Keep DOS SINGLE
// and playable float64 arithmetic in their respective precisions.
func PursuitDetected[T float32 | float64](score int64, cloak, roll T) bool {
	return score >= 2_500_000 && roll >= cloak-.33
}
