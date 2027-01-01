package qbmaint

// deletionClock estimates guest cycles on the November 00:00:02,
// 2,000,000 cycles/ms launch. The budget follows the simulated path.
// No helper ordinal, observed clock value or after file selects a tick.
type deletionClock struct {
	firstPort, cycles int64
	previous          uint16
	loaded            bool
	positions         []int64
}

func newDeletionClock(before map[string][]byte, players []byte, deleted [52]bool, day int) *deletionClock {
	// Fixed shell, loader and player setup, followed by one charge per
	// read and per surviving write. A deletion includes a full ownership scan.
	c := &deletionClock{firstPort: 17_550_000}
	scan := int64(18_780_000)
	for mail := before["YTRMSG.DAT"]; len(mail) >= 86; mail = mail[86:] {
		c.firstPort += 1600
		if mail[3] != 0 {
			c.firstPort += 1600
		}
	}
	for id := 2; id <= 51; id++ {
		if deleted[id] {
			c.firstPort += 10_000_000
			scan -= 80_000
		}
		if cloakExpired(before["YTDATA.DAT"][(id-1)*RecordSize:], players[(id-2)*RecordSize:]) {
			c.firstPort += 285_000
		}
	}
	// November 5 starts on the initial stock layout.
	c.cycles = c.firstPort + scan
	if day == 309 {
		c.cycles += 180_000
	}
	return c
}

func (c *deletionClock) timer(caller uint16) [4]byte {
	// The first scan finds the old Wanderer. Setup then visits the
	// leader and clears the group cache. Revenge emits another report.
	switch c.previous {
	case 0x1f88:
		c.cycles += 1_175_000
	case 0x26a8:
		c.cycles += 760_000
	case 0x3284:
		if caller == 0x3284 {
			c.cycles += 22_200
		}
	case 0x320a, 0x31a3:
		c.cycles += 1_700
	}
	c.previous = caller
	c.positions = append(c.positions, c.cycles)
	return c.read()
}

func (c *deletionClock) read() [4]byte {
	const cyclesPerSecond = 2_000_000_000
	ticks := c.cycles * 1193182 / (65536 * cyclesPerSecond)
	return portSingleBytes(tickSeconds(setTicks(2) + ticks))
}

func (c *deletionClock) travel(expanded, entered int) {
	// Charge the breadth-first search even if an encounter cuts the
	// route short. Only actual arrivals incur the interception scan.
	c.cycles += 260_000 + 1370*int64(expanded) + 34_500*int64(entered)
	// The first route includes the one-time sector table load.
	if !c.loaded {
		c.cycles += 10_600_000
		c.loaded = true
	}
	c.previous = 0
}

func (c *deletionClock) ground(destroyed bool) {
	if destroyed {
		c.cycles += 340_000
	} else {
		c.cycles += 470_000
	}
}

func (c *deletionClock) ship(rounds int, killed bool) {
	// The death path releases port titles and sector garrisons.
	c.cycles += 365_000 + 1060*int64(rounds)
	if killed {
		c.cycles += 12_250_000
	}
}
