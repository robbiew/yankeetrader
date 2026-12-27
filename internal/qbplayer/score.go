package qbplayer

// Inventory contains nonnegative assets scored for a living player. The DOS
// controls use the cached port count. Playable saves use actual port titles.
type Inventory struct {
	Shields, Fighters, Holds                        int64
	Cargo                                           [3]int64
	Credits, Missiles, Plasma, Ports, Ground, Mines int64
	Scanner                                         bool
}

// Score adds ship and title points to the already valued sector defenses.
// Saturate each addition before multiplying so large legal saves cannot wrap.
func (a Inventory) Score(defensePoints, limit int64) int64 {
	total := defensePoints
	if a.Scanner {
		total = add(total, 1, 250000, limit)
	}
	for _, part := range a.parts() {
		total = add(total, part[0], part[1], limit)
	}
	return total
}

func add(total, quantity, weight, limit int64) int64 {
	if quantity > (limit-total)/weight {
		return limit
	}
	return total + quantity*weight
}

// AddDefense scores one physical deployment exactly once.
func AddDefense(points, fighters, limit int64) int64 { return add(points, fighters, 100, limit) }

func (a Inventory) parts() [][2]int64 {
	return [][2]int64{
		{a.Shields, 50}, {a.Fighters, 100}, {a.Holds, 2500},
		{a.Cargo[0], 20}, {a.Cargo[1], 30}, {a.Cargo[2], 40}, {a.Mines, 2500},
		{a.Missiles, 1000}, {a.Plasma, 1000000}, {a.Ports, 50000}, {a.Ground, 750}, {a.Credits, 1},
	}
}

// SingleScore rounds after each component for bounded DOS inventories.
// Adding credits last is consistent with the large inventory control.
// Live scores retain integer saturation through Score.
func (a Inventory) SingleScore() float32 {
	var total float32
	if a.Scanner {
		total = 250000
	}
	for _, part := range a.parts() {
		total += float32(part[0] * part[1])
	}
	return total
}
