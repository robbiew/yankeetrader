package qbmaint

import "fmt"

// Only called with the private ledgers from the same modeled day.
func gatewayReports(before map[string][]byte, world []byte, in AuxInputs, mobile EvolvedOccupiedMobileStats, tail gatewayLedger) (map[string][]byte, error) {
	var stats OccupiedReportStats
	var extra, merc []string
	human := 0
	// DOS adds each sector's points to a SINGLE accumulator in ascending
	// record order. Rounding the combined fighter count once loses that order.
	var mercScore float32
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
			if ok && activeDeployment(r-51, owner, n) {
				if i == 0 {
					human += n
				} else {
					human -= n
				}
				// Remove casualties before accounting for estate transfers or desertion.
				continue
			}
			if !ok || owner > 0 || owner < -2 {
				return nil, fmt.Errorf("physical faction")
			}
			column := -owner - 1
			if owner == 0 {
				column = 2
			}
			stats.Physical[i][column] += n
			if i == 1 && owner == -2 {
				mercScore = float32(mercScore + float32(100*n))
			}
		}
	}
	events := mobile.Events
	if mobile.MineLosses > 0 && len(events) == 0 {
		events = []OccupiedCombatEvent{{Kind: "mine", Sector: mobile.FatalMineSector}}
	}
	for _, e := range events {
		if e.Kind == "mine" {
			stats.Losses[0] += mobile.MineLosses
			loss := " *** The Xannor were killed!"
			if mobile.MineForce > mobile.MineLosses {
				loss = fmt.Sprintf(" *** Lost a total of %d fighters!", mobile.MineLosses)
			}
			extra = append(extra, fmt.Sprintf(" *** %d Xannor hit sector mines in sector %d!", max(mobile.MineForce, mobile.MineLosses), e.Sector), loss)
			continue
		}
		if e.news != "" {
			extra = append(extra, e.news)
			continue
		}
		if d := e.Defense; d != nil {
			stats.Losses[0] += d.InitialForce - d.Force
			name := "Mercenaries"
			if e.defender > 1 {
				name = slotName(before["YTDATA.DAT"][(e.defender-1)*RecordSize:])
				human -= d.InitialDefenders - d.Defenders
			} else {
				stats.Losses[1] += d.InitialDefenders - d.Defenders
			}
			side := "Xannor"
			if d.Force > 0 {
				side = "Plyr"
			}
			extra = append(extra, fmt.Sprintf(" *** %s: lost %d, dstrd %d (%s ftrs dstrd)", name, d.XDamage, d.DefenderDamage, side))
			continue
		}
		name := "The Wanderer"
		if e.Sector == 2559 && e.Sector != mobile.WandererSector && e.Sector != mobile.BaseSector {
			name = "R 's Planet"
		} else if e.Sector == mobile.BaseSector {
			name = "Mercenary Base"
		} else if e.Sector == 854 && e.Sector != mobile.WandererSector {
			name = "Route Haven"
		} else if e.Sector != mobile.WandererSector {
			return nil, fmt.Errorf("unknown assault")
		}
		n := e.Ground.InitialForce
		stats.Losses[0] += n - e.Ground.Force
		result := " *** Xannor fighters destroyed!"
		if e.Ground.Force > 0 {
			result = fmt.Sprintf(" *** Planet %q destroyed!", name)
		}
		extra = append(extra, fmt.Sprintf(" *** %d Xannor attacked the planet %q", n, name), result)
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

	pickup := mobile.EstateForce
	stats.Losses[0] += mobile.ShipLosses

	if h := tail.hiring; h != nil {
		stats.Losses[0] += tail.DefenderLosses
		if human+h.reinforced != mobile.EstateForce+h.deserted+h.humanLosses {
			return nil, fmt.Errorf("unbalanced personal deployments")
		}
		pickup += h.hired + h.deserted - h.reinforced + h.collected
		extra = append(extra, fmt.Sprintf("  -  The goverment has collected %d credits tax from the ports.", h.tax))
		merc = append(merc, h.lines...)
	}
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
	if b[0]+stats.Losses[0] != a[0]+mobile.Regeneration || b[1] != tail.FinalForce || b[1]+stats.Losses[1]+tail.Losses != a[1]+pickup+tail.transferred || b[2]+tail.transferred != a[2] {
		return nil, fmt.Errorf("gateway faction ledger")
	}
	var roster []byte
	if world[RecordSize+88] != 0 || world[2*RecordSize+88] != 0 {
		roster = world[RecordSize : 53*RecordSize]
	}
	files, _, err := formatChildReports(before, in, stats, extra, merc, roster, mobile.Regeneration, int(mercScore))
	if err == nil && roster != nil {
		files["YTRMSG.DAT"] = append(append([]byte{}, before["YTRMSG.DAT"]...), mobile.ShipRadio...)
		if tail.hiring != nil {
			files["YTRMSG.DAT"] = append(files["YTRMSG.DAT"], tail.hiring.radio...)
		}
	}
	return files, err
}
