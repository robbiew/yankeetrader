package qbmaint

// playerScanCost uses read-to-read intervals, in guest cycles. The last
// interval includes closing the player pass and reaching the first port.
type playerScanCost struct {
	start   int64
	slots   [50]int64
	cleanup ownershipCost
}

// These profiles delete at most one player per day.
type ownershipCost struct {
	planets, sectors, mail, references int64
	writes                             [3]int
}

func estimatePlayers(world, mail, next []byte, deleted [52]bool) playerScanCost {
	p := playerScanCost{start: 17_202_575}
	for m := mail; len(m) >= 86; m = m[86:] {
		p.start += 2849
		if m[3] != 0 {
			p.start += 1316
		}
	}
	for i := range p.slots {
		id := i + 2
		rec := world[(id-1)*RecordSize:]
		switch {
		case deleted[id]:
			p.cleanup = estimateOwnership(world, mail, id)
			// Enter deletion, reread the player before each ownership
			// pass, then return to the outer scan after reference cleanup.
			o := p.cleanup
			p.slots[i] = 173_000 + 4685 + 4512 + o.planets + o.sectors + o.mail + o.references
		case rec[88] == 0:
			p.slots[i] = 3087
		case cloakExpired(rec, next[i*RecordSize:]):
			p.slots[i] = 290_600
			if rec[48] == 0 {
				p.slots[i] += 700
			}
			if activeRaw(rec, 125) == portSingleBytes(.01) {
				p.slots[i] += 58
			}
		default:
			p.slots[i] = 3964
			if rec[128] != 0 {
				p.slots[i] += 700
			}
		}
	}
	p.slots[0] += 84
	p.slots[49] += 177_789 + 6794
	return p
}

func (p playerScanCost) firstPort() int64 {
	n := p.start
	for _, cost := range p.slots {
		n += cost
	}
	return n
}

func estimateOwnership(world, mail []byte, id int) ownershipCost {
	// Bounds are the first planet, first sector, last sector (which
	// opens the radio), first player reference and next outer read.
	o := ownershipCost{planets: 325_245, sectors: 9_293_000, mail: 10_160, references: 174_155}
	owner := encode(id)
	matches := func(r, offset int) bool { return activeRaw(world[(r-1)*RecordSize:], offset) == owner }
	for r := 4052; r <= 4151; r++ {
		if matches(r, 73) {
			o.planets += 1261
			o.writes[0]++
		}
	}
	previous := false
	for r := 52; r <= 3051; r++ {
		hit := matches(r, 85)
		if hit {
			o.sectors += 1104
			if !previous {
				o.sectors += 168
			}
			o.writes[1]++
		}
		previous = hit
	}
	for m := mail; len(m) >= 86; m = m[86:] {
		if m[3] == 0 {
			continue
		}
		o.mail += 2940
		if activeRaw(m, 4) == owner || activeRaw(m, 8) == owner {
			o.mail += 780
		}
	}
	for r := 2; r <= 51; r++ {
		if matches(r, 45) {
			o.references += 1090
			o.writes[2]++
		}
	}
	return o
}
