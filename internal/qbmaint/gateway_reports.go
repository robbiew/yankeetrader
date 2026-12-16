package qbmaint

import "fmt"

// Only called with the private ledgers from the same modeled day.
func gatewayReports(before map[string][]byte, world []byte, in AuxInputs, mobile EvolvedOccupiedMobileStats, tail gatewayLedger) (map[string][]byte, error) {
	var stats OccupiedReportStats
	var extra, merc []string
	for i, w := range [][]byte{before["YTDATA.DAT"], world} {
		for r := 52; r <= 3051; r++ {
			a := (r - 1) * RecordSize
			n, ok := integer([4]byte(w[a+81 : a+85]))
			if !ok || n < 0 {
				return nil, fmt.Errorf("physical force")
			}
			if n == 0 {
				continue
			}
			owner, ok := integer([4]byte(w[a+85 : a+89]))
			if !ok || owner > 0 || owner < -2 {
				return nil, fmt.Errorf("physical faction")
			}
			column := -owner - 1
			if owner == 0 {
				column = 2
			}
			stats.Physical[i][column] += n
		}
	}
	if mobile.MineLosses > 0 {
		if len(mobile.Events) != 0 {
			return nil, fmt.Errorf("mixed mine events")
		}
		stats.Losses[0] = mobile.MineLosses
		extra = append(extra, fmt.Sprintf(" *** %d Xannor hit sector mines in sector %d!", mobile.MineLosses, mobile.FatalMineSector), " *** The Xannor were killed!")
	}
	for _, e := range mobile.Events {
		if d := e.Defense; d != nil {
			stats.Losses[0] += d.InitialForce
			stats.Losses[1] += d.InitialDefenders - d.Defenders
			extra = append(extra, fmt.Sprintf(" *** Mercenaries: lost %d, dstrd %d (Xannor ftrs dstrd)", d.XDamage, d.DefenderDamage))
			continue
		}
		name := "The Wanderer"
		if e.Sector == mobile.BaseSector {
			name = "Mercenary Base"
		} else if e.Sector == 854 && e.Sector != mobile.WandererSector {
			name = "Route Haven"
		} else if e.Sector != mobile.WandererSector {
			return nil, fmt.Errorf("unknown assault")
		}
		n := e.Ground.InitialForce
		stats.Losses[0] += n
		extra = append(extra, fmt.Sprintf(" *** %d Xannor attacked the planet %q", n, name), " *** Xannor fighters destroyed!")
	}
	for _, m := range tail.Mines {
		merc = append(merc, fmt.Sprintf(" *** %d mercenaries hit sector mines in sector 3000!", m.InitialForce))
		if m.Force == 0 {
			merc = append(merc, " *** The mercenariers were killed!")
		} else {
			merc = append(merc, fmt.Sprintf(" *** Lost a total of %d fighters!", m.Losses))
		}
	}
	for _, b := range tail.Battles {
		stats.Losses[0] += b.DefenderLosses
		merc = append(merc, fmt.Sprintf(" *** %d Mercenaries attacking %d fighters beloning to The Xannor!", b.InitialForce, b.InitialDefenders), " *** The Mercenaries Won!")
	}
	if b := tail.defeat; b != nil {
		stats.Losses[0] += b.DefenderLosses
		merc = append(merc, fmt.Sprintf(" *** %d Mercenaries attacking %d fighters beloning to The Xannor!", b.InitialForce, b.InitialDefenders), " *** The Mercenaries Lost!")
	}
	pickup := 0
	if p := tail.Pickup; p != nil {
		pickup = p.Amount
		if tail.captured {
			merc = append(merc, fmt.Sprintf("  -  %d Mercenaries captured planet Gateway Cache!", p.Actor))
		}
		if p.Taking {
			merc = append(merc, fmt.Sprintf("  -  %d Mercenaries taking %d fighters from planet Gateway Cache!", p.Actor, p.Amount))
		}
	}
	a, b := stats.Physical[0], stats.Physical[1]
	if b[0]+stats.Losses[0] != a[0] || b[1] != tail.FinalForce || b[1]+stats.Losses[1]+tail.Losses != a[1]+pickup+tail.transferred || b[2]+tail.transferred != a[2] {
		return nil, fmt.Errorf("gateway faction ledger")
	}
	files, _, err := formatChildReports(before, in, stats, extra, merc)
	return files, err
}
