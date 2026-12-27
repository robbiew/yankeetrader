package qbmaint

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

type lifecycleCase struct {
	name, digest string
	start, days  int
}

func TestActiveMixed(t *testing.T) {
	runLifecycle(t, true, []lifecycleCase{
		{"second1", "a5df6c0489892a08b2c57a89c19e6a40c2d13c1d9b99ed4cedd3ad581197f9de", 309, 1},
		{"second5000", "c54500e8e1bc8356079d6f55ac7da2cf503bbde4744991bb2892068debc24084", 309, 1},
		{"desert", "a3730590d1941794168e17742a27592ed1f5ffc45fbd7bbcdaff1e02e86085af", 309, 1},
		{"fallen", "901bcc4b275956c3e2a0ffa223e3f9a87758104d23ec5a9fc0e76fe8d6288b71", 309, 2},
		{"guard1", "44d371d7c72ad855435636ec718ab641784950ec90822928af909f10b7b08de4", 309, 1},
		{"mix100", "58df1745c7959291842a4591336ac03060ab634e77399d4f0d69bace9dd15e77", 309, 2},
		{"mix5", "6120d64bbe6dafb28ac571e4b5e373e63661304a4bd05a5508e1c3308d70efc8", 309, 1},
		{"guard5", "7c52f432ea5b6a3817f0f66bdcbd1a903b54296565e261487bdc0ab08247d2d3", 309, 1},
		{"base200", "8e131f9cc6ebb9b9242b4bdb580dc3d740130304f45393cf3a3514e37dda5486", 309, 2},
		{"base5", "1eaeeaea0de94660a618df6549ba6e410c4993b82634a75940dbbbba775aa3c0", 309, 1},
		{"guard100", "d62ab1c8b6eb22e1bf77124cc8c9b81321386bd4d5c366d94aac2c8f1b289f75", 309, 1},
		{"hold100", "c2522b9af47afbb87aa5dfeeb4065f6cbc2eb9036acb624438fba8e16ab6de3b", 309, 2},
	})
}
func TestActiveLifecycle(t *testing.T) {
	runLifecycle(t, false, []lifecycleCase{
		{"m2364", "0b9693d5c5bc11db46925ceaa3a641a29306db9ae7cee6779792b93115707e1b", 309, 2},
		{"s501", "c01ac014719b322bf16019a3bcb33598beb837664a9be7055e8623efb0e1d03e", 309, 1},
		{"c501", "4ae83602312df696cba75ce25fb3d1f439f4cf0a2bb563a289a967a2f70723f4", 309, 1},
		{"s2", "47d59240ddd9d8a660b78dda1cbfa46095204f02c1ee3e1e669c405d61aeff60", 309, 1},
		{"p2", "f5a15d408f2f8ea3e3818af381918ebee6f4c61ad1c882e7f7ffcf1c358bffc5", 309, 1},
		{"p501", "4f40a155b181e48188744cb215373b0b5216edfca86827b4932df5d1c002be02", 309, 1},
		{"raid5", "04bc9ce179587ee332381bd8320fb1370b77747f30696dd19ff3638506f1d6e7", 309, 1},
		{"raid351", "6087d1659c8343f7f078e2d723af4f59579e7df2c0936ce410a4625290ca3b9c", 309, 1},
		{"raid97337", "d18671dcce90ed61c052332baf49defb03df35a907fea0b4c814b134e86879cd", 309, 1},
		{"raid900", "92f170b4f84089e0670e12a7e75a29769324e1fbdff5fd64cbaefb6e4a53f2bd", 309, 1},
		{"dual", "749267ed9640c498b0fbc2c2c7a9f4d5c720e58b02d2fec037c865df5c239439", 309, 1},
		{"pursuit", "3f004d712f56aebb1a07b77423e2e326c92e16f9641da2577eef3d31d2fd90b6", 309, 1},
		{"jackpot", "b7c9540a813f2c61f0837683622afe961dc1e63e2b8c2da619dbc8243152d358", 309, 2},
		{"delete", "639a25cbf15768063e3f15573eff8eff17f2adf845eeedbf38be381e27a3a058", 309, 2},
		{"lottery", "933e04c7245aad81a16fdf52feaea1b5583a0443ef12c4e2ecb72f06670f419b", 298, 2},
		{"overlap", "75ac57c6362514a268952d5811e8fb850870967d8e47cc1b5a23f531b8d9b1b4", 309, 2},
		{"revenge", "0eb357995e39dbc756cc4907f496222072c9e165a72191040d5acc41206a7453", 309, 1},
		{"survive", "63dc085518859ed43fd3babea6b48d42eb08e5c8de8380b741d1873aed7e6edb", 309, 2},
	})
}
func runLifecycle(t *testing.T, mixed bool, cases []lifecycleCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := readObservations(t, "lifecycle_"+tc.name, tc.digest)
			if digest, ok := aftermathDigests[tc.name]; ok {
				data["310"] = readObservations(t, "aftermath_"+tc.name, digest)["310"]
				tc.days++
			}
			before := data[fmt.Sprint(tc.start)].Before
			rows, err := ReplayActiveChain(before)
			if err != nil || len(rows) != tc.days {
				t.Fatal(err)
			}
			for i, row := range rows {
				d := data[fmt.Sprint(i+tc.start)]
				if row.Day != tc.start+i || len(row.Files) != 6 || len(d.After) != 6 {
					t.Fatal("incomplete day")
				}
				if i > 0 && !maps.EqualFunc(rows[i-1].Files, d.Before, bytes.Equal) {
					t.Fatal("discontinuous day")
				}
				for k, b := range d.After {
					exactActive(t, fmt.Sprint(row.Day, k), row.Files[k], b)
				}
				d.check(t, "8d", row.Startup)
				switch tc.name {
				case "m2364", "s2", "s501", "c501", "p2", "p501":
					if i == 0 || tc.name == "m2364" {
						checkActiveAssault(t, tc.name, row)
					} else {
						checkAftermath(t, tc.name, rows)
					}
				}
				if _, ok := d.Traces["46af"]; ok {
					d.check(t, "46af", row.BeforeDesertion)
					if i == 0 {
						d.check(t, "61b2", row.BeforeGround)
					}
				}
				if _, ok := d.Traces["4fbf"]; ok {
					d.check(t, "4fbf", row.BeforeJoin)
					r := qbrng.New(row.BeforeJoin)
					if r.Float32() <= .95 {
						t.Fatal("expected attack")
					}
					d.check(t, "50b4", r.State())
					w := row.Files["YTDATA.DAT"]
					sector := w[2414*RecordSize:]
					defense, owner := 0, 0
					result := "The Mercenaries Won!"
					if tc.name == "raid5" {
						defense, owner = 90, 3
						result = "The Mercenaries Lost!"
					}
					if portSingleValue(activeRaw(sector, 81)) != float64(defense) || portSingleValue(activeRaw(sector, 85)) != float64(owner) || !bytes.Contains(row.Files["YTNEWS.DAT"], []byte(result)) {
						t.Fatal("human battle outcome")
					}
					if len(row.Files["YTRMSG.DAT"]) != 172 {
						t.Fatal("unexpected attack mail")
					}
				}
				if mixed && i == 0 {
					checkMixedSequence(t, tc.name, row)
					stops := readCheckpoint(t, "mixed", tc.name, "19b6d7d52a3aea50601fa0647eb30a982825b85df7a568793877cc5f11fabaf0")
					stops.check(t, "3348", row.BeforeCandidate)
					if tc.name != "second5000" {
						stops.check(t, "61b2", row.BeforeGround)
					} else if row.BeforeGround != 0 {
						t.Fatal("unexpected planetary combat")
					}
					if tc.name == "second1" || tc.name == "second5000" {
						// One slot precedes R. Two combat rounds against Q precede R's first round.
						r := qbrng.New(row.BeforeCandidate)
						r.Float32()
						if binary.LittleEndian.Uint32(stops.sample(t, "3348-2-564")) != r.State() {
							t.Fatal("second player scan")
						}
						if want := binary.LittleEndian.Uint32(stops.sample(t, "5a25-3-564")); want != row.BeforeSecondShip {
							t.Fatalf("next combat got %x want %x", row.BeforeSecondShip, want)
						}
					}
					stops.check(t, "46af", row.BeforeDesertion)
				}
				if tc.name != "lottery" {
					d.check(t, "3c0e", row.BeforeScan)
				}
				if _, hit := d.Traces["5a25"]; hit {
					d.check(t, "5a25", row.BeforeFighters)
				}
				d.check(t, "537e", row.BeforeLottery)
				rng := qbrng.New(row.BeforeLottery)
				selectPlayer := rng.Float32() >= .5
				d.check(t, "5386", rng.State())
				if selectPlayer != (row.LotteryCandidate != 0) {
					t.Fatal("lottery gate")
				}
				if row.BeforeProduction == 0 {
					if selectPlayer {
						last := row.Seeds[len(row.Seeds)-1]
						if last.Clock.Caller != 0x53b4 {
							t.Fatal("expected player selection")
						}
						rng.RandomizeMBF(last.Clock.Timer)
						if row.LotteryCandidate != 2+int(rng.Float32()*50) {
							t.Fatal("wrong candidate")
						}
					}
					if row.FinalState != rng.State() {
						t.Fatal("unexpected lottery tail")
					}
				}
				if i == 0 && (tc.name == "lottery" || tc.name == "jackpot") {
					checkProduction(t, tc.name, row)
					want := map[string]int{"lottery": 12, "jackpot": 3}[tc.name]
					if row.LotteryCandidate != want {
						t.Fatal("wrong winner")
					}
				} else if tc.name == "m2364" && i == 1 {
					checkAwardDraws(t, d, row)
					if row.LotteryCandidate != 2 || len(row.Files["YTRMSG.DAT"]) != 344 || !bytes.HasPrefix(row.Files["YTRMSG.DAT"], rows[0].Files["YTRMSG.DAT"]) {
						t.Fatal("private message continuity")
					}
				} else if row.BeforeProduction != 0 {
					t.Fatal("unexpected award")
				}
				if tc.name == "lottery" {
					old := observations(t)["lottery-all-clock-0"]
					if i == 1 {
						old = extensions(t)["growth"]
					}
					if !maps.EqualFunc(old.Before, d.Before, bytes.Equal) || !maps.EqualFunc(old.After, row.Files, bytes.Equal) {
						t.Fatal("prior lottery control diverged")
					}
				}
				verifyHelpers(t, d, row)
			}
			if _, err := ReplayActiveChain(before); err != nil {
				t.Fatal("mutated input", err)
			}
			for k, b := range before {
				bad := maps.Clone(before)
				bad[k] = append(bytes.Clone(b), 0)
				if rows, err := ReplayActiveChain(bad); err == nil || rows != nil {
					t.Fatal("accepted drift", k)
				}
			}
		})
	}
}

// The independent runs stop before each of eight production draws and
// immediately after the bank draw. No states are passed into the replay.
func checkProduction(t *testing.T, name string, row ActiveDay) {
	t.Helper()
	d := readCheckpoint(t, "lifecycle", name, "010227a55496c006b0b66e4226a8f50d895dca65b8ab1f725ed710b2c83e4bbc")
	d.check(t, "85", 5)
	startup := qbrng.New(5)
	startup.RandomizeMBF([4]byte(d.sample(t, "85")))
	if startup.State() != row.Startup {
		t.Fatal("startup seed")
	}
	checkAwardDraws(t, d, row)
}
func checkAwardDraws(t *testing.T, d observation, row ActiveDay) {
	rng := qbrng.New(row.BeforeProduction)
	for _, site := range []string{"5513", "551e", "5541", "554c", "5570", "557b", "55f5", "5622"} {
		d.check(t, site, rng.State())
		rng.Float32()
	}
	d.check(t, "562a", row.FinalState)
	if row.FinalState != rng.State() {
		t.Fatal("award draw count")
	}
}

// Check the source search limit independently of final destinations. Each
// fallback begins a group search in these day-309 controls.
func checkMixedSequence(t *testing.T, name string, row ActiveDay) {
	t.Helper()
	total, streak, full := 0, 0, 0
	for _, seed := range row.Seeds {
		switch seed.Clock.Caller {
		case 0x320a:
			streak = 0
		case 0x3284:
			total++
			streak++
			if streak > 25 {
				t.Fatal("candidate search exceeded limit")
			}
			if streak == 25 {
				full++
			}
		}
	}
	want, limit := 19, 0
	switch name {
	case "fallen", "guard1", "base5", "base200":
		want = 20
	case "second1":
		want, limit = 111, 3
	case "guard5":
		want, limit = 142, 5
	case "guard100":
		want, limit = 275, 10
	}
	if total != want || full != limit {
		t.Fatalf("candidate draws %d, full searches %d", total, full)
	}
	var lines []string
	switch name {
	case "second1":
		lines = []string{"REVENGE!", "Q : lost 1, dstrd 1 (Player Killed)", "R : lost 0, dstrd 1 (Player Killed)", "7 Xannor attacked"}
	case "second5000":
		lines = []string{"REVENGE!", "Q : lost 1, dstrd 1 (Player Killed)", "R : lost 122", "R : lost 494"}
	case "mix100":
		lines = []string{"R : lost 104", "Q : lost 1, dstrd 3", "64 Xannor attacked", "Q : lost 231"}
	case "base200":
		lines = []string{"REVENGE!", "Player Killed", "R : lost 122", "R : lost 90", "404 Xannor attacked"}
	case "desert":
		lines = []string{"19 fighters in sector 300", "37 fighters in sector 1200"}
	}
	news := row.Files["YTNEWS.DAT"]
	for _, line := range lines {
		_, rest, found := bytes.Cut(news, []byte(line))
		if !found {
			t.Fatal("missing or out of order", line)
		}
		news = rest
	}
}

func checkActiveAssault(t *testing.T, name string, row ActiveDay) {
	t.Helper()
	stops := readCheckpoint(t, "assault", name+fmt.Sprint(row.Day), "b107f32206b7ea3cb03ac65fb163b925ae41c944cbc8a039825ddc1be18fd32a")
	w := row.Files["YTDATA.DAT"]
	value := func(r, o int) float64 { return portSingleValue(activeRaw(w[(r-1)*RecordSize:], o)) }
	if name == "m2364" {
		if value(2415, 81) != 97437 || value(2415, 85) != 3 {
			t.Fatal("reinforced deployment")
		}
		if row.Day == 309 {
			stops.check(t, "4fbf", row.BeforeJoin)
			mail := row.Files["YTRMSG.DAT"]
			if len(mail) != 3*86 || !bytes.Equal(mail[172:], activeMail(3, -2, " *** 97337 of our boys joined your defense force in Sector 2364!")) {
				t.Fatal("reinforcement notice")
			}
		} else {
			stops.check(t, "25a0", row.BeforeTop)
			r := qbrng.New(row.BeforeTop)
			r.Float32()
			stops.check(t, "260e", r.State())
			if value(52+12, 105) != 849 || value(52+13, 105) != 0 || value(52+15, 105) != 849 {
				t.Fatal("low HQ allocation/return")
			}
		}
		return
	}
	stops.check(t, "632e", row.BeforePlanetGate)
	r := qbrng.New(row.BeforePlanetDamage)
	for _, site := range []string{"6351", "6383", "63ae"} {
		stops.check(t, site, r.State())
		r.Float32()
	}
	for _, site := range []string{"632e", "6351", "6383", "63ae"} {
		want := row.DamageRounds
		if site == "632e" {
			want = row.PlanetRounds
		}
		b := stops.sample(t, site+"-65535-564")
		if count := 65535 - int(binary.LittleEndian.Uint16(b)); count != want {
			t.Fatalf("site %s DOS %d Go %d", site, count, want)
		}
	}
	if value(4115, 77) != 0 || value(4115, 73) != 0 {
		t.Fatal("depleted ground must lose title")
	}
	sameTick := name == "p2" || name == "p501"
	if sameTick {
		for _, o := range []int{57, 61, 65, 69, 113, 125, 129} {
			b := activeRaw(w[4114*RecordSize:], o)
			if b[3] != 0 || b == [4]byte{} {
				t.Fatalf("missing zero residue at %d", o)
			}
		}
	}
	destroyed := name == "s2" || name == "p2"
	if (value(4115, 85) == 0) != destroyed || (value(2610, 93) == 0) != destroyed {
		t.Fatal("planet linkage")
	}
	for i := 0; i < 3; i++ {
		rate, stock := value(4115, 45+4*i), value(4115, 57+4*i)
		if (rate == 0) != destroyed || rate >= 501 {
			t.Fatal("damaged rate")
		}
		want := float64(float32(rate) * 10)
		if sameTick {
			want = 0
		} else if name == "s501" {
			want = 501
		}
		if stock != want {
			t.Fatalf("warehouse %d got %v want %v", i, stock, want)
		}
	}
}

func verifyHelpers(t *testing.T, d observation, row ActiveDay) {
	t.Helper()
	counts := checkSeeds(t, d, row)
	for family, site := range map[int]string{1: "7900", 2: "7946"} {
		if d.Traces[fmt.Sprintf("%s-%d-state", site, counts[family]+1)] != nil {
			t.Fatal("omitted helper", site)
		}
		exactActive(t, site, d.sample(t, site+"-end"), []byte{1, 0, 'C', '!'})
	}
}
