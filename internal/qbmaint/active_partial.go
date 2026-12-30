package qbmaint

import (
	"crypto/sha256"
	"fmt"
)

// ReplayNovemberPartialPorts returns the post-tax port block for a retained
// stock-only edit to the five-million Base. As in ReconstructNovemberScan,
// callers authenticate 2,004 measured clock positions from the same run.
// No predicted schedule or admission to a playable profile is implied.
func ReplayNovemberPartialPorts(before []byte, rate int, positions []int64) ([]byte, EvolvedPortStats, error) {
	switch fmt.Sprintf("%x", sha256.Sum256(before)) {
	case "6ece4b9aa1ddc5bc4ca96bb9a7ae12d5eae5420bc5962600337e88bd14112a1e", // quarter
		"27e52f6e690d95288efdcef1a9666c11fca477749b4f00d8d2ad8927e194e3ef", // empty
		"b377b715c33c9180a58bea52af3fdc881a03549d39e67048b0cf1b05b443a3fc", // half
		"fedcefb7c43c9a5f199a97714f0f2c81adf47059ed53f0f726bb8adde53bcd77", // eight days
		"30ec59819ee09c80e0e8fb7200f7e2b18c326f40480066da89ecb9ebc5a4194a", // mixed
		"3f9f5f208d07bd022ea49bce9038bc1bcf0dca2ef3ef9684ee382d3732bd2165", // below opening threshold
		"babd7addd834a0032ef0854ae55b2836ccea290c9b840cd06e7a198c6c0de9b5", // nearest
		"16c8689590058e0ef91e37aed2c21ccb804b43e3f4f8e54c2b50f7f5e3c1ed5e": // above
	default:
		return nil, EvolvedPortStats{}, fmt.Errorf("unqualified partial inventory")
	}
	scan, err := ReconstructNovemberScan(rate, positions)
	if err != nil {
		return nil, EvolvedPortStats{}, err
	}
	m := new(midnightTiming)
	for i, day := range scan.Ports.Days {
		if day == 311 && m.dateChange == 0 {
			m.dateChange = i + 1
		}
		if portSingleValue(scan.Ports.TimerMinutes[i]) < 1 && m.timerWrap == 0 {
			m.timerWrap = i + 1
		}
	}
	block, stats, err := portEconomy(before, scan.Ports, portProfile{survivor: true, hiring: true, titled: true, partial: true, midnight: m})
	if err != nil {
		return nil, EvolvedPortStats{}, err
	}
	balance, _ := integer([4]byte(before[treasuryOffset:]))
	net := encode(balance - hiringTax(balance))
	copy(block[treasuryOffset-PortStart:], net[:])
	return block, stats, nil
}

// EstimateNovemberInventory uses the fixed 60-byte launch with the three
// full layouts and four partial layouts. This is a timing estimate only.
func EstimateNovemberInventory(rate int, ports []byte) (NovemberEstimate, error) {
	if rate < 10000 || rate > 15000 || len(ports) != PortCount*RecordSize {
		return NovemberEstimate{}, fmt.Errorf("invalid November rate or port size")
	}
	if fullNovemberLayout(ports) {
		// Both fits are available on full inventories. Average absolute
		// positions before assigning ticks, keeping the original API intact.
		old, err := EstimateNovemberBase(rate, ports)
		if err != nil {
			return NovemberEstimate{}, err
		}
		v := inventoryEstimate(int64(rate), ports, 125)
		for i := range v.Date {
			v.Date[i] = (old.Date[i] + v.Date[i] + 1) / 2
			v.Timer[i] = (old.Timer[i] + v.Timer[i] + 1) / 2
		}
		return v, nil
	}
	if !partialNovemberLayout(ports) {
		return NovemberEstimate{}, fmt.Errorf("unknown November port inventory")
	}
	return inventoryEstimate(int64(rate), ports, 85), nil
}

func partialNovemberLayout(ports []byte) bool {
	switch fmt.Sprintf("%x", sha256.Sum256(ports)) {
	case "f1877d04ced45907c6c8113e7a8aa35e67e6e06621e58999d871eaa7928af9d5",
		"de24548d723979234be35081c1b84a83c861675a41295bdf87cb69c450196a8d",
		"e6e00c0a7354cd5b7c85d919308e8dfe067fc3ee5f5a416deefac3589d3e6dcd",
		"6a587d7fa894391003ef1d61819fb389e24a0e3572ea71b2494672b8a238234d":
		return true
	}
	return false
}

// Estimate which comparisons succeed after approximately two production
// days. Exact elapsed time and promotion decisions stay in portEconomy.
func inventoryWork(record []byte, i int, n int64) int64 {
	cost := int64(8684) + (217700+n/2)/n
	if i == 0 {
		cost += 2746
	}
	if i >= 512 {
		cost -= 18
	}
	var largest float64
	for j := 0; j < 3; j++ {
		stock := portSingleValue([4]byte(record[49+j*4:]))
		rate := portSingleValue([4]byte(record[61+j*4:]))
		switch {
		case stock == 0:
			cost -= 76
		case stock > 9*rate:
			cost += 306
		case stock > 7*rate:
			cost += 3
		}
		if cargo := stock + 2*rate; cargo > largest {
			largest = cargo
			if j == 1 {
				cost += 68
			}
			if j == 2 {
				cost += 64
			}
		}
	}
	return cost
}

// A cost error near a slice edge can move subsequent reads to another
// slice. Average paired positive/negative perturbations through the
// nonlinear I/O model. The local sequence never touches the game RNG.
func inventoryEstimate(n int64, ports []byte, spread int64) NovemberEstimate {
	_, start, first := novemberRate(n)
	out := NovemberEstimate{Startup: start}
	var work [PortCount]int64
	for i := range work {
		work[i] = inventoryWork(ports[i*RecordSize:], i, n)
	}
	const pairs = 8
	for seed := uint32(1); seed <= pairs; seed++ {
		for _, sign := range []int64{-1, 1} {
			state, date := seed, first
			for i, step := range novemberHeap {
				timer := date + 3349 + (99000+n/2)/n
				if step.beforeTimer > 0 {
					timer += 34550
				}
				out.Date[i] += date
				out.Timer[i] += timer
				if i == PortCount-1 {
					break
				}
				state = 1664525*state + 1013904223
				seek := timer + work[i] + sign*((int64(state>>24)-128)*spread/128)
				tick := timer * 1193182 / (65536000 * n)
				switch {
				case tick == 19:
					seek -= 375
				case tick > 19:
					seek -= 178
				}
				if step.beforeSeek > 0 {
					seek += 34550
				}
				date = novemberIO(seek, n)
				if step.beforeDate > 0 {
					date += 34550
				}
			}
		}
	}
	for i := range out.Date {
		out.Date[i] = (out.Date[i] + pairs) / (2 * pairs)
		out.Timer[i] = (out.Timer[i] + pairs) / (2 * pairs)
	}
	return out
}
