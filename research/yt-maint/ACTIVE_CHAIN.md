# Active-world maintenance replay

`qbmaint.ReplayActiveChain` accepts exactly the six initial files of each
qualified October 25 or November 5 control. The input fingerprint covers each file in filename
order, including the empty radio file. Each second day consumes the complete Go
output of the first. No observed intermediate world, event list, state trace
or expected report is read by the replay. This is a research API only.

## Input and clock contract

Start with the existing one-group hiring child 1 before files. Use the
archive name directory and the no-ship template for record 2. Keep its
name bytes and initialize the numeric fields as in
[the acquisition script](../../scripts/recover_active_chain.py). Q is alive
in sector 7 with 10 fighters, 10 holds, 100 credits, score 26,100 and cloak
0.25. Port two has 100 credits. No player owns deployments or ports.

For the original one-player control, the guest requests November 5 and 6, 2026 at 00:00:02 with 2,000,000
CPU cycles. Each launch starts fresh. Both pre-seed probes show state 5 and raw input `f628fc81`. The replay negates 1.97 seconds
for the startup seed and uses 1.97/60 for all 1,000 port and three planet
timestamps. Constant economic timing is a model checked against the saved
bytes. We did not probe each economic TIMER read. The report clock is
00:00:02. Positive helper TIMER readings change from 1.97 to 2.03 at
family-one call 39 on day 309 and call 42 on day 310. All four
family-two allocations use 1.97. The explicit interleaving is specific
to these two schedules.

## Verification

The original DOS program completed twice for each input with identical
files and console logs. Only the first unmodified result supplies the
next DOS day. Additional isolated guest runs stop at individual sites.
The script reuses the first-hit and ordinal hooks on temporary YTMAINT
copies. BRUN30 stays original. Each ordinal yields the pre-reseed state,
caller and raw TIMER in three separate runs. A further counter probe per
family checks exhaustion. Instrumentation can change timing. These are
repeatable checkpoints across separate executions, not a continuous
unmodified execution trace. The older host observer is pinned to a
different DOSBox build and was not used.

| Day | Startup | Top scan | First arrival | Lottery gate | Final | Family 1 / 2 |
| --- | --- | --- | --- | --- | --- | --- |
| 309 | a90a05 | bbd156 | 0a94f4 | 0a2dbe | 5c8d89 | 45 / 3 |
| 310 | a90a05 | bbd156 | cacae7 | 1bca99 | 62e2f8 | 45 / 1 |

In the original profile the tests compare every byte of YTDATA.DAT, YTNAME.DAT, YTNEWS.DAT,
YTYNEWS.DAT, YTRMSG.DAT and YTSCORE.ASC on each day. This includes
unchanged fields, the cloak and score, daily watermark, tax of 10 then 9,
one hire, movement and the second day's two unsuccessful assaults on the
Mercenary Base. Both days skip lottery selection. The single eligible name
accounts for one detection draw before fallback. The controls below extend that coverage.

## Combat, ownership and rankings

The [additional controls](../../scripts/recover_active_extensions.py)
start with the same funded port. They modify disposable before files only.
The two days use the same launch times and cycle setting as the original.
Each row below covers both days and all six files. Counts include both
helper families. Each helper is checked against its caller, raw TIMER and
pre-seed state, independently of the full-file comparison.

| Profile | Day 309 calls | Day 310 calls | First family-one call at 2.03s by day |
| --- | ---: | ---: | --- |
| Original | 48 | 46 | 39 / 42 |
| Solo captain | 50 | 45 | 33 / 35 |
| Captain and teammate | 50 | 45 | 33 / 34 |
| Captain with deployment | 49 | 50 | 33 / 38 |
| Two named teams | 48 | 46 | 39 / 42 |

The five chains give 60 byte-for-byte file comparisons and 477 helper
checks. The second day always starts with the preceding Go result. The
schedule uses observed timer boundaries and caller order. Go calculates
the actual routes, rolls, casualties, asset changes and reports and rejects
a different sequence of helper requests.

* In three controls Q commands one fighter in sector 712. The pre-combat
  state is `c1fa69`. Each side loses one fighter. The captain dies,
  loses the title at record 3054 and leaves the roster. The raw captain
  field remains. Both private messages survive the next day. Death
  leaves the named slot present. With no living teammate, the second
  morning skips detection and uses the NPC leader for percentages.
* With R eligible, R leads at 26,900. The additional deployment control
  gives Q 37 fighters in sector 1200. They change owner to the Mercenaries,
  move to 2378 and are lost to mines in sector 712 the next day. The
  test checks all physical records, the faction ledger and both newspapers.
* The separate ranking control gives Orion one member and Lyra two.
  Lyra ranks first at 54,600. Orion ranks second at 26,100 and 47.80%.
  S leads the individual table at 27,700. This checks independent team
  and player denominators, names, ordering and padding on both days.

These cases support one detection draw when an eligible positive score
exists. They do not determine the general hunting or tie-breaking rules.
The lifecycle and mixed controls below extend those five starting worlds. The intact six-file outputs are
research results and are not installed as playable saves.

## Separate active controls

Two isolated October 25 midnight controls use 200,000 cycles. The
strong-ship run agrees with the existing world and four retained reports.
The guest measured `460899` at the first arrival and `5c28f8` before
fighter combat. This confirms the earlier prediction for this case alone.
The lottery-all-clock-0 gate measured `0ea45d` and the first production
step measured `b8ba31`. The conditional lottery model matches both.
These observations do not establish every inferred clock in the older
ship and lottery matrix.

### Next-day award growth

`ReplayLotteryGrowth` computes the day 298 award from the original before
world using the existing conditional midnight schedule. Player 12 wins
slot 45, record 4096. The test checks that the native October 26 input
equals all six files of the October 25 control. Go uses its own award
record. It preserves the inherited date zero, so the elapsed interval
caps at ten days. Ground rises from 77 to 366 and the bank goes from
282,235.6875 to 310,459. The entire 137-byte record matches.

Two independent stops at `16a9` on visits 3 and 4 show `dc759b` before
the award's economic rolls and `b097fc` afterward. The first helper
sees `6341fa` after 15 draws across five planets. That isolated test checks record
growth and draw order. The full chain below also checks all six files.

### Midnight port discrepancy

The historical [host log](../yt-maintenance-lottery/dos/lottery-all-clock-0/dosbox.log)
records DOSBox Staging 0.83.0 at 200,000 cycles. Only 0.83.1 was available.
With identical original input and guest binaries, the new run at 200,000
matches the four retained side files. The first nonzero TIMER/60 moves
from record 3592 to 3604. Records 3592–3603 have `00004800` instead of
`0e745a76`. This accounts for 48 timestamp bytes. Recomputing production
and rate promotion accounts for the other 55 bytes. `ReplayLotteryPorts`
matches all 137,000 bytes in each measured block from the before file
and the specified first tick.

| Cycles | First nonzero record | World bytes different from historical |
| ---: | ---: | ---: |
| 195,500 | 3591 | 7 |
| 195,700 | 3592 | 0 |
| 196,000 | 3593 | 9 |
| 200,000 | 3604 | 103 |

At 195,700 cycles the world matches but the first route error reports
sector 365 instead of 400. The top helper still reads 0.05 seconds.
The first allocation, fallback and candidate helpers read 0.10 instead
of 0.05. Go reproduces both reports with those inputs. The original
observations remain intact. The cycle sweep establishes sensitivity to
timing. It does not isolate the emulator change responsible for the
historical timing or establish a universal replacement cycle setting.

## Whole-world lifecycle controls

The [acquisition script](../../scripts/recover_active_lifecycle.py) defines
the precise input edits. Each row is a separate initial fingerprint.
The tests compare every byte of six files per day and check native input
continuity. Calls below combine both helper families per day.

| Case | Days | Calls | Observed result |
| --- | --- | --- | --- |
| lottery | 298–299 | 62 / 59 | Player 12 wins slot 45 at sector 2165. The planet grows next day and HQ regenerates 19,980 fighters. |
| survive | 309–310 | 47 / 51 | Q in 2321 loses 9 then 147 of 5,000 fighters. The next day regenerates 1,119 Xannor from the stored score of 559,500. |
| overlap | 309–310 | 52 / 49 | Q dies, releasing titles 3054 and 3055. Forces of 19 and 37 change faction. Day 310 includes a 19-defender engagement. |
| dual | 309 | 53 | Q and R die in order in sector 712. Three titles clear. Deployments at 300, 901 and 1200 transfer 61 fighters in total. |
| revenge | 309 | 50 | The positive pointer clears. Groups 2–15 reach 250, groups 16–20 reach 712. Diagnostic cloak 1.5 prevents combat. |
| pursuit | 309 | 49 | Fourteen attacking groups lose to Q at 2321. Q retains 1,415 fighters. |
| jackpot | 309–310 | 50 / 61 | At 712 Q survives 18 attacks with 2,340 fighters. Group 20 leaves 16 fighters and a mine. R wins slot 64 at 2507. |
| delete | 309–310 | 50 / 45 | Q last played on day 296 and dies on 309. Day 310 clears the name length and two mail status fields, keeps both bodies, prints deletion before the Xannor report and ranks R. |

October uses the original lottery input, 200,000 cycles at midnight,
then 2,000,000 cycles at 00:00:02. Both days also agree with the earlier
independent award and growth archives. The first day uses the 3604 port
boundary. Four existing planets produce after a single tick. Five produce
on the following day. The route errors come from a blocked HQ with all
19 pointers returning there. The day 299 input includes the prior news,
radio, world and board without any fixture substitution.

November uses the funded pair control and the same clocks as the original
November tests. In the survival case, 49 further draws separate slot 2's
victory from the next helper. The model finishes scanning the remaining
slots even after the group loses. In the jackpot case ordinary combat
stops at group 19. These interpretations agree with the intermediate
states and files. They do not establish every dispatch or hunting branch.

The funded award inherits day 11 from inactive record 4115. On day 310,
the capped ten-day update raises its ground force from 88 to 445 and
bank from 349,112.875 to 384,024. The stored leader score of 309,100
funds 618 new fighters. The cache has only HQ and group 20 left, so
18 allocations run before the lottery selects an inactive slot.

The eight cases add 78 file comparisons, 678 caller/TIMER/state triples,
26 helper exhaustion checks and 56 first-hit comparisons. Separate stops
on both award days measure startup, six rate operands, ground, bank and
the state after the bank draw. The last sampled states are `484099` and
`595f76` respectively. These measurements are independent executions.
The schedules, including the inferred timing of economic reads, do not
predict clock ticks on other hosts. No general DOS writer or change to
playable maintenance follows from this evidence.

## Mixed encounters and pursuit

[Twelve DOS setups](../../scripts/recover_mixed_encounters.py) reuse the November
funded worlds. The replay starts from their exact six initial files. It
accepts no after files or state corrections. In the four two-day cases
the first day's generated files are the only input to day 310. Through this milestone the
active suite covered 25 starting worlds, 39 days, 234 file comparisons
and 2,439 helper calls.

| Control | Helper calls by day | Observations |
| --- | --- | --- |
| fallen | 48 / 61 | Q dies at sector 250. Group 3 finds the Base on the second candidate. The next day ends the Xannor report with 12 fighters lost to mines at 712. |
| second5000 | 49 | After Q dies, the first candidate is 2559. R survives 13 attacks with 3,441 fighters left. No planet is attacked. |
| second1 | 142 | At the same location R dies in one round. Three searches exhaust 25 attempts each. Nine attacks on the Base follow. |
| guard1 | 48 | One defender belonging to R is lost before Q dies. The next search still reaches the Base. |
| guard5 | 170 | Five defenders are defeated. After Q dies, five groups exhaust the 25-attempt search. The next search succeeds on attempt four. |
| guard100 | 303 | The first group loses. The next defeats 91 remaining defenders and kills Q. Ten searches exhaust the bound before one succeeds on attempt 17. |
| base5 | 49 | After Q dies, 122 attackers meet five defenders at 1434. The remaining 108 attack the Mercenary Base. |
| base200 | 48 / 61 | The first 122 attackers remove 112 of R's defenders. The next 494 lose 90 to the remaining 88 defenders, then 404 attack the planet. Seven fighters are lost to mines the next day. |
| mix5 | 49 | R loses five defenders at sector 301. The same report includes ship and planet encounters followed by a Mercenary mine loss. |
| mix100 | 49 / 55 | Ship reports bracket an attack on the Base. The second day regenerates 1,053 fighters and reports four engagements with Mercenaries. |
| desert | 51 | Q's 19 and 37 fighters switch sides at sectors 300 and 1200, in that order. They enter the same day's movement pass. |
| hold100 | 51 / 50 | At 300 a force of 100 stays with Q on both days. The 37 at 1200 switch sides on the first day. |

### What the controls establish

The [search rules](../yt-xannor-revenge/RECOVERY.md) distinguish a
shared preferred sector from the revenge flag. After a victim dies the
model clears the preference and retains revenge for that day. A failed
candidate can consume 50 player checks. The 100-defender case uses 275
candidate calls. The model generates those calls from the search loop.
Only the TIMER transition ordinal for each helper family is specified
during mobile movement. The later hiring and movement schedules still
use explicit typed clocks. Each admitted day must match the observed
caller, raw TIMER and state before every reseed, plus the exhaustion
probe for each family.

The combat ledger records events in traversal order. It accounts for
human losses separately from Mercenary losses and reconciles retained,
transferred and deserted fighters. The [desertion rule](../yt-mercenary-maintenance/RECOVERY.md)
tests a strict `RND * 100 > fighters` after an eager roll on each occupied
sector. The original [planet](../yt-xannor-planets/RECOVERY.md) and
[ship](../yt-xannor-ships/RECOVERY.md) controls remain separate evidence.

The 12 setups add 96 full-file comparisons and 1,284 helper comparisons.
Two unmodified DOS runs agreed on each of the 16 days. The separate
checkpoint pass adds 37 observations. It checks the first candidate
player scan (`3348`) and desertion draw (`46af`) for each setup and the
first ground draw (`61b2`) for all except `second5000`. In both second-player
setups it also samples the RNG at the second player check and the third
fighter round (`5a25`). Q's two rounds precede R's first round. These
checks constrain the inferred sequence without measuring every draw.
These 12 controls screen the Mercenary Base. The following controls
use a separate human planet.

## Human planets and reinforcement

The [acquisition script](../../scripts/recover_active_assault.py) builds
six additional starting worlds from `fallen`. For the five planet cases
it reuses the slot-64 record from the earlier jackpot, places it at
sector 2559 and edits the starting economy. Only that initial record comes
from the old lottery outcome. The Go replay receives six initial files
and computes every subsequent field. Through this milestone the active suite covered
31 starting worlds, 46 days, 276 file comparisons and 3,661 helper calls.

| Case | Starting conditions | DOS result | Helper calls |
| --- | --- | --- | ---: |
| s501 | One day elapsed, rates 501, empty warehouses | Nine attacks. R loses title. Each warehouse retains 501. | 120 |
| c501 | As above with 4,500 in each warehouse | Each stock falls to ten times its final rate. | 120 |
| p501 | Same day and minute, rates 501, inherited bank | Nine attacks. Neutral planet survives with empty warehouses. | 120 |
| s2 | One day elapsed, rates 2 | Third attack destroys the planet. | 386 |
| p2 | Same day and minute, rates 2, inherited bank | Third attack destroys the planet. The post-economy bank of 349,112 remains in the inactive record. | 386 |
| m2364 | R owns 100 fighters on a Mercenary route | 97,337 join. Three messages survive into the next day and a fourth arrives. | 47 + 43 |

The [planet rules](../yt-xannor-planets/RECOVERY.md) spend the single
ground unit first. Zero ground clears title even when an attack fails.
The game assigns owner zero, never Xannor ownership in these controls.
Each high-rate world consumes 2,234 production decisions including 1,126
damage rounds. Rates above 500 trigger the 450 batch, then fighting
continues in single units. Each low-rate world uses 35 decisions with
14 damage rounds. Deletion clears the sector link and active name length.
The replay retains the other record bytes and emits the destruction line
in encounter order.

The seven empty stock fields in the same-tick cases have zero exponents
and nonzero mantissas. Computing the production operand before multiplying
by zero reproduces those mantissas. The bank and time both vary between
the one-day and same-tick cases. This verifies the bytes for these inputs
without isolating all possible clock or bank values. The first late TIMER
sample in helper family one is call 101 for rates 501 and 223 for rates 2.
Family two changes at call 3 for rates 501 and stays early for rates 2.
The independent comparisons test the whole schedule, including every
caller and pre-seed state. They do not predict host timing.

In `m2364`, the [Mercenary decision](../yt-mercenary-maintenance/RECOVERY.md)
keeps R as owner. The next day starts from Go's six prior outputs.
The stored score 9,770,600 supplies 19,541 new fighters. R is detectable
in protected sector 7, so a second targeting draw precedes fallback.
When HQ falls below score divided by 2,000, empty slots stay empty and
remaining groups return to HQ. The lottery awards Q a planet in sector 526.
The 344-byte message file starts with both earlier combat notices and
R's reinforcement notice.

Seven days add 55 first-hit checks in the main fixtures, 14 helper
exhaustion checks and 1,222 caller, time and state comparisons. Separate
runs add 23 first-hit checks and 20 site counts for the production,
reinforcement and targeting decisions. Each acquisition compares two
unmodified runs before using disposable, individually instrumented runs.
The host and executable hashes are checked. Go rejects unrecognized initial
files. General occupation, arbitrary schedules and production save integration remain open.

## Mercenary attacks and planet aftermath

The [DOS controls](../../scripts/recover_active_aftermath.py) use the
same measured emulator and executable hashes. The four attacks start from
`fallen` with R defending sector 2364 and 51 occupied sectors from 1001
through 1051. The extra defenders advance the eager desertion rolls. Go
computes the decision from that stream, then enters the existing casualty
loop without repeating the decision. Separate DOS stops at `4fbf` and
`50b4` check both RNG states. The threshold is strict at .95. None of
these samples tests exact equality.

| Control | Mercenaries | R's defense | Result at the encounter |
| --- | ---: | ---: | --- |
| raid5 | 5 | 100 | R retains 90 fighters and title. |
| raid97337 | 97,337 | 100 | 97,232 continue. |
| raid351 | 351 | 350 | 174 continue. |
| raid900 | 900 | 350 | 723 continue. |

The larger paired defenses exercise the 150-fighter batch while both
forces exceed 200, then single losses. Victories clear the defense and its
owner. Each report retains the DOS spelling and order. Only the two
prior combat messages remain. The reinforcement notice belongs to the
separate `m2364` path.

### Day 310 and the later clock

The five earlier assault archives remain intact. New day-310 captures
start from their actual day-309 DOS outputs. Go starts from day 309 and
feeds only its own files forward. Both destroyed records remain byte
identical and unlinked. All three surviving planets retain neutral title
and produce again. In `p501` the bank reaches 352,603 and ground reaches
34. In `c501` the capped warehouses drive higher production rates.
The three surviving cases also lose 213 Xannor to mines at sector 2888.

`ReplayActiveLateChain` admits only the exact `s2` and `s501` starts.
Day 309 stays at 00:00:02. Moving day 310 to 00:00:03 changes the observed
TIMER pair from 1.97/2.03 to 2.96/3.02. All 1,000 port timestamps and
the active planet records agree with the early sample divided by 60.
The first family switches on call 41 for `s2` and 39 for `s501`. The
second family stays early for `s2` and switches on call 14 for `s501`.

The later `s2` run has two Wanderer assaults. Later `s501` selects plague
at the Mercenary Base. Five additional draws reduce rates and ground,
warehouse stocks are capped, and DOS reports productivity falling from
415632.6 to 147002.9 before the Xannor report. The stored ground value
is 169370.296875. The newspaper prints 169370. Independent stops check
the state before each planet's first event roll and the five plague draws.
This qualifies one plague event. The civil-war runs below reuse the same
predecessor with a larger ground force.

### Warehouse inputs and coverage

`ReplayActiveChain` also accepts the 27 measured combinations on the
`s501` starting world. Each warehouse can contain the original empty
DOS field, its individual middle value (37, 2,000 or 4,123 in record
order), or 4,500. Other bytes must match the complete six-file anchor.
Only a temporary copy used to authenticate the anchor has the three
fields replaced. The replay reads the actual inputs. Unknown quantities,
changed owner or bank bytes, and the later schedule for variable stocks
are rejected. These are research APIs. Playable save version 35 and
`yt -maint` remain unchanged.

| Evidence | Starting worlds | Maintenance runs | Files |
| --- | ---: | ---: | ---: |
| Complete archives including helper logs | 67 | 135 | 810 |
| Additional stock combinations with DOS output hashes | 24 | 48 | 288 |
| Additional civil-war population with DOS output hashes | 1 | 20 | 120 |
| Additional paired cases using DOS output hashes | 1 | 5 | 30 |
| Total | 93 | 208 | 1248 |

The aftermath archives added 13 days, 78 files, 765 helper comparisons and
26 exhaustion checks. With the civil-war, continuation, paired and follow-up
controls, the suite checks 8,131 helpers. Each distinct clock schedule counts once
per input world. Repeated controls and probes do not increase the total.
The separate 27-case matrix compares all six SHA-256 digests on both
days. The empty, full and all-middle combinations already have complete
archives and are counted only once. The two later-clock runs also reuse
day 309. The starting-world column counts each input once, under complete archives
if any schedule has a full trace. Hash-only cases have no complete helper logs.

## Repeat locally

The compressed [fixture](../../internal/qbmaint/testdata/active_native.json.gz)
contains the complete before and after files, console and clock logs,
and stop outputs encoded in base64. The Go test pins its SHA-256.
Go tests need no emulator. Reacquisition requires the archived originals,
the measured macOS DOSBox Staging 0.83.1 executable and a fresh output path.
The script verifies the host and guest hashes before running.

```sh
go test ./internal/qbmaint -run 'ActiveChain|ActiveIndependentStops'
scratch=$(mktemp -d)
python3 scripts/recover_active_chain.py "$scratch/active.gz"
cmp "$scratch/active.gz" internal/qbmaint/testdata/active_native.json.gz
```

Regenerate the extensions independently. The checkpoint pass compares
its controls with the retained extensions before exporting raw stop logs.
The host runs two clean controls for each scenario and one disposable
process per probe. The Go tests pin the compressed archives and stop log.

```sh
go test ./internal/qbmaint -run 'Active|CombatChain|Lottery|ShipRoute'
scratch=$(mktemp -d)
python3 scripts/recover_active_extensions.py "$scratch/extensions.gz"
python3 scripts/recover_active_extensions.py --estate "$scratch/estate.gz"
python3 scripts/recover_active_extensions.py --teams "$scratch/teams.gz"
python3 scripts/recover_active_extensions.py --checkpoints "$scratch/stops.json"
for name in extensions estate teams
do
  cmp "$scratch/$name.gz" "internal/qbmaint/testdata/active_$name.json.gz"
done
cmp "$scratch/stops.json" internal/qbmaint/testdata/active_checkpoints.json
```


### Repeat the lifecycle controls

The first command runs the portable checks. The optional DOS pass rebuilds
the starting files, runs two ordinary controls per day, compares both with
the retained files and logs, and acquires the two award checkpoint sets.
The longer loop also repeats every ordinal probe on separate copies.

```sh
go test -count=1 ./internal/qbmaint -run TestActiveLifecycle
scratch=$(mktemp -d)
python3 scripts/recover_active_lifecycle.py check "$scratch/stops.json"
cmp "$scratch/stops.json" internal/qbmaint/testdata/lifecycle_checkpoints.json
for case in lottery survive overlap dual revenge pursuit jackpot delete
do
  python3 scripts/recover_active_lifecycle.py "$case" "$scratch/$case.gz"
  cmp "$scratch/$case.gz" "internal/qbmaint/testdata/lifecycle_$case.json.gz"
done
```

### Repeat mixed encounter checks

Use the same measured DOSBox host as above. The short DOS pass reconstructs
each input, compares two normal runs to the retained files and logs and
repeats the first hits and selected later visits. Use fresh paths for the
longer pass that records every helper call.

```sh
go test -count=1 ./internal/qbmaint -run TestActiveMixed
scratch=$(mktemp -d)
python3 scripts/recover_mixed_encounters.py check "$scratch/check.json"
cmp "$scratch/check.json" internal/qbmaint/testdata/mixed_checkpoints.json
for case in fallen second5000 second1 guard1 guard5 guard100 base5 base200 mix5 mix100 desert hold100
do
  python3 scripts/recover_mixed_encounters.py "$case" "$scratch/$case.gz"
  cmp "$scratch/$case.gz" "internal/qbmaint/testdata/lifecycle_$case.json.gz"
done
```

### Repeat human planet and reinforcement checks

The short pass repeats the normal controls and independent probes and checks
that paired planet variants differ only at record 4115 with identical
helper traces. The longer loop reacquires the full individual helper logs.

```sh
go test -count=1 ./internal/qbmaint -run TestActiveLifecycle
scratch=$(mktemp -d)
python3 scripts/recover_active_assault.py check "$scratch/check.json"
cmp "$scratch/check.json" internal/qbmaint/testdata/assault_checkpoints.json
for case in s501 c501 p501 s2 p2 m2364
do
  python3 scripts/recover_active_assault.py "$case" "$scratch/$case.gz"
  cmp "$scratch/$case.gz" "internal/qbmaint/testdata/lifecycle_$case.json.gz"
done
```

### Repeat attack, aftermath and stock checks

The short check reads retained parent outputs for the DOS continuations and
runs two normal controls per case plus independent clock probes. The stock
pass starts from the configured initial files and runs each day twice.
The longer loop records every helper in separate disposable runs.

```sh
go test -count=1 ./internal/qbmaint -run 'TestActive(Lifecycle|LaterClock|StockMatrix|VariableStock)'
scratch=$(mktemp -d)
python3 scripts/recover_active_aftermath.py check "$scratch/check.json"
cmp "$scratch/check.json" internal/qbmaint/testdata/late_checkpoints.json
python3 scripts/recover_active_aftermath.py stocks "$scratch/stocks.json"
cmp "$scratch/stocks.json" internal/qbmaint/testdata/active_stock_matrix.json
for case in raid5 raid351 raid900 raid97337 s2 p2 s501 c501 p501 lates2 lates501 var0 var1
do
  python3 scripts/recover_active_aftermath.py "$case" "$scratch/$case.gz"
  prefix=aftermath
  case "$case" in raid*) prefix=lifecycle ;; esac
  cmp "$scratch/$case.gz" "internal/qbmaint/testdata/${prefix}_$case.json.gz"
done
```

### Civil war and variable clocks

`ReplayCivilMaintenance(before, second, cycles)` accepts the six files after
`lifecycle_s501` day 309 with one deliberate change. Set the Mercenary Base
ground field (record 4150, offset 77) to 5,000,000 or 5,100,000. The two
complete starting fingerprints and the schedule pairs below are checked
before simulation. This is an independent day-310 experiment with an
edited population. It does not demonstrate natural growth to that size.

| Launch second | DOSBox cycles | First port ordinal at each TIMER value, seconds | Active planet TIMER | Helper calls by family |
| ---: | ---: | --- | ---: | ---: |
| 2 | 2,000,000 | 1 at 1.97 | 1.97 | 45 + 14 |
| 3 | 2,000,000 | 1 at 2.96 | 2.96 | 51 + 14 |
| 4 | 2,000,000 | 1 at 3.95 | 3.95 | 42 + 14 |
| 3 | 400,000 | 1 at 2.96 | 2.96 | 43 + 14 |
| 3 | 200,000 | 1 at 2.96, 543 at 3.02 | 3.02 | 44 + 14 |
| 3 | 100,000 | 1 at 2.96, 265 at 3.02, 600 at 3.07, 935 at 3.13 | 3.13 | 44 + 14 |

The first population has complete archives. Checks cover all six files,
353 helper calls with callers, clocks and states, both exhaustion markers
per run, the four planet gates, six damage and expense draws, phase stops
and both award sequences. The second population independently checks 36
file hashes with the same schedules. It has no helper traces. Each clean
control ran twice with the original executables in disposable directories.

At second 3 both gates succeed. DOS reduces production once, caps each
warehouse at ten times its new rate, reduces ground and spends 8,852,845
credits from the post-interest balance. The extra draw changes continuation
relative to plague. At second 4 the larger population retains 2,475,016.25
immediately after damage. Subsequent assaults subtract whole units without
losing the fraction. In the slowest run news starts at 00:00:03 and the
scoreboard timestamp reaches 00:00:04.

The time series are measured inputs. The replay never reads expected output
or traces. Port transitions were calibrated from uninstrumented timestamps
and checked with isolated stops at 0934. At 200,000 cycles the counting
probe advances port 542 to 3.02 seconds while the clean run still stores
2.96/60 there. Both readings are retained. The independent second
population confirms the clean boundary. This does not predict arbitrary
CPU speeds, per-planet transitions, midnight rollover or unseen paths.

Playable maintenance uses the same typed selection and commodity damage
functions. The playable regression injects the three observed Base gate
states into a synthetic planet and exercises daily maintenance, validation
and rerun protection. DOS retains SINGLE fractions and prints expenditure.
The game floors ground, debits an exact fraction of whole credits and
keeps balances private. No DOS clock, files or seed are loaded by the game.

To reproduce with the pinned DOSBox Staging build and original files,
run from the checkout. The destination must be new.

```sh
go test -count=1 ./internal/qbmaint ./internal/game ./internal/overcrowding -run 'Civil|Thresholds|DamageOrder'
scratch=$(mktemp -d)
python3 scripts/recover_active_civil.py "$scratch/civil"
for capture in "$scratch"/civil/*; do
  cmp "$capture" "internal/qbmaint/testdata/$(basename "$capture")" || exit 1
done
```

### Planet scan timing and midnight

`ReplayCivilMaintenance` admits these additional day-310 runs at
00:00:03 on November 6, 2026. The input is the same s501 child with
5,000,000 or 5,100,000 at the Base. Startup reads 2.96 seconds.
The economy clock advances over 1,000 physical port slots followed by
occupied records 4052, 4115, 4150 and 4151. Empty planet slots consume
no update ordinal. A tick during port production now carries forward
without a second entry for the first planet.

| DOSBox cycles | First planet at 3.02 seconds | Helper calls by family | Movement calls at 48cf |
| ---: | ---: | ---: | ---: |
| 370,000 | 4115 | 45 + 14 | 4 |
| 373,000 | 4150 | 45 + 14 | 4 |
| 374,500 and 375,000 | 4151 | 45 + 14 | 4 |
| 380,000 | 4151 | 46 + 14 | 5 |

Each acquisition repeats the unmodified run before probing disposable
copies. The first population checks all six files, startup and phase
states, every helper caller, prior state and timer, and both end probes.
The second population checks all six file hashes. The independently run
374,500 control duplicates the complete 375,000 archive and secondary
hashes. Count that schedule once per population. At 380,000 the first
family advances to 3.07 on call 17 instead of 15 despite identical planet
timestamps. The replay selects measured schedules from inputs alone.
It rejects unlisted rates.

For each rate, `ReplayCivilChain` passes its six generated files unchanged
to November 7 at 00:00:02 and 2,000,000 cycles. DOS controls independently
recreate the predecessor before running that second maintenance. The five
rates yield four distinct inputs per population. The two shared cases
also agree on day 311. Each first-population run saw another Base civil war,
1,199 planetary attack rounds and 583 damage rounds. The first family
advances from 1.97 to 2.03 seconds at different calls even though all
second days use the same launch clock.

| Predecessor cycles | First late call in family 1 | Helper calls by family | Mercenary moves |
| ---: | ---: | ---: | ---: |
| 370,000 / 373,000 / 374,500 / 375,000 | 39 | 44 + 5 | 4 |
| 380,000 | 35 | 46 + 2 | 6 |

Family 2 stays early throughout. The four distinct archives add 195
helper comparisons and eight exhaustion checks. Independent probes check
the event gates, damage draws and round counts. The larger population
checks all six hashes on both days. These results qualify the specified
launch pairs only. They do not supply an arbitrary clock predictor.

Three separate clean controls set the DOS clock to 23:59:59 on November 6.
DOS logs 23:59:58.80 before launch. News prints 23:59:59 on November 6
and all four updated planets retain day 310 in each case.

| Cycles | Scoreboard | Final day marker | DOS end time |
| ---: | --- | ---: | --- |
| 100,000 | 11-06-2026 24:00:00 | 310 | 23:59:59.74 |
| 80,000 | 11-07-2026 00:00:00 | 311 | 00:00:00.27 |
| 50,000 | 11-07-2026 00:00:01 | 311 | 00:00:00.98 |

A printed hour of 24 alone cannot establish date rollover.
`ReplayMidnightMaintenance` accepts the original five-million-ground
input only. Each run uses its own measured news and scoreboard clocks,
production schedule and final marker day. `ActiveDay.Day` remains 310.
The selected rates add 57, 59 and 57 helper calls respectively. The new
probe file supplies test comparisons only. The clean control archives
remain unchanged. Both elapsed production and reporting cross boundaries
that the earlier first-minute recipes could not test.

- The port scan starts at record 3052. At 80,000 cycles the clock also
  advances between the first and second occupied planets. Production
  finishes before midnight in all three cases.
- Rounding the interest-adjusted ground to SINGLE before adding the
  bank bonus fits the observed 5,105,609 pre-war units. Rounding only
  after addition gives 5,105,608 in two runs. This inferred order is
  restricted to the late active controls.
- At 80,000 cycles, slot 64 takes repeated attacks. Family one reads
  raw zero `00 00 48 00` on call 43. At 50,000, both families see this
  residue. The replay keeps those bytes through RANDOMIZE.

The tests check phase states, callers, timers, helper exhaustion and
every output byte. They do not predict the marker on another path
or establish next-day eligibility. Playable
maintenance and persistence remain unchanged.

Reacquire using the pinned DOSBox Staging executable and archived originals.
Use a new directory. Add `--controls-only` to skip the full helper archives.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_active_timing.py "$scratch/timing"
python3 scripts/recover_active_civil_next.py --timing "$scratch/continuation"
python3 scripts/recover_active_midnight.py "$scratch/midnight"
for f in "$scratch"/timing/* "$scratch"/continuation/* "$scratch"/midnight/*; do
  cmp "$f" "internal/qbmaint/testdata/$(basename "$f")" || exit 1
done
go test -count=1 ./internal/qbmaint -run 'ActiveMidnight|ActiveTiming|ActiveCivil'
```

### Production rollover

`ReplayMidnightMaintenance` also covers three slower November 6 runs
on the same five-million Base input. Day 310 is the launch day.
The production clock visits 1,000 non-Earth ports starting at record
3052, then occupied records 4052, 4115, 4150 and 4151.

| Cycles | First zero TIMER | First day 311 | Helper calls | November 7 scoreboard |
| ---: | --- | --- | ---: | --- |
| 14,000 | Port 866 | Port 866 | 45 + 14 | 00:00:08 |
| 14,750 | Port 915 | Port 916 | 44 + 14 | 00:00:08 |
| 16,100 | Planet 4115 | Planet 4115 | 44 + 14 | 00:00:05 |

DOS reads the date before the numeric timer. Port 915 in the second run
therefore retains day 310 with raw minutes `00 00 48 00`. It gets roughly
one day of production while its neighbors get almost two. The last run
keeps all ports and the first occupied planet on day 310. The private
schedule supplies a date per record and preserves the raw timer residue.
Public single-day economy APIs keep their previous restrictions.

The [existing calendar call inventory](clock-matrix-native/FINDINGS.md)
identifies the final calendar call at 5780. A separate first-hit stop at
its return, 5785, gives the same raw day as the clean configuration field
at offset 81 in all six late launches. This verifies the value at the
return site. The replay still requires measured clocks and marker days.
It does not simulate instruction timing or advance a playable save.

Reproduce from the pinned originals in a new directory. The script
rechecks the earlier clean controls and acquires independent helper
traces for the three new runs.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_production_rollover.py "$scratch/scan"
for f in "$scratch"/scan/*; do
  cmp "$f" "internal/qbmaint/testdata/$(basename "$f")" || exit 1
done
go test -count=1 ./internal/qbmaint -run 'ProductionRollover|ActiveMidnight'
```

### Timing prediction

Following the [pinned DOS time setter and reader](clock-neutral-host/src--dos--dos.cpp#L790-L829),
truncate `seconds × 1573040 / 86400` to BIOS ticks. Convert back
to hundredths by truncating `ticks × 65536 × 100 / 1193182`. Startup
negates the resulting SINGLE. The same conversion on the next tick
replaces the earlier table of first and second TIMER readings.
The constants model the observed quantization. These samples do not
uniquely determine the emulator frequency.

For the original November 6 five-million Base at 2,000,000 cycles,
`PredictStartupTimer` matched the raw startup operand at site 0085 for
every nonzero whole second of the first minute. For each launch the same
first tick divided by 60 matched the digest of the 1,000 port and four
occupied planet timestamps in order. This checks 59,236 stored clocks.
A startup match alone gives no prediction for later routing. Second zero,
later minutes and different clock sources are outside this API.

`PredictCivilMaintenance` makes a separate full-day estimate for the
two admitted civil populations at 00:00:03. It uses a constant schedule
strictly between matching measured endpoints. No target clocks or output
files enter the predictor. The endpoints come from the scan controls
plus two new controls at 370,200 and 379,800 cycles. Each additional
endpoint repeated the original archive and secondary file hashes.

| Endpoint rates, excluded | Held-out rates | Full helper comparison |
| --- | --- | --- |
| 370,000–370,200 | 370,100 | 370,100 |
| 374,500–375,000 | 374,625, 374,750, 374,875 | 374,750 |
| 379,800–380,000 | 379,900 | 379,900 |

All 60 held-out file hashes agree. For the first population at each
midpoint, the complete DOS observation including helper probes matched
the original archive. Store its digest to reuse that archive. Unsampled
interior rates could still diverge. Rates between different schedules
have no estimate. These comparisons repeat known schedules and do not
expand the exact replay count or qualify playable integration.

Reproduce both experiments in a new directory with the pinned DOSBox
build. `--rates-only` skips the first-minute sweep.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_active_prediction.py "$scratch/prediction"
for f in "$scratch"/prediction/*; do
  cmp "$f" "internal/qbmaint/testdata/$(basename "$f")" || exit 1
done
go test -count=1 ./internal/qbmaint -run Predict
```

### Daytime and scan estimates

For the same 2,000,000-cycle control, `PredictLaunchClock` accepts
whole seconds 1–86,399 since midnight. It assumes the first tick lasts
through production. Thirty additional DOS launches from 00:01:00 through
23:59:59 agree at 0085 and across 30,120 stored timestamps. The combined
89 samples cover 89,356 timestamps. Other seconds remain predictions.
DOS treats setting time to zero specially, so zero stays excluded.

For slower 23:59:59 launches, `EstimatePortTransitions` estimates the
first port at each new timer tick. Use only the November 6 five-million
Base with 10,000–15,000 cycles. At the endpoints the first transitions
occur at ports 13 and 26, and tick 19 at 615 and 930. Interpolate the
first position linearly. Scale subsequent spacing by the mean of
602/(18 × 10000) and 904/(18 × 15000), rounded to 0.003346 ports per
cycle. Round each position once to the nearest port. The timer wraps
at tick 19 with raw minute bytes `00 00 48 00`.

| Held-out cycles | Predicted midnight port | DOS | Largest absolute error across matched ticks |
| --- | --- | --- | --- |
| 10,500 | 647 | 647 | 3 |
| 11,500 | 710 | 708 | 3 |
| 12,500 | 772 | 772 | 2 |
| 13,500 | 835 | 837 | 4 |
| 14,250 | 882 | 883 | 2 |
| 14,900 | 923 | 924 | 2 |

All 141 observed transitions had the expected timer bytes in order.
Mean absolute position error was 124/141 (0.88 ports). The model also
predicted one extra transition at port 998 at 10,500 cycles. These
errors preclude using estimates for exact replay. Calendar reads can
straddle ticks independently. Neither estimator supplies report clocks
or RNG schedules.

The scan fixture retains each clean port block digest and the one-based
start of every distinct run of raw DATE and TIMER/60 pairs. The daytime
fixture retains startup probes and timestamp digests. Repeat both with
the pinned host and a fresh output directory.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_scan_prediction.py "$scratch/estimates"
for f in "$scratch"/estimates/*; do
  cmp "$f" "internal/qbmaint/testdata/$(basename "$f")" || exit 1
done
go test -count=1 ./internal/qbmaint -run Predict
```

### Per-port cost estimates

`EstimatePortClocks(cycles)` estimates the separate date change and
timer transitions for the same day-310 Base, 23:59:59 launch and
10,000–15,000 cycle range. Use the returned one-based `FirstNextDay`
for the first November 7 date read. `Timers` begins at port 1 and
includes the first port of each subsequent TIMER/60 value. The previous
`EstimatePortTransitions` remains available as a baseline.

**Measured structure.** The three retained [rollover observations](clock-matrix-controls/rollover)
come from a different starting world on November 2. For each of the
1,000 pairs of DOS functions 2A and 2C, compute the entry position as
`pic × 10000 − cycle_left − cycles`. All three traces give a median
DATE-to-TIMER interval of 3,361 cycles. TIMER-to-TIMER advances into
ports 235, 470, 704 and 938 take 49,587, 49,745, 49,257 and 49,354 cycles
respectively. These are the only advances over 25,000. The traces
establish the positions of the long steps in that control. Their cause
and exact costs on the November 6 world remain open.

**Calibration.** Use the eight scans in `prediction_scan.json` and the
14,000 and 14,750 scans in `rollover.json.gz`. Do not count a date-only
change as a timer transition. Assume an extra 34,550 cycles at each long
step and a 3,360-cycle date lead. Fit the timer tick to the midpoint
between adjacent reads by least squares. The fitted first read costs
256,686 plus 10.912 times the cycle setting. Each advance costs 16,272,
less 32 after 512 advances and less 190 after timer wrap. Compare these
positions to multiples of `54.9254 × cycles − 1100`. The slope changes,
tick adjustment and startup offset are empirical. They do not describe
universal instruction counts. The model uses its own predicted wrap.

**Independent checks.** Freeze all predicted timer positions and first
next-day ports before collecting clean controls. The twelve rates include
seven selected to exercise predicted splits, so the split frequency is
not representative. Each fixture entry stores the port block hash and
raw date and timer runs from two agreeing, unmodified DOS invocations.
The Go test checks the frozen predictions, compares the two estimators
on the same controls and rejects each rate through exact midnight replay.

Both estimators produced all 294 transitions without extra ticks. The
cost model reduced total absolute position error from 243 to 103 ports
(0.83 to 0.35 per transition), with a worst miss of two. It placed the
midnight timer exactly six times and the date exactly four times.
It detected two of four splits and predicted five that did not happen.
A detected split can still be displaced by a port.

| Cycles | Estimated timer / date | DOS timer / date |
| --- | --- | --- |
| 10,100 | 621 / 622 | 622 / 622 |
| 10,250 | 631 / 631 | 631 / 632 |
| 10,950 | 675 / 676 | 674 / 675 |
| 11,000 | 679 / 679 | 678 / 678 |
| 11,925 | 735 / 736 | 735 / 735 |
| 12,000 | 740 / 740 | 740 / 740 |
| 12,775 | 789 / 790 | 790 / 790 |
| 13,000 | 804 / 804 | 804 / 805 |
| 13,625 | 843 / 844 | 842 / 842 |
| 13,750 | 851 / 852 | 850 / 851 |
| 14,475 | 897 / 898 | 897 / 897 |
| 14,800 | 918 / 918 | 918 / 918 |

These twelve scans observed stored output only. No model
output qualifies additional exact replay rates or playable maintenance.

To check the calibration without an emulator, omit the output argument.
With the pinned host, pass a new file to repeat the held-out observations.

```sh
python3 scripts/recover_port_costs.py
scratch=$(mktemp -d)
python3 scripts/recover_port_costs.py "$scratch/scan.json"
cmp "$scratch/scan.json" internal/qbmaint/testdata/prediction_cost.json
go test -count=1 ./internal/qbmaint -run PredictPortCost
```

### November cycle reconstruction

`ReconstructNovemberScan` takes the fixed cycle setting and 2,004 measured
positions for the five-million Mercenary Base on November 6 at 23:59:59.
The first four calls are TIMER, DATE, TIMER, DATE. Then each port reads
DATE followed by TIMER. Positions count emulated budget units from PIC
origin. Setting the DOS wall clock leaves a fractional tick in progress.
Starting a fresh tick at TIME would lose that phase.

| Cycles | Mount path bytes | Startup TIMER position | First port TIMER position | Midnight TIMER / DATE port |
| --- | --- | --- | --- | --- |
| 10,000 | 60 | 153100 | 363275 | 615 / 615 |
| 10,250 | 60 | 155674 | 364843 | 631 / 632 |
| 13,750 | 60 | 191109 | 402570 | 850 / 851 |
| 14,000 | 60 | 193609 | 405542 | 866 / 866 |
| 14,750 | 60 | 201183 | 413880 | 915 / 916 |
| 15,000 | 60 | 203683 | 417821 | 930 / 930 |
| 14,750 | 36 | 186433 | 399130 | 916 / 917 |

With 14,750 cycles, shortening the ASCII mount path from 60 bytes to
36 shifted both positions by exactly one millisecond of budget. This
changed production in YTDATA.DAT. The previously qualified midnight
schedule assumes the original launch layout. A matching rate and wall
clock alone cannot identify the schedule.

Each retained row contains the DOS function, PIC tick, CPU_Cycles,
CPU_CycleLeft, CPU_CycleMax and BIOS tick at entry. Compute the position
as `(PIC_Ticks + 1) × rate − CPU_Cycles − CPU_CycleLeft`. The extra
millisecond includes the current budget. Convert to elapsed ticks with
`floor(position × 1193182 / (65536 × 1000 × rate))`. Add the launch
tick 1,573,021 and wrap at 1,573,040. The captured BIOS values check
this computation independently. The Go calculation consumes neither
those values nor the saved timestamps.

All seven runs show long TIMER advances into ports 235, 470, 704 and
938 (50,571–51,071 units). Median DATE-to-TIMER costs span 3,354–3,358,
with individual gaps as large as 37,969. A fixed lead misses that spread.
The tests check 14,028 BIOS reads, 7,000 stored date/timer pairs and
seven complete port block hashes after applying the existing nine-credit
tax on port 2. They also reuse the two relevant 0085 startup operands and
six-file archives. The new observations measure the scan only. Predicting
the launch phase and variable costs for unseen layouts without traces
remains open. Exact replay admission and playable saves are unchanged.

#### Observer and reproduction

The original two Frida timeouts occurred before readiness. Their specific
cause remains unknown. A later retry reached script loading and exposed
a separate incompatibility. The historical observer checks DOSBox 0.83.0,
while this host runs 0.83.1. The new observer checks the installed arm64
UUID and handler signature. The controller now records failure phase
and handles an early script rejection during load so owned-process
cleanup still runs. Historical sources and observations stay frozen.

The pinned executable hash is in `recover_active_chain.py`. On this build
Frida observes DOS_21Handler entry at module offset db690. LLDB uses the
four clock branches of that handler, resolved from the jump table at
3e8ab8. Both read the BIOS tick at guest 046c. The acquisition compares
the first four application clocks and all port events exactly, excluding
shell clock setup and later maintenance calls. It requires all six files
and four logs to agree across two clean executions and both observers.
Only the paired rows, six file hashes, port hash and compact raw clock
runs are retained.

Run the portable tests with Go and Node. For acquisition on the original
macOS host, set FRIDA_MODULE to the installed Frida 17.23.2
`build/src/frida.js` and use the installed LLDB. Each run gets a fresh
drive under /private/tmp.

```sh
go test -count=1 ./internal/qbmaint -run NovemberScan
python3 scripts/test_capture_maintenance_clock_deadline.py
scratch=$(mktemp -d)
python3 scripts/recover_november_costs.py "$scratch/nov.gz" --frida-module "$FRIDA_MODULE"
gzip -dc "$scratch/nov.gz" > "$scratch/observed.json"
gzip -dc internal/qbmaint/testdata/november_cycles.json.gz | cmp - "$scratch/observed.json"
```

### Loader alignment and string allocation

This November 6 study reuses the five-million Base, the 23:59:59
launch, and the pinned arm64 DOSBox Staging 0.83.1 command sequence
above. It varies the length of the ASCII directory in the quoted mount
command. Length excludes the quotes. The command runs before TIME.

#### First application TIMER

At 14,750 cycles/ms, the position at DOS call 6 (zero-based) rises by
92 cycles per added path byte. Another roughly 92 accrue by call 8.
From a 36-byte baseline, estimate the first large loader read as
`116552 + 184 × (bytes − 36)`. This slightly approximates the position
within a millisecond. Its placement relative to the boundary is decisive.

| Mount bytes | First read | Second read | Seek | First application TIMER |
| --- | ---: | ---: | ---: | ---: |
| 36 | 116552 | 118031 | 132773 | 186433 |
| 43 | 117840 | 118031 | 132773 | 186433 |
| 44 | 118024 | 132781 | 147523 | 201183 |
| 60 | 120966 | 132781 | 147523 | 201183 |

Calls 23 and 24 are DOS reads requesting 65,024 and 6,224 bytes.
The second starts 31 cycles after the next whole millisecond. The seek
at call 25 starts 23 cycles into the following millisecond. From there
to application TIMER (call 122) costs 53,660 cycles at this rate.
`EstimateNovemberStartup` uses that alignment without a trace. All 25
lengths from 36 to 60 agree. The transition between 43 and 44 was
predicted before measuring either length. The shorter group matches
the archived 36-byte run and the longer group matches the 60-byte run,
including the full six-file output and every clock position through port
1,000. This is specific to the tested command sequence and host.

Across all six sampled rates the loader alignment holds, but the cost
after the seek varies from 53,077 to 53,660 cycles. The estimator only
targets 14,750. The measured clock reconstruction still requires positions.

#### Why four steps are long

The pinned BRUN30.EXE allocator reads its string cursor at DS:0eca.
The fast path at image offset 9ede tests the low bit of the block tag.
The scan at 9f39 joins adjacent free blocks. An odd tag gives the
extent minus one. An even tag points at a descriptor with a string
length. Its block spans the length plus the two-byte header, rounded
up to even. The back edge at 9f55 runs eight guest instructions per
additional free block from 9f47. These are load-image offsets with the
512-byte MZ header excluded.

The first two DATE calls and intervening heap headers show the
allocation pattern. Starting at 9780, three pairs of 4 and 6 bytes
precede TIMER. Twelve 6-byte allocations precede the write seek.
The next DATE buffer takes 12 bytes. This normally advances 114 bytes.
At the end of a usable span the allocator skips live strings, wrapping
from fc56 to 9360. Reusing the final span at 976e entails joining
thousands of old temporary blocks. The bounded Go model tracks cursor
positions and splits in this span. It does not model arbitrary BASIC heaps.

| Incoming TIMER interval | DOS calls surrounding the long walk | Adjacent free blocks | Loop instructions |
| --- | --- | ---: | ---: |
| 235 | DATE to TIMER at 235 | 4,306 | 34,440 |
| 470 | TIMER to write seek at 469 | 4,306 | 34,440 |
| 704 | TIMER to write seek at 703 | 4,306 | 34,440 |
| 938 | TIMER to write seek at 937 | 4,305 | 34,432 |

In all ten full scans, the model matches each DATE, TIMER and seek
cursor. Each predicted long interval contains the fragmented run
beforehand and a single remaining free block afterward. No other
inter-call interval during the scan exceeds 25,000 cycles. The instruction
count is inferred from the allocator loop and observed headers. It excludes
ordinary processing, branching into the allocator and interrupt overhead.
`EstimatePortClocks` derives the positions from this model and keeps the
existing 34,550-cycle fitted penalty. The prior held-out errors still apply.

#### Evidence and reproduction

Each case pairs an unmodified DOS run with a Frida observation.
The collector checks all six output files, four logs and the prior
2,004 application clock positions against their controls. The archive
retains the full call sequence through port 1,000 for ten runs and
the first 123 calls for the other twenty. Matching block header lists
are stored once. Calls contain DOS function, PIC, remaining cycles,
cycle left and rate, followed where relevant by read length or cursor
and heap end. Only block headers and descriptor sizes are collected.

Run the Go tests anywhere. To reacquire on the original host use the
same installed Frida module as above and new output paths.

```sh
go test -count=1 ./internal/qbmaint -run 'NovemberLaunchIO|PredictPortCost'
scratch=$(mktemp -d)
python3 scripts/recover_launch_io.py "$scratch/full" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_launch_sweep.py "$scratch/sweep" --frida-module "$FRIDA_MODULE"
python3 scripts/pack_launch_io.py "$scratch/full" "$scratch/sweep" "$scratch/io.gz"
gzip -dc "$scratch/io.gz" > "$scratch/io.json"
gzip -dc internal/qbmaint/testdata/launch_io.json.gz | cmp - "$scratch/io.json"
```

### Ordinary port costs and startup across rates

This experiment holds the November 6 Base world, 23:59:59 command,
60-byte ASCII mount and DOSBox build fixed. It varies the cycle rate.
`EstimateNovemberBase(rate, ports)` takes only that 137,000-byte input
block and 10,000–15,000 cycles/ms. It checks the block digest and returns
estimated **positions** for the first application TIMER and 1,000 pairs of
DATE and TIMER calls. It does not select a playable profile or accept saves.

#### Calibration

The grid uses 21 rates at intervals of 250. Six come from the loader
study and 15 from new paired DOS executions. Each grid entry stores
three separate quantities measured in budget cycles.

* Position of the first large read (call 23).
* Cost from the loader seek (25) to the first application TIMER (122).
* Cost from there to the first port DATE (884).

Interpolate each quantity separately between neighboring rates. Apply
the loader boundary **after** interpolating the first read, preserving
the two slice advances and 23-cycle seek offset. At 11,000 the first
read is at 99,068, just past nine slices. At 11,250 it is at 99,292,
still in slice eight counting from zero. A straight line between the
two startup positions would spread that step over the whole interval.
The separate 14,750 mount-length experiment still applies only at that rate.

Each ordinary record has six calls. DATE to TIMER costs approximately
`3349 + round(99000/rate)`. TIMER to the write seek uses a least-squares
fit after removing the long allocator penalty. The rounded model adds
71 cycles if the second stock exceeds the first and 62 if the third
exceeds both. The additional second-place candidate (second stock
largest) has a fitted coefficient below one cycle and is omitted.
Other terms cover the first port, a change after 512 records, cycle rate,
the zero TIMER tick (19 ticks from launch) and later ticks. These
are correlations on one fixed layout. They do not establish costs
for modified stocks or isolate interrupt service time.

The write and read transfers shorten near a slice boundary. From the
write seek, advance 17 to the write and then the smaller of 2,443 or
the remaining slice plus 1,894 to the read seek. Advance 163 to the
read, then the smaller of 667 or the remaining slice plus 106 to the
next DATE. These values approximate the observed plateaus and clipped
tails. The heap model still charges 34,550 at each long walk. No
per-port schedule is supplied to the predictor.

#### Independent checks

The prediction digest was frozen before collecting the 20 midpoint
rates (10,125 through 14,875 in steps of 250). All twenty first reads
fell in slice eight. A subsequent six-run stress set tests both sides
of the jump near 11,000. No fit uses either set.

| Held-out set | Exact loader seek | Exact startup | Worst startup error | Wrong TIMER ticks (previous) | Wrong dates (previous) |
| --- | ---: | ---: | ---: | ---: | ---: |
| 20 midpoints | 20 | 12 | 72 cycles | 71 (160) | 4 (10) |
| 6 near the jump | 5 | 5 | 11,010 cycles | 49 (79) | 2 (4) |

Counts compare 1,000 ports per run against DOS. The previous estimator
is `EstimatePortClocks`. At 11,010 cycles/ms DOS reaches the first read
at 99,158, above the 99,090 boundary. Interpolation gives 99,077, so
the predicted startup is a full millisecond early. At 11,025 the read
is back below the boundary. The model cannot resolve every such jump.

For the midpoint runs, supplying the observed start of each stage
separately isolates local errors. Over 19,980 intervals, the mean absolute
TIMER-to-seek error falls from 102.27 to 56.77 cycles and seek-to-next-DATE
from 32.08 to 5.17 against fixed training medians of 9,646 and 3,288
cycles respectively. DATE-to-TIMER averages 4.53 cycles of absolute
error over 20,000 calls. The end-to-end predictions above never reset
to measured positions.

Separately, using measured positions, Go reproduces all 47,000 timestamp
pairs and 47 complete post-tax port block hashes. This checks the port
phase. It does not qualify a six-file predictive replay. The following study revisits
the local startup miss and tests changed cargo layouts.

#### Reproduction

The collector runs a clean and an observed DOS invocation for each
new rate. It requires identical six-file outputs and four logs within
each pair. Packing checks every DOS function against the prior 6,880-call
sequence before retaining absolute positions, file hashes and port scan
summaries. The last port ends at TIMER. Full measured I/O intervals
therefore cover 999 records per run. Use new paths on the pinned
arm64 host for acquisition. The fit and Go tests use retained data.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_ordinary_costs.py "$scratch/train" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_ordinary_costs.py "$scratch/check" --validation --frida-module "$FRIDA_MODULE"
python3 scripts/recover_ordinary_costs.py "$scratch/edge" --edge --frida-module "$FRIDA_MODULE"
python3 scripts/pack_ordinary_costs.py "$scratch/train" "$scratch/check" "$scratch/edge" "$scratch/costs.gz"
gzip -dc "$scratch/costs.gz" > "$scratch/costs.json"
gzip -dc internal/qbmaint/testdata/ordinary_costs.json.gz | cmp - "$scratch/costs.json"
python3 scripts/fit_ordinary_costs.py
go test -count=1 ./internal/qbmaint -run NovemberOrdinary
```

### Loader edge, timer interrupts and changed stocks

The earlier interpolation missed 11,010 cycles/ms because the small
loader read just before the two large reads can consume the rest of
a DOSBox slice. This is visible before any timer interrupt in the scan.
Keep the original grid and its measured errors as a regression baseline.
The refined `EstimateNovemberBase` changes the launch calculation only
from 10,990 to 11,025 inclusive on the same 60-byte mount.

#### Local startup rule

Let `n` be cycles/ms and `p[j]` the absolute budget position of DOS call
`j` counting from zero. Call 18 is a read. The cost to seek 19 is
114 cycles when enough budget remains. Otherwise the seek starts eight
cycles into the next slice. Calls 19 through 23 add another 60 cycles.
The local relation is `p[23] = min(p[18]+114, 9*n+8)+60`. The table gives
positions relative to the ninth boundary, then the absolute first
application TIMER.

| n | Read 18 | Seek 19 | Large read 23 | TIMER 122 |
| ---: | ---: | ---: | ---: | ---: |
| 11,010 | −103 | +8 | +68 | 174,355 |
| 11,012 | −105 | +8 | +68 | 174,377 |
| 11,013 | −146 | −32 | +28 | 174,388 |
| 11,014 | −183 | −69 | −9 | 163,385 |

For choosing the slice, the local model uses the observed call 18
offset from `8*n`. The 10,907 plateau suffices while the small read
clips. The offset steps down to 10,867 and then 10,831. Later offsets
are at most 10,831 in this window. The large reads place seek 25
at `(floor(p[23]/n)+2)*n+23`. The observed tail to TIMER costs 53,222.
These are local observations. The rule does not explain every earlier
shell instruction or predict the exact call 18 position across hosts.

The first application TIMER matches at every integer rate from 10,990
to 11,025. The local fit uses 16 new boundary controls and six existing
launches, with a second 11,010 run to check the observer. Fourteen
additional rates inside the clipped region check the rule independently.
Both sides of the jump are calibrated. The 11,006 observer process failed
once during parallel collection. A fresh isolated pair succeeded. No data
from the failed attempt are used.

#### IRQ0 accounting

The observer uses the same pinned executable and DOS handler as the
loader study. At arm64 image offsets 0xc6a90 and 0xc7838 it records
entry to CPU_Interrupt and CPU_IRET. The marker stream keeps the
next DOS call index, event and absolute budget position. Event 264
is vector 8, 284 is the nested vector 1Ch, and −1 marks each return.
The observer leaves guest code and data unchanged.

`IsolateNovemberIRQs` pairs the outer events. Its service interval
includes the nested interrupt once and ends at entry to the outer
IRET. It excludes work after that point. Delay is the gap from the
nominal PIT edge rounded down to the observed interrupt entry. It can
include ordinary guest work. Only service is subtracted from the
containing DOS interval. The fitted scan already includes interrupt
time on average, so adding a second fixed charge would count it twice.

Across the 39 new traces all 1,041 interrupts occurred during the port
scan. The first therefore cannot cause the startup jump. Service cost
totaled 24,003 cycles. Durations of 21 through 26 cycles occurred 4,
89, 857, 31, 54 and 6 times respectively. The longest entry delay
was 547 cycles. These are DOSBox budget measurements and do not
measure host CPU time or explain all sources of scheduling delay.

#### Full-stock permutations

At 10,000, 11,010 and 14,750 cycles/ms, rotate cargo columns to
2/3/1 or reverse them to 3/2/1 in all 1,000 ports. Move the four-byte
stocks, rates and signed coefficients together and remap the port class.
The independent Go construction must reproduce the input digest.
The estimator admits only these two additional block hashes. No changes
to modern saves, playable maintenance or exact replay admission follow.

With measured clocks, Go reproduced all 39 post-tax port blocks and
39,000 stored timestamp pairs. With predicted clocks, the six changed
layouts missed 27 TIMER ticks and two dates across 6,000 records.
For the 5,994 complete TIMER-to-write-seek intervals, subtract observed
IRQ service and the previous long-walk penalty. Holding the measured
tick fixed, mean absolute cost error was 57.70 cycles using the changed
stocks versus 86.32 cycles using the original stocks. The fit was not
retrained on these permutations. The following study extends this to four partial inventories.

#### Verification

Each new control pairs a clean run with the interrupt observer. The
collector compares six files and four logs, and packing matches all
6,880 DOS functions against the earlier launch trace. Go checks the
overlapping original layouts against the stored positions and file hashes.
The archive retains positions, nested markers, input and output hashes
and port summaries. Run the acquisition on the pinned host with fresh
output directories. The Go tests need only the retained evidence.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_port_irq.py "$scratch/native" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_irq.py "$scratch/infill" --infill --frida-module "$FRIDA_MODULE"
python3 scripts/pack_port_irq.py "$scratch/native" "$scratch/infill" "$scratch/irq.gz"
gzip -dc "$scratch/irq.gz" > "$scratch/irq.json"
gzip -dc internal/qbmaint/testdata/port_irq.json.gz | cmp - "$scratch/irq.json"
go test -count=1 ./internal/qbmaint -run 'November|PredictPortCost'
```

### Partial port inventory and scan drift

`ReplayNovemberPartialPorts` accepts a complete retained YTDATA input,
the DOSBox rate and 2,004 caller-authenticated clock positions for that
run. It reconstructs the post-tax 137,000-byte port block. All other
maintenance phases, the playable path and saves are unchanged.

#### Stock-only changes

Start from the November 6 five-million Base. For the 1,000 non-Earth
ports change only the three MBF SINGLE stocks at offsets 49, 53 and 57.
Keep rates, class, coefficients and prior timestamps as found. The
four profiles are keyed by input digest.

| Layout | Starting inventory per commodity |
| --- | --- |
| empty | Zero |
| half | Half of the stored full amount |
| eight | Eight times the corresponding daily rate |
| mixed | Cycle empty, half, eight and original using (zero-based port + commodity) modulo four |

Reuse the evolved-port writer. Multiply the daily rate by elapsed days
in SINGLE, add the result to stock in the wider accumulator and raise
the rate only if the sum exceeds ten times the old rate. Recompute the
class and coefficient signs from the new stocks. Deduct the existing
nine-credit hiring tax at port two. Only the digest-checked research
entry accepts these partial layouts.

With measured positions, Go reproduced every post-tax block across
20 partial and eight additional full-stock scans. The empty, half and
eight-day runs kept all production rates and classes. Each mixed run
raised 750 commodity rates and changed 392 port classes, except at
11,010 cycles/ms where 393 changed. These are the tested five rates
on the fixed November launch.

#### Predicting scan positions

`EstimateNovemberInventory` takes the 60-byte launch's rate and one of
seven known input port blocks. The original three full-stock profiles
remain available separately through `EstimateNovemberBase`. The new
fit uses the earlier nine full-layout scans and twelve partial scans
at 10,000, 11,010 and 14,750 cycles/ms. Each supplies 999 complete
TIMER-to-write-seek intervals. Remove the allocator penalty before
fitting. The observations include ordinary interrupt costs.

The fit uses a two-day approximation to anticipate comparison branches.
An empty slot saves about 76 cycles. A full slot adds about 306 cycles
when production raises its rate. The eight-day group has a small
three-cycle term. These are empirical costs. Exact replay still uses
the measured elapsed time and the strict promotion rule.

A small cost error can move a transfer across a millisecond boundary.
The following transfers may then start repeatedly at the same phase.
At 14,750 cycles/ms the empty scan ended before midnight, while the
other three crossed it. The estimator averages 16 simulated scans
with eight pairs of opposite cost adjustments. The local deterministic
sequence uses a spread of 85 cycles on partial stocks and 125 on full
stocks, approximating the observed residual standard deviations of
roughly 50 and 72 cycles with uniform samples. It never advances game
RNG state. For full stocks, average these positions with the original
estimate. Rounding to BIOS ticks happens after averaging.

The earlier 20 full-stock midpoints informed the choice to combine
models. On those 20,000 records the combined fit reduced TIMER errors
from 71 to 67 and date errors from four to three. The new controls
below were collected after freezing each set of predictions. Each
row covers 8,000 records. Drift is mean absolute error in the
predicted position of the TIMER call, in DOSBox budget cycles.

| Independent scans | Model | Drift | Wrong TIMER ticks | Wrong dates |
| --- | --- | ---: | ---: | ---: |
| Four partial layouts at 12,125 and 14,125 | Single path with inventory costs | 1,387 | 13 | 2 |
| Same | Averaged paths | 1,676 | 18 | 0 |
| Original full layout at 10,225 through 14,600 in steps of 625 | Previous estimator | 3,768 | 35 | 2 |
| Same | Combined estimate | 3,064 | 28 | 2 |

The partial comparison isolates averaging by using the same cost fit
with zero spread. The single path crossed midnight too early at half-full
port 926 (14,125 cycles/ms) and mixed port 783 (12,125 cycles/ms).
Their DOS DATE calls preceded midnight by 3,309 and 2,142 cycles.
Averaging corrected both dates but increased mean drift and TIMER
errors. An estimate cannot qualify an exact replay. Arbitrary stock
levels, new launch configurations and
the remaining drift around midnight still require independent controls.

#### Evidence and reproduction

The collector requires matching six-file outputs and four logs between
each clean and observed DOS pair. Tests reconstruct stock edits in Go,
check input digests, IRQ markers and post-tax hashes, and reject changed
inputs or malformed clocks. The acquisition also leaves raw post-tax
blocks in scratch for comparison. The archive stores their hashes.
Run the first commands on the pinned host with the same observer as above.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_partial_ports.py "$scratch/train" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_partial_ports.py "$scratch/check" --check --frida-module "$FRIDA_MODULE"
python3 scripts/recover_partial_ports.py "$scratch/full" --full --frida-module "$FRIDA_MODULE"
python3 scripts/recover_partial_ports.py "$scratch/ports.gz" --pack "$scratch/train" "$scratch/check" "$scratch/full"
gzip -dc "$scratch/ports.gz" > "$scratch/ports.json"
gzip -dc internal/qbmaint/testdata/partial_ports.json.gz | cmp - "$scratch/ports.json"
python3 scripts/fit_partial_ports.py
go test -count=1 ./internal/qbmaint -run 'Partial|FullDrift|November'
```

### Promotion edges and repeated transfer clipping

The November 6 launch and five-million Base are unchanged. Nine clean DOS
runs with paired IRQ observations vary only the 3,000 inventory SINGLEs.
For each commodity take ten times its rate minus the SINGLE production
product at the opening minute (raw `5c ff 33 8b`, reused from the earlier
grid). Round that stock to SINGLE and also try its immediate predecessor
and successor. These are neighbors of the **opening** threshold. Rounding
can move the center off equality and later TIMER calls change production.

At port 2, commodity 3, the wider sum minus ten times the rate is exactly
−1/32, zero and +1/32. At all three speeds DOS retains 40891.06640625
for the first two and stores 40891.0703125 for the third. Go already
uses strict greater-than on the wide sum. The counts below are Go branch
counts, including promotions that round back to the original rate.
DOS verifies the complete stored post-tax block, not internal branches.

| Cycles/ms | Lower | Nearest | Higher |
|---:|---:|---:|---:|
| 10000 | 2910 | 2978 | 3000 |
| 11010 | 2889 | 2975 | 2997 |
| 14750 | 2833 | 2956 | 3000 |

Five further paired empty scans cover 14600 through 15000 in steps of 100.
`ReplayNovemberPartialPorts` reproduces all 14 blocks (137,000 bytes each)
from the authenticated before image and 2,004 measured clock positions.
The estimator still rejects the three new layouts.

#### Handler debit and remaining budget

Three additional clean/observed pairs sample entry and return of
`DOS_21Handler` on the pinned arm64 host. They reproduce all 6,880 entry
positions and six output hashes per run against the IRQ controls, reusing
the earlier 14750 empty run. Each observer must also match its clean
partner's files and logs. Between the first and last port TIMER, each
of 999 writes and 999 reads returns 137 bytes. The handler subtracts
four cycles per byte from CPU_Cycles (image offset 0xdb690 plus 5932
or 6116 decimal). The measured read debit also includes the smaller
of 14 and entry CPU_Cycles. CPU_IODelayRemoved increases by that same
total debit. PIC and CPU_CycleLeft remain unchanged through the call.

`MeasureNovemberClipping` counts a transfer when its debit exceeds entry
CPU_Cycles plus CPU_CycleLeft. The handler can leave a negative CPU_Cycles
even when the combined budget covers the call. Counts and longest runs
are per direction across successive ports.

| Cycles/ms | Writes | Longest | Reads | Longest |
|---:|---:|---:|---:|---:|
| 14600 | 67 | 5 | 71 | 7 |
| 14750 | 210 | 206 | 675 | 214 |
| 14900 | 6 | 2 | 845 | 225 |

The debit is measured even when it exceeds the budget. It cannot simply
replace the elapsed interval between DOS calls. The following section checks how the host resumes the guest.
Predicting the counter split and interrupt timing remains open.
The existing timing fits and their held-out errors stand. No arbitrary
stock admission, six-file Go replay or playable save change follows.

On the pinned host with the earlier Frida module, use fresh output paths.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_port_threshold.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_threshold.py "$scratch/threshold.gz" --pack "$scratch/raw"
python3 scripts/recover_port_transfer.py "$scratch/transfer.gz" --frida-module "$FRIDA_MODULE"
for name in threshold transfer; do
  gzip -dc "$scratch/$name.gz" > "$scratch/$name.json"
  gzip -dc "internal/qbmaint/testdata/$name.json.gz" | cmp - "$scratch/$name.json"
done
go test -count=1 ./internal/qbmaint -run 'NovemberThreshold|NovemberClipping'
```

### Port transfer resumption

The November 6 observer now follows each of 999 writes and 999 reads
between the first and last port TIMER through the first successful
`PIC_RunQueue`. Each row extends the existing ten handler fields with
queue entry (PIC millisecond, CPU_Cycles, CPU_CycleLeft), return flag
and exit triple. A tick is recorded as entry and exit triples between
the final unsuccessful poll and the successful poll. The observation
ends at dispatch, before the next guest instruction.

On the pinned arm64 DOSBox Staging build, the read surcharge previously
measured as at most 14 cycles depends on speed. At 11750 the fixed cap
failed. A tentative divisor of 1000 then failed on 973 of 999 reads at
10000. The host's `IO_ReadB` (image offset 0x26c728, +312 through +384)
shifts the positive cycle rate right by ten, taking the smaller of that
and CPU_Cycles. The observed 137-byte handler debit is therefore 548 for
writes and 548 plus `min(CPU_Cycles, rate / 1024)` for reads with integer
division. Independent controls at 12999 and 13000 both cap at 12.
At the same 54-byte mount length and quarter stock, 13311 caps at 12
and 13312 at 13.

`NovemberResume` takes the rate, PIC millisecond, both measured entry
counters and transfer direction. It predicts the dispatch millisecond
and total remaining budget without using handler results or subsequent
calls. The host paths are `PIC_RunQueue` at 0x26b4e0 and `TIMER_AddTick`
at 0x26b6bc.

* A positive balance after subtracting the debit from both counters'
  sum resumes in the same millisecond with that balance.
* Otherwise the queue puts the signed balance in CPU_CycleLeft, clears
  CPU_Cycles and returns false. Repeated polls preserve the balance.
  One tick increments PIC and replaces the balance with a full millisecond.
  The next dispatch splits that full budget. No debt carries over.

The test checks the debit, every poll, the tick and the first successful
dispatch. The two 60-byte empty runs also match every DOS position and
all six hashes against earlier independent IRQ captures. The other ten
runs change the length of the host path passed to MOUNT. Quarter stock
divides each Base inventory by four, leaving rates unchanged.

Across 23,976 transfers, 20,662 resumed immediately and 3,314 required
a tick. The latter had one to three unsuccessful polls. Exact exhaustion
is covered by disassembly and synthetic boundary tests only. No transfer
here landed exactly at zero. Each observed run matched a clean partner's
six files and four logs. Packing reruns each clean launch and checks all
six hashes before retaining its post-tax port digest. With 2,004 measured
clock positions, Go matches all twelve 137,000-byte blocks. These checks
qualify the port phase only.

#### Full scan forecast limits

The following comparison applies the existing 60-byte partial inventory
fit unchanged, including to quarter stock via a test-only call. The first
four schedules were frozen before acquisition. The rest are retrospective
checks. Each row compares 1,000 TIMER ticks and 1,000 DATE days.

| Cycles/ms | Mount bytes | Stock | TIMER misses | DATE misses |
|---:|---:|---|---:|---:|
| 14950 | 64 | empty | 0 | 0 |
| 14625 | 55 | quarter | 11 | 1 |
| 11750 | 40 | quarter | 3 | 0 |
| 14875 | 48 | mixed | 15 | 1 |
| 10000 | 37 | half | 4 | 0 |
| 12999 | 65 | quarter | 9 | 0 |
| 13000 | 58 | quarter | 9 | 0 |
| 15000 | 52 | empty | 17 | 0 |
| 13311 | 54 | quarter | 14 | 1 |
| 13312 | 54 | quarter | 14 | 1 |

The local dispatch prediction still needs the measured entry counters.
The next study measures the split and varies launch path length. Neither this diagnostic nor
the stock qualification changes the public forecast inputs or playable
maintenance.

On the pinned host with the earlier Frida module, run the collector in
a fresh directory. To retry a missing case use its zero-based `--case`
index. The number of unsuccessful queue polls can vary with host timing.
Keep the raw observations and compare dispatch invariants and outputs
across runs. The portable test pins the original archive.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_port_resume.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_resume.py "$scratch/resume.gz" --pack "$scratch/raw"
go test -count=1 ./internal/qbmaint -run 'Resume|Clipping|Partial'
```

### Scheduled events and mount length

These measurements reuse the 12 November 6 resume controls and the earlier
25-length loader study. Each of 34 new observed launches matched its clean
partner's six files and four logs on the pinned arm64 host. Four runs
sample the queue and 30 change the ASCII MOUNT directory length. The latter
use the same generated directory pattern, cycle rate, world, clock commands
and transfer observer. The reference runs also traced queue resumption.
The random temporary suffix
varies as in the original collector.

#### Dividing the remaining budget

`NovemberResume` supplies the combined budget from handler entry.
`NovemberQueueSplit` needs the first future event time, relative to the
current PIC millisecond. The queue observer preserves the little-endian
binary64 head times at entry and successful return of `PIC_RunQueue`.
It checks the handler, tick and successful dispatch against the earlier
resume observations before retaining just the two extra fields per pair
of queue snapshots. Repeated unsuccessful polls may vary in count.

At image offset 0x26b4e0 the pinned host reads the queue head through
0x2009308. It services callbacks while the head time multiplied by the
rate is at or before the used cycles in the millisecond. At +256 the
host computes the remaining distance with a fused multiply-subtract.
Truncate toward zero, allow at least one cycle and cap at the resumed
budget. The difference stays in CPU_CycleLeft. A deadline at or beyond
the next millisecond gives the guest the entire remaining budget.

| Cycles/ms | Stock | Already due | Still future |
|---:|---|---:|---:|
| 10000 | Half | 1721 | 277 |
| 13311 | Quarter | 1780 | 218 |
| 13312 | Quarter | 1780 | 218 |
| 14750 | Empty | 1258 | 740 |

Both counters match the independent earlier observations on all 7,992
transfers. For 1,453 the entry deadline survives unchanged. For 6,539
the observer supplies the replacement deadline at return. Reconstructing
the event stream and callback scheduling from launch alone remains open.

#### Mount-only startup controls

`EstimateNovemberMountStartup` uses an earlier launch at the same rate.
Its inputs are the two path lengths and the reference positions of EXEC
(call 13), first large read (23) and application TIMER (122), zero-based.
It does not consume target positions. This is an empirical alignment
estimate for the pinned command sequence. No playable clock uses it.

* Estimate the EXEC shift as twice the length change times
  `12 + 8 × floor(rate / 1365)`. The per-byte multiplier fits the
  two shell intervals. The divisor follows the pinned `IO_WriteB`
  arithmetic at 0x26c184 +324 through +352. The fit alone does not
  establish the number of actual I/O calls.
* From measured EXEC to call 14 the 30 controls match 17 cycles plus
  the smaller of the remaining millisecond and `111 × floor(rate / 1024)`.
  At 14600 the original 60-byte run took 617 cycles. Paths of 54 and 55
  bytes took 1571 and 1537 respectively. Applying the original 184-cycle
  slope directly to call 23 misses this change in clipping.
* Add an estimated `2945 + 2 × floor(rate / 1024)` to call 14. Short
  reads can clip. Only the large read's millisecond selects the startup
  shift. Apply that shift to the reference TIMER.

| Cycles/ms | Reference bytes | New lengths | First length in later startup group among tested lengths |
|---:|---:|---|---:|
| 10000 | 37 | 58, 59, 66, 67 | 67 |
| 11750 | 40 | 36, 65 | same group |
| 12999 | 65 | 36 | same group |
| 13000 | 58 | 36 | same group |
| 13311 | 54 | 36–39 | 37 |
| 13312 | 54 | 36–38 | 37 |
| 14600 | 60 | 38, 39, 43, 44, 54, 55 | 39 |
| 14625 | 55 | 39, 40 | 40 |
| 14875 | 48 | 49, 50 | 50 |
| 14950 | 64 | 52, 53 | 53 |
| 15000 | 52 | 53–55 | 55 |

The final fit reproduces 29 of 30 startup positions and all 25 prior
14750 Base lengths. Several rates informed the fit. The four new
11750, 12999 and 13000 cases were measured after choosing the slope
formula. For the 22 new runs retaining the original startup, every
position from call 25 onward and all six files also match the reference.

At 15000, changing 52 to 54 bytes adds 368 cycles by call 8 but only
364 by call 9. The loader read is at 119998 instead of the estimated
120002. TIMER is at 188683, a full millisecond earlier than estimated.
Using target EXEC in a separate diagnostic selects the right loader
millisecond for all 30. The next study isolates the difference between calls 8 and 9.

#### Reproduction

Run on the pinned host with the same Frida module as above. Use
`--rate` and `--length` to retry an absent control. Packing checks
the canonical observations against the frozen digest before writing.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_port_queue.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_queue.py "$scratch/raw" --frida-module "$FRIDA_MODULE" --split
python3 scripts/recover_port_queue.py "$scratch/queue.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_queue.py
go test -count=1 ./internal/qbmaint -run 'NovemberQueue|NovemberMount|Resume'
```

### Cursor writes and callback deadlines

#### Where four cycles went

At 15,000 cycles/ms, the 52-byte and 54-byte empty-stock controls
separate by 368 cycles at shell termination (DOS call 8, AH=4c)
and only 364 at DATE setup (call 9, AH=2b). The additional observer
records every `IO_WriteB` between the calls, including PIC and both
cycle counters on entry and return. The seven paired runs give 1,512
writes. Each run has 54 groups of four writes alternating VGA controller
ports 0x3d4 and 0x3d5. A group starts after four guest cycles, or eight
for odd zero-based groups except 13 and 53. Five cycles follow the last
group. Each write costs up to floor(rate / 1365) cycles. At exhaustion
the remaining writes in that group have no budget until guest execution
resumes. The interval model assumes the observed millisecond boundaries.

| Path bytes | Call 8 | Clipped write (one-based) | Actual charge | Call 9 | First loader read |
|---:|---:|---:|---:|---:|---:|
| 52 | 104178 | 72 | 8 | 106657 | 119634 |
| 54 | 104546 | 40 | 4 | 107021 | 119998 |

Both clipped writes target 0x3d5. All other writes in those two runs
cost ten cycles. The longer path thus reaches the loader two cycles before
120000. The first application TIMER stays at 188683 in both runs.

`EstimateNovemberMountIO` takes the reference call 8 position in addition
to the original mount estimator's inputs. It applies the shell length
shift at call 8, replays the reference and projected write intervals,
then propagates the difference through EXEC and loader alignment. The
older API retains the previous fit for callers lacking call 8. Tests
preserve its miss and require the corrected path to match all 30 changed
launches and the 25 earlier Base lengths. The added 51- and 56-byte
controls at 15000 also match. The 14875 mixed control covers consecutive
writes with zero budget. This is a same-rate estimate using a measured
reference launch. General predictions from rate and length alone are open.

#### First future event from the entry queue

For each successful post-transfer dispatch, `observe_port_callbacks.js`
reads the ordered PIC list at entry (handler offset, argument and raw
binary64 time), completed lines at vga+0xc0, line count at +0xb0 and
line and frame periods at +0x160 and +0x140. The pinned text mode draws
400 lines. Its line period in little-endian bytes is `9e0b57792145a03f`.
The first four runs reuse the earlier independent queue-return traces.
The last two were collected after fixing the rule, with separate entry
and return observers. All 15 pairs across startup and callback collection
matched clean DOS files and logs.

`NovemberDeadline` uses the budget from `NovemberResume`. A callback is
due when its time times the cycle rate is at or before the used cycles.
Compare the first surviving event with replacement line deadlines.
A due draw (0x2465f4) advances the completed count. The final draw
enqueues no successor. A due vertical timer (0x245e04) starts the next
frame with the first draw one interval later. Add the interval to the
scheduled time once per step, preserving binary64 rounding during catch-up.
The remaining observed handlers introduce no earlier candidate in this
profile. Tests compare the predicted deadline bits and both resulting
cycle counters to separate observations.

| Cycles/ms | Path bytes | Stock | Dispatches | Changed heads |
|---:|---:|---|---:|---:|
| 10000 | 37 | Half | 1998 | 1721 |
| 13311 | 54 | Quarter | 1998 | 1780 |
| 13312 | 54 | Quarter | 1998 | 1780 |
| 14750 | 60 | Empty | 1998 | 1258 |
| 14625 | 55 | Quarter, held out | 1998 | 1739 |
| 15000 | 52 | Empty, held out | 1998 | 1696 |

All 11,988 deadlines match, including 9,974 replacements. This removes
the need to supply the return deadline. The calculation still needs the
entry queue, scanline count and handler counters. It does not reconstruct
the whole queue after dispatch or predict the next transfer's entry state.

#### Reproduction

Use the pinned host and Frida module described above. Each archive pins
the canonical records independently of gzip. The startup archive retains
the writes and DOS positions and omits variable host poll counts. Use
`--case` to repeat an individual launch in a fresh directory.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_port_callbacks.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_callbacks.py "$scratch/held" --held --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_callbacks.py "$scratch/callbacks.gz" --pack "$scratch/raw"
python3 scripts/recover_port_callbacks.py "$scratch/held.gz" --held --pack "$scratch/held"
python3 scripts/test_recover_port_callbacks.py
go test -count=1 ./internal/qbmaint -run 'NovemberCallback|NovemberCursor|NovemberMount'
```

### November startup and scan propagation

This study uses the pinned November 6 launch above. Each of nine new
observations pairs a clean DOS run with an observed one and requires
identical logs, six output files and 6,880 observed DOS calls. The first
attempt at 14,444 failed in the observation controller. Only the successful
paired retry is retained. No historical observation was replaced.

#### Startup from rate and path length

`EstimateNovemberBoot` accepts 10,000–15,000 cycles/ms and 36–67 ASCII
mount bytes. This is an estimate for one shell, binary and display mode.
The bounds describe inputs, not exhaustive coverage. No reference position
or target file is read. Ten checkpoints including EXEC, loader reads,
seek and first TIMER agree across 117 distinct rate/length pairs in the
launch, ordinary, queue, callback, resume and new controls.

* The boot observer records byte I/O through call 23 at 15000/52,
  14750/60 and 13311/54. After zero-budget initialization, the first
  cursor group starts at one tick plus two cycles. Eleven blocks of
  148 groups end with a four-cycle gap, followed by two more groups.
  Two shell strings each add two groups per mount byte. Each four-write
  group costs up to four times floor(rate/1365), clipped at tick end.
* The two short reads request 26 and 24 bytes. Charge the read delay
  and four cycles per byte against the remaining slice. This accounts
  for clipping near 11010/60. The two long reads align the following
  seek to the second new tick plus 23 cycles.
* Separate tail controls at 14237/45 and 11010/60 cover I/O between
  calls 25 and 122. The cost to call 120 is an empirical aggregate
  of 50,927 cycles plus 72 read delays and one write delay. The final
  eight cursor updates, status read, 35 palette writes and speaker and
  timer accesses are grouped by guest execution gaps. Clipping here
  explains the 10 and 44 cycles lost at 13125/60 and 13250/60.
* Two additional boot launches at 13177/43 and 14444/61 checked the
  model after derivation. Different shell output, interrupts or clipping
  within aggregated intervals could change the result.

#### Propagating the queue

The research model consumes 999 alternating write/read pairs of absolute
handler positions per scan. It uses the position modulo the rate to
reconstruct available cycles, debits each transfer and defers overdue
events across exhausted ticks. Each tick subtracts one from relative
event times. The vertical timer starts a frame with 400 draws, two
retrace events and a display interrupt. The PIT period is 65536000/1193182
ms. Repeated binary64 additions preserve the ordering and rounding of
the retained callbacks.

Across the prior six queue runs plus 11750/40 quarter and 14875/48 mixed,
one measured queue and completed-line count at the first positive dispatch
of each scan suffice for all 15,976 following snapshots, including all
handler offsets and binary64 times. The model also matches the first
future deadline calculated from each observed queue. Arguments and IRQ
service are outside this model.

Starting instead with a vertical event at 5 ms and one PIT period gives
all 15,984 scanline counts. In 28 snapshots only the draw timestamp
differs, by less than 1e-14 ms. The tests retain these differences.
Both cycle counters and PIC tick still match on all 23,976 transfers
in the twelve resume controls. The model does not predict intervening
guest work or establish independent full-scan timing from startup.

#### Reproducing the controls

The archive stores the first 123 positions and I/O samples for the seven
startup runs, and the queue and display samples for two runs matched to
the earlier resume archive. Each case includes six output hashes. Use a
fresh scratch directory and the pinned module above. A failed acquisition
can be repeated with `--case` for the missing key. Packing requires the
entire set and checks the canonical decompressed digest.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_port_propagation.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_propagation.py "$scratch/propagation.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test -count=1 ./internal/qbmaint -run 'NovemberBoot|NovemberPropagation'
```

### Guest costs and deferred draws

The eight full-queue November controls above now have independent guest
work observations. From the estimated startup TIMER, the Go research
replay derives all 6,756 call positions through the last port read per
run (54,048 total). All 15,984 transfers match the archived handler
positions, ordered event times and handlers, scanlines, resumed ticks
and both cycle counters. The calculation consumes no absolute call
positions, measured queue seeds or target output bytes.

#### Why the 28 timestamps differed

The earlier unseeded calculation advanced the display through the last
cycle of every millisecond before the first scan write. A DOS transfer
can instead consume the rest of a tick while a draw is still pending.
For that draw DOSBox subtracts one millisecond before adding the line
period. Reversing those operations changes binary64 rounding. The
difference persists through subsequent draws until another frame resets
the sequence. In the 14750/60 control, for example, read 770 enters
with 115 cycles left in the millisecond and requests 137 bytes. The
transfer alone costs 548 cycles before the read delay. The pending draw
must wait until the next tick.

The model begins with the first complete text frame due one frame
period after tick five. This timing is inferred from the controls.
Scheduling active draws one frame earlier would leave just 12 cycles
instead of the observed 14-cycle read charge at call 130 on 14750/60.
Each transfer charges four cycles per byte. A read first charges at
most floor(rate/1024), limited by the budget to the next callback.
The combined debit clips at tick end. Outside-core I/O after the
transfer is separate. For instance, call 850 also has four cursor writes.
The old transfer-only test retains all 28 differences as a negative
control. The guest replay checks every event with exact equality.

#### Evidence and limits

The observer accumulates the change in nonnegative combined CPU budget
on each outermost normal-core invocation and counts byte I/O outside
that core separately. Nested clock execution stays in the core total.
The four fields per interval are DOS function, requested transfer bytes,
core cost and outside-core byte I/O. Go checks read charges against the
scheduler. During the scan, the only per-interval timing inputs needed
to advance positions are core costs. The replay checks observed I/O
against its calculated charges. These costs include execution overhead
and depend on the specific guest path and scheduling. Predicting them
on unseen worlds remains open.

Each clean/observed DOS pair must match logs and all six files. Packing
also compares all 6,880 DOS handler entries with the independent resume
archive before discarding positions. The committed fixture contains
only work rows and file hashes. Failed controller attempts were excluded.
A retry with a longer watchdog at 10000/37 was reproduced byte for byte
with the ordinary controller. No change to the controller is required.
On the pinned host, use a new directory and repeat missing cases with
`--case` if needed.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_guest_cost.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_guest_cost.py "$scratch/guest.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test -count=1 ./internal/qbmaint -run 'NovemberGuest|NovemberPropagation'
```

### Transfer instruction paths and IRQ0

The Go research replay now calculates four intervals starting at the
write seek for each port. The next four boundaries are the write,
read seek, read and DATE. In tests that start with a measured seek,
no intermediate position or interrupt marker is supplied. In the eight
guest replays above, the write seek itself comes from earlier work.

#### Separating instruction work and scheduling

The normal-core observer records entry and exit CPU counters. A negative
exit includes an unsuccessful final cycle check. Subtract that one cycle
when measuring foreground work, preserving any additional work completed
past the grant. The model reinstates the check on exhaustion and clips
the consumed budget at tick end. DOS transfer charges are separate.

| Interval after DOS handler | Normalized work before IRQ0 |
| --- | --- |
| Write seek | 17 |
| Write | 1,888–1,911 across 18 observed ordinal ranges |
| Read seek | 163 |
| Read through next DATE | 106 except 102, 208 and 951 at ports 232, 466 and 695 |

The write table in `active_transfer_paths.go` records the cost and first
string-operation offset for each range. On each write the pinned normal
core enters DoString with operation 21 and CX 25 three times. Relative
to the first operation the others start 474 and 945 cycles later.
Each charges 24 additional iterations and can overrun the CPU grant.
An overrun at a tick boundary consumes guest work beyond the tick even
though the next tick receives its full budget. These are measured path
classes for this scan. The BASIC branch conditions selecting them and
the unusual read tails remain to be derived independently.

IRQ0 service starts on dispatch of a due PIT event and includes INT 1Ch.
The fitted normalized cost is 15 plus a byte-write delay. The model
clips the delay after eleven cycles when the grant reaches that point.
At 10000/37, port 403, the 16-cycle grant leaves five cycles for the
delay. At 11011/60 Base, call 1408, the first normal-core invocation
takes the seek's 15-cycle grant to -1. The next runs from seven to six
before vector 8. This explains a one-cycle shift of IRQ entry without
an additional foreground charge. The rule for that seek boundary and
the delay model are inferred from these observations. The measured
entry-to-IRET durations in the older IRQ study use different endpoints.

#### Coverage and remaining inputs

* All 81 IRQ, partial and threshold controls reproduce 323,676 following
  call positions and 423 IRQ entries in the modeled intervals. Each group
  of four starts from its own observed seek.
* Five paired clean and observed runs provide 19,980 normalized costs
  and 25 IRQ entries. Three repeat earlier controls with string hooks
  (14750/60 empty, 10000/37 half and 11011/60 Base). Two additional
  launches at 12177/51 empty and 14555/58 mixed use only the core and
  interrupt hooks. Counts overlap the older studies. All five compare
  logs and six output files. The archive stores output hashes, call
  positions, normalized costs, nested IRQ positions and string offsets.
  Failed observer attempts were excluded.
* The eight integrated runs check the original core observations and
  separately zero the 3,995 modeled charges per run. Their inputs end
  at the final read entry, before its DATE tail. All 54,048 positions
  and 15,984 scan queues still match. At that stage the remaining 2,760 intervals per
  run include setup and the DATE and TIMER paths. The model still checks
  I/O observations and requires the same DOS call sequence.

This is bounded research. It does not predict all guest work from a
save or establish arbitrary IRQ behavior. Repeat on the pinned host
with the existing module, using a fresh directory. Use `--case` to
retry individual missing runs before packing the complete set.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_transfer_paths.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_transfer_paths.py "$scratch/paths.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test -count=1 ./internal/qbmaint -run 'NovemberTransfer|NovemberGuest'
```

### November clock paths and setup

This extends the transfer study through all 6,755 intervals from TIMER
122 to read entry 6877. Go checks measured core charges, then repeats
with **all** charges zeroed. The eight runs reproduce 54,048 handler
positions and 15,984 dispatches, queues and deadlines. Function and byte
counts remain inputs. I/O is checked against the model. Neither absolute
positions nor IRQ markers are scheduler inputs in this integrated test.

* **Setup.** The 762 foreground costs from 14750/60 Empty agree with the
  earlier decoder capture and all seven other runs. Use that one template
  at every rate. Three pending end-of-frame callbacks survive the first
  vertical event. For 255 cursor updates, run a copy of the queue up to
  the first OUT, then clip four writes to the remaining grant. The 1,020
  observed writes to 3D4h/3D5h check the call ranges and timing. The
  inferred return tails are 62 cycles within a block and 70 at its end,
  with a possible extra failed cycle check in elapsed time.
* **DATE to TIMER.** Ordinary foreground work costs 3,347 cycles.
  Port 1 adds 813 after the copies. Ports 233, 235, 467, 701 and 930
  shift the suffix by +236, +34,506, −4, +110 and +829 respectively.
  Decoder operation 25 can overrun a grant by one cycle at offsets
  2,700, 2,842 and 2,884 plus that prefix shift. This accounts for
  the 16 one-cycle misses at tick boundaries. Starting each interval
  at its recorded DATE independently matches 81,000 TIMER entries
  across the existing 39 + 14 + 28 controls, including the final port.
* **TIMER to write seek.** Each of the 999 paths per run includes
  two to four charged operation-25 offsets and twelve operation-17
  sites following operation 8. At those sites a normal one-cycle
  refund disappears on an exact grant boundary. Remove this charge
  and nested IRQ service when packing. Go restores them from the
  computed grants and moves subsequent offsets accordingly. Before
  refund normalization, 34 of 999 path records differed between
  13311/54 and 13312/54 Quarter. All 999 now agree. Both replays
  consume the lower-rate template. This pair does not establish a
  predictor for other clocks or stock layouts.

The compact fixture records foreground paths, cursor observations and
six output hashes per case. Two independent observer passes check core
counts, exits, IRQ nesting, overruns and charged copy offsets against
one another. Both must match the original 6,880 DOS call snapshots
(first five fields) and output hashes. Each acquisition also compares
logs and six files with an unobserved run. A separate cursor pass
checks the setup reference. Failed attempts are excluded. The cursor
pass and the retried 14625 TIMER pass used a disposable controller
with a 150-second watchdog and 160-second outer timeout. The committed
controller retains its normal deadline.

Repeat with the pinned host and existing Frida module in an empty
directory. Retry a failed case with `--case` in a fresh directory.
The portable tests need only the compact fixtures.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_clock_paths.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_clock_paths.py "$scratch/clock_paths.json.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run 'November(Date|Guest|SetupCursor|Transfer)'
```

### November TIMER arithmetic

For each of ports 1–999 the private Go model computes foreground
work, twelve refund sites and the ordered copy offsets before the
write seek. It uses the day at DATE and the minute at TIMER. Crossing
midnight between the two reads keeps the earlier day and reduces
the clock charge by 38. MBF SINGLE subtraction, division, addition
and multiplication produce elapsed time and production. The charge
model tracks exponent alignment, rounding and ties, the divide-by-ten
remainder, rate increases, eight-day stock comparisons and the
running maximum. A wide stock sum survives until the observed
rounding points. The scheduler applies interrupts, copy overruns
and lost refunds separately.

These are inferred costs fitted to the pinned November 6 world
starting at 23:59:59. After removing commodity work, the original residual
clock charge was calibrated for PIT advances 0–30. The next study replaces this table. The exceptional
allocation and copy paths still use scan ordinals. The predictor
rejects unknown port blocks and unmeasured ticks. This does not
qualify arbitrary inventories, other start times or playable timing.

The eight earlier clock controls and 16 paired decoder controls
agree at all 23,976 TIMER paths, including intermediate offsets.
The repeat controls helped derive the model. Their positions and
six file hashes are checked against earlier DOS runs. Five additional
setup controls isolate opcode 17. At 11008 the second refund at
call 352 is lost, shifting the later offsets and exit by one cycle.
At 11009 all four succeed. The other losses occur at call 275
at 10250 and call 356 at 11005 and 14250.

For a separate end-to-end check, reuse only the function and byte
sequence and 762 setup costs from 14750-60-empty. Start from the
boot model and compare calls 122–6877 inclusive with the archived
ordinary, IRQ, partial and empty threshold runs. All 783,696
positions match across 116 distinct rate/layout pairs at mount
length 60. This comparison does not use the target positions to
advance the clock. It stops before the last DATE and TIMER. The
nine below/nearest/above threshold controls are covered separately below. Existing
estimates and exact replay admission are unchanged.

Repeat on the pinned DOSBox Staging host with the installed Frida
module. The paired passes use the existing DATE and TIMER observers.
The setup observer records decoder operations before the first DATE.
Only complete captures with matching clean and observed outputs
were retained. Slow runs used a disposable 150-second watchdog
and 160-second outer timeout. Retry incomplete captures in a new
directory with `--case`, keeping the complete pair together.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_timer_arithmetic.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_timer_arithmetic.py "$scratch/timer_arithmetic.json.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run 'November(Timer|ForecastScan|Guest)'
```

### Clock costs and threshold scans

The earlier TIMER traces expose four opcode 13 sites and the first
opcode 25 site before the commodity loop. The fifth offset plus a fixed
187 cycles gives the clock contribution to the first refund. The
research predictor now calculates those offsets from PIT hundredths
and the saved production minute. Before midnight the variable work
includes normalizing hundredths, rounding seconds and minutes and
an exact division shortcut. After midnight the subtraction cost
depends on the exponent gap, discarded bits and renormalization.
Zero follows a shorter path. A DATE read before midnight followed by
a zero TIMER saves 28 cycles by the third site and another ten by the
fifth. These are inferred branch costs fitted to observed instruction
offsets. This study covers advances through 30 ticks. The next study adds slower launches.

Repeat the original threshold layouts at 10000, 11010 and 14750
cycles/ms with the original 60-character mount length. Each layout
starts at the nearest SINGLE stock to the opening promotion threshold
or one representable step below or above it. The paired DATE and
TIMER decoder passes each require clean DOS file and log equality.
The compact fixture retains positions and six file hashes for comparison
with the original IRQ archive, plus the normalized costs, twelve refund
offsets and comparison starts and widths for 8,991 TIMER paths. Clock
prefix comparisons skip first-port initialization and IRQ-interrupted
prefixes only. The 8,847 remaining prefixes cover all 31 ordinary
states and the split read at call 4947 in 11010-above.

The first successful rate increase costs 108 extra cycles once per
scan. It can occur at different ports and commodity slots. The wide
stock divided by ten determines both the increase and how far the
comparison proceeds. An equal leading byte can expose one, two or
three charged iterations. Of 45,041 charged comparisons, 810 consume
two iterations and 141 consume three. Five two-iteration comparisons
overrun a grant. Three exceed it by one cycle and two by two cycles,
before the failed final check. The packer verifies these exits. The
scheduler finishes the comparison before dispatching the next event.
Existing single-iteration fixtures
retain their original format and checks.

With the same setup template and call shapes as the preceding study,
the nine additional scans match all 60,804 positions at calls 122–6877.
That brings the total to 844,500 positions in 125 distinct scans. The
last DATE and TIMER are covered in the following study. This qualification
does not expand the public inventory estimator or playable maintenance.

Repeat on the pinned host with the existing Frida module. The recorded
runs used the longer disposable watchdog described above. Use an empty
directory for each attempt and retain complete pairs only.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_threshold_paths.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_threshold_paths.py "$scratch/threshold_paths.json.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run 'November(Threshold|Timer|ForecastScan|Guest)'
```

### Final port and later clocks

Continue the scheduler from the last read at DOS call 6877. Apply
the 137-byte transfer debit and read delay, then the 106-cycle read
path and the final DATE path. The four new paired decoder passes
confirm 3,347 foreground cycles for DATE with comparison offsets
2,700, 2,842 and 2,884. The forecast ends at TIMER entry, call 6879.
It uses the same fixed call shapes and measured setup template as
the earlier study. Neither final position is an input.

All 125 archived cases and four slower controls match at all 871,782
positions from call 122 onward. Feeding the predicted clocks into
port production and applying the hiring tax reproduces each complete
137,000-byte DOS port block. Each slower launch also retains the
last record for a direct 137-byte comparison.

| Cycles/ms | Inventory | Last PIT advance | Final DATE to TIMER cycles | Later uninterrupted prefixes |
| ---: | --- | ---: | ---: | ---: |
| 8000 | Base | 37 | 3361 | 171 |
| 8500 | Empty | 33 | 3360 | 66 |
| 9000 | Base | 33 | 3358 | 80 |
| 9500 | Mixed | 30 | 3358 | 0 |

At 9000 the previous arithmetic model first missed four cycles at
advance 32. The magnitude of the elapsed fraction of a day drops
one binary exponent. The inferred cost adds one cycle to division
and three to alignment for addition. The same rule matches the
8000 and 8500 runs. The 317 uninterrupted prefixes check five
intermediate offsets across advances 31–37. All 3,996 complete
TIMER-to-seek paths are checked including those interrupted by IRQ0.

The slower launches use a 60-character mount. This stage admitted four
rate/layout combinations below 10000. The 8000 scan
takes just over two seconds from PIC origin. Its private safety
limit is 2100 ms. Public timing interfaces and the separate queue
replay retain their original range. The two decoder runs each
match their clean partner’s files and logs. A third clean run
provides the port block digest and last record, with all six file
hashes matched across passes. This checks DOS repeatability and Go
port output. It does not establish a full six-file Go forecast,
work after the last TIMER, arbitrary launch times or tick 38.

Repeat with the pinned host and Frida module. Captures used the
longer disposable watchdog described above.

```sh
scratch=$(mktemp -d)
python3 scripts/recover_late_clocks.py "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_late_clocks.py "$scratch/late_clocks.json.gz" --pack "$scratch/raw"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run 'November(LateClock|ForecastScan|Guest)'
```

### Startup loops and clocks through tick 44

Five more November 6 launches start at 23:59:59 with a 60-byte mount.
The extra runs use 6750 Base and Empty, 7000 Base, 7200 Mixed and
7500 Base. The last acquisition, 6750 Base, tests the model at
advance 44. Each of the five reproduces all 6,758 DOS call positions
from the first TIMER to the last, all 999 TIMER-to-seek paths, the
last 137 bytes and the complete 137,000-byte post-tax port block.
Together with the earlier controls that makes 134 scans and 905,572
positions. The input is still the November call sequence, selected
inventory and residual setup costs. The calculation never takes the
target scan's observed positions or output block as inputs.

* **Clock.** Advances 38–44 reach 1.04–1.37 seconds after midnight.
  The integer component adds 54 cycles before the second copy.
  The next interval depends on the shift to align the fractional
  hundredths, rounding, and a five-cycle carry at 128 hundredths.
  Subtraction can lose two exponent levels. The short multiply tests
  the product's low word, including a case where neither factor has
  a zero low word. The first five operation offsets are checked on
  uninterrupted late paths. IRQ paths still count in the full test.
* **Loader.** Reuse the three pending end-of-frame events. The
  observed 32,760 and 12,520 repeat counts at calls 97 and 102
  locate the two long copies. From call 102 onward each exhausted
  intra-tick grant adds a failed check. The 7000 case loses three
  cycles in call 102. At 7200 they fall in 102, 105 and 120. At
  7500 only 102 loses a cycle, and both 6750 cases lose one in 120.
  The model predicts the aggregate before and after entry to 120.
  It still uses a measured cost to reach 102.
* **Setup.** For calls 122–883, repeated file operations, two
  127-seek loops, seven record updates, 48 reads and cursor blocks
  supply 698 of 762 foreground intervals. Check their functions,
  byte counts and costs against eight existing captures. Cursor I/O,
  interrupts and missed refunds are separate. Loop bounds, special
  exits and body costs are specific to this program and input.
  The other 64 charges still come from 14750/60 Empty.
* **Heap.** Reuse the five spans and count the opening free extents
  in the launch headers, including temporary strings on reuse.
  Charge six allocations before TIMER, twelve through the successive
  refunds and one after the read. Splitting leaves a new free block.
  An exact fit saves four cycles. Crossing spans costs eight cycles
  per extra joined block plus a measured transition cost. A six-byte
  request can skip the four-byte span entirely. For the DATE path
  that fits it exactly only the combined transition cost is fitted.
  This predicts the five exceptional DATE prefixes, three read
  changes and TIMER adjustments without testing their port numbers.
  It does not simulate arbitrary BASIC heaps.
* **Writes.** The first repeated copy follows the bit width of the
  current ordinal, with four more cycles before a width change.
  The suffix follows the next ordinal's width. The width baselines
  and first and last write adjustments are empirical.

A separate 14750/60 Empty observation checks 45 intervals against
normal-core guest instruction addresses. All 6,880 DOS counters and
six file hashes match the existing resume run. The compact fixture
counts dispatches and complete eight-instruction sequences from
BRUN30 9f47 through 9f55. The DATE interval at 235 has 37,846
dispatches and 4,305 loop iterations. TIMER at 469, 703 and 937 has
4,305, 4,305 and 4,304 iterations respectively. The short walks
also match, including 46 joins across two transitions at 935.
The two regular setup seek paths take 45 dispatches each and their
exit takes 49. A dispatch count can differ from charged cycles.
The sampled writes have 104 more cycles than dispatches except for
the final write, which has 105. The observer verifies counts, not
the cause of every fitted difference. Exploratory timeouts and
missing or incomplete trace flushes are excluded.

Each of the DATE, TIMER and loader passes agrees with an independent
clean DOS run on logs and all six files. A separate clean run supplies
the final record and port hash. The packer compares the loader's
call sequence and counters with the DATE pass before reduction.
These are DOS repeatability checks. Go output comparison covers the
port block only. The slow cases are private, with a 2500 ms guard
below 8000. Public timing estimates, exact maintenance replay,
gameplay and saves retain their existing bounds.

Repeat on the same pinned arm64 host. As above, slow observations
used disposable copies of the controller and capture wrapper with
150 s and 160 s deadlines. Keep the original scripts unchanged.
The controller's default and upper bound are both 30000 ms.

```sh
scratch=$(mktemp -d)
sed 's/30000/150000/g' scripts/capture_maintenance_clock_neutral.mjs > "$scratch/controller.mjs"
sed -e "s|SCRIPTS / 'capture_maintenance_clock_neutral.mjs'|Path('$scratch/controller.mjs')|" \
    -e 's/timeout=40, stdout=subprocess.DEVNULL/timeout=160/' \
    scripts/recover_november_costs.py > "$scratch/recover_november_costs.py"
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_extended_clocks "$scratch/raw" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_extended_clocks.py "$scratch/extended_clocks.json.gz" --pack "$scratch/raw"
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_port_pc "$scratch/pc.json" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_port_pc.py "$scratch/port_pc.json.gz" --pack "$scratch/pc.json"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run November
```

### November instruction costs

Two fresh DOS runs revisit 14750/60 Empty and 13311/54 Quarter.
They reuse the existing worlds and resume baselines, so the total
remains 134 scans. Each observed run matches its clean partner on
logs and six files, and its earlier capture on six hashes and all
6,880 DOS entries. The new observer records normal-core instruction
addresses, string operations and CX before and after execution.
It excludes IRQ0 service. The loader also records individual
dispatch budgets for calls 97, 102, 120 and 121.

**Setup.** Across both runs, the same 206 loader and setup paths
have identical ordered dispatch addresses and string lengths after
joining restarts. A move can exhaust one grant and resume at the
same instruction in another. Count that site once and add its CX
iterations minus one. A zero-length REP refunds its dispatch.
The portable fixture groups addresses by visit count. Go multiplies
visits by the number of sites and adds the string adjustments for
the remaining 64 setup intervals. All 762 charges agree with the
eight earlier decoder controls. The old per-interval totals are
checks only. The 64 branches still require an observed instruction
profile and the fixed call sequence. This does not predict control
flow for a changed startup program or different files.

**Loader.** Calls 25–101 include 71 four-byte reads. The first,
seventh and last differ from 26 dispatches by +2, +1 and −3.
At call 97, 782 normalized dispatches include a 32,760-iteration
clear. Individual budgets show refunds at guest addresses A521
and A5F1 and one missed check during the clear. At call 102 the
12,520-iteration copy is part of 383 normalized dispatches, with
another refund at 90776. The packer verifies the three corrections,
display charges and palette writes. The two loader subtotals match
the previous 36,905 and 14,022 before variable I/O and later grant
boundaries. Fixed service path lengths remain observation-derived.

**Writes.** Twenty writes per run cover the initial write, binary
width boundaries and final pair. The alignment routine at guest
9B5C3 takes a three-instruction loop per bit below six. From six
on it handles a byte and corrects the remaining distance with
four instructions per bit below eight or three above eight.
The incoming gap is the current bit width minus one and the
outgoing gap is twelve minus the next width. The two fixed parts
outside alignment take 275 and 612 dispatches on ordinary paths.
The three copy sites are separated by 474 and 471 charged cycles.
At write 999 a second byte comparison adds a cycle before the
first copy. Both runs reproduce the same charged offsets even
where a repeated instruction restarts.

**Allocator.** The packer isolates each allocation from BRUN30
9EB2 to 9EDD in 17 exceptional intervals. The ordinary split has
27 dispatches and an exact fit has 23. A single live descriptor
on a slow transition gives 63 before the eight-instruction joins.
A short free tail adds 17 and a second descriptor adds nine.
The span ending at 976A can be consumed or skipped. DATE at 235
takes 59 dispatches for the exact fit there and then 65 plus
4,305 joins on entering the last span. Previously only their
combined cost was checked. The other three long walks skip
that span and take 104 dispatches before joins. These branches
apply to the five observed spans only.

Repeat using the same pinned host and disposable watchdog setup
from the preceding section. Use an empty output directory.

```sh
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_guest_paths "$scratch/paths" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_guest_paths.py "$scratch/guest_paths.json.gz" --pack "$scratch/paths"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run November
```

### Changed startup files and slower clocks

These are two separate November 6 experiments at 23:59:59 with a
60-byte mount path. Each observer pass matched its clean DOS log
and all six output files. The Go forecast uses the old call template,
instruction profile and before files. The new positions, heap cursors
and output hashes are test oracles only. Go checks the post-tax
137,000-byte port block and the final 137-byte record. This does
not predict all six output files for changed worlds.

**Input changes at 14750 cycles/ms.** Start with the two 86-byte
records in Base YTRMSG.DAT. Append one through six exact copies of
the first. Each extra record repeats seek, read, seek and write
(calls 355–358) and adds three six-byte free blocks before the
last two persistent strings. The first DATE cursor moves from
0x9780 by 18 bytes per copy while the end stays at 0xFC56.
The packer compares the complete opening header list to the old
launch with those insertions and a shorter terminal free block.
Go checks every setup function and foreground cost, all 1,000 DATE
and TIMER cursors and the 999 following seek cursors. Starting at
call 122, each run compares 6,758 positions plus four per extra record.
The loop shape and allocation shift follow the count. Small read,
write and exit cost adjustments remain fitted to these counts.

Two independent controls replace the first Dummy in YTNAME.DAT with
12 As or insert 200 Xs and CRLF immediately before YTNEWS.DAT EOF.
Both retain the original setup and heap. Bytes after EOF, arbitrary
messages and combinations of edits are excluded. The private selector
checks the other files and rejects unknown variants.

**Unmodified Base at slower rates.** The 6500, 6250 and 6000 runs
reach PIT advances 46, 48 and 50 respectively. Each checks all
6,758 positions from the first TIMER, the loader, TIMER arithmetic
and later comparison sites. At 6500 the call-97 clear has no failed
check with budget remaining in the tick. That one-cycle correction
is specific to this rate. The loader now runs each display gap
through the scheduler and clips writes to the available grant.
The last five advances use calibrated normalization corrections.
The private guard below 6750 is 2800 ms. Public admission is unchanged.

At 6500 the interval totals alone cannot order IRQ0 relative to two
comparisons and one refund. A separate pass measures 40, 21 and 34
failed checks before IRQ0 at calls 3519, 4437 and 4569. Compare the
interrupt counters and all DOS positions before subtracting service.
The first comparison and refund follow the interrupt. The second
comparison precedes it. Missing or inconsistent observations fail
verification.

Repeat using the pinned host and disposable 150/160-second watchdog
setup in the tick 44 section. Use fresh output directories.

```sh
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_input_paths "$scratch/inputs" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_input_paths.py "$scratch/input_paths.json.gz" --pack "$scratch/inputs"
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_slower_clocks "$scratch/slower" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_slower_clocks.py "$scratch/slower_clocks.json.gz" --pack "$scratch/slower"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run November
```

### Message contents and loader deadlines

The November 6 launch still uses 23:59:59 and a 60-byte mount path.
Every instrumented run agrees with a separate clean DOS launch on
logs and all six files. Go predicts 128,634 handler positions from
the first TIMER across 19 scans, the DATE/TIMER and seek heap
cursors and each post-tax port block. Six additional runs test
loader timing only. None change the public clock or save format.

| Cycles/ms | Records and 72-byte text | Purpose |
| --- | --- | --- |
| 14750 | Original 2–8, blank and filled 2, 5, 8 | Count versus content |
| 7000 | Original 3 | One extra allocation group |
| 6750 | Filled 8 | Six extra groups |
| 6500 | Filled 5 | Three extra groups |
| 6250 | Blank 8 | Six extra groups |
| 6000 | Blank 5 and original 2 | Expanded heap and late clock paths |

**Content.** Keep the 12-byte header and trailing word of each
86-byte YTRMSG.DAT record. Fill each body with spaces or use a
different repeated letter per record starting at A. At 14750 the
only changed output is YTRMSG.DAT. The packer checks all 13 scans
against the prior input controls, using the timing-equivalent name
control for two records. It compares normalized dispatch sequences
and string iteration counts across contents and rates for each
count. All 422 message intervals agree with the Go work estimates.

**Message costs.** The 349 conversion takes a byte shortcut below
256 bytes. Otherwise the loop at 9B0D7 costs seven dispatches per
bit needed to reach 16 bits. At 350 division by 86 takes four more
dispatches when the normalized file length is less than the normalized
record size. The shift at 9B164 then takes six instructions instead
of two at 9B172. For later reads and writes the ordinal conversion
at 92121 costs three dispatches per shift to 24 bits. Adding one
uses the alignment loop at 9B5F6 and four extra instructions at
9B60E on a width increase. The penultimate write compares an extra
byte. The last write omits conversion of the next ordinal. Fixed
path lengths still come from the shared profile and observed traces.

**Clock costs.** At 6000 the new observer counts guest dispatches
between the first four op-13 sites for advances 40–50. Exact division
by 60 skips a dispatch at 9B764. When the centisecond field and 100
have equal width the alignment path at 9B590 is bypassed, saving nine
fixed instructions beyond the shift cost. Each further exponent drop
in the subtraction adds a normalization pass at 9B651, four net
dispatches. These replace the five late adjustments. The largest
qualified advance remains 50.

**Loader.** Handler 209DC4 first appears between calls 1 and 2.
Its measured deadline agrees with adding five milliseconds at
shell position plus 13 cycles, then rolling the relative binary64
time down to the target tick before truncation. A deadline inside
the four-byte read debit adds no failed decoder check. A deadline
inside foreground work adds one. The latter can occur in a short
read or the long clear. This explains why the 6500 run lost no
cycle at 97. The first three probes distinguished the cases.
The last three were predicted before capture.

| Cycles/ms | Call with failed check before 102 | Call 102 position |
| --- | --- | --- |
| 6450 | 97 | 108304 |
| 6475 | none | 108578 |
| 6525 | 91 | 109129 |
| 6465 | 97 | 108469 |
| 6490 | none | 108743 |
| 6510 | 92 | 108964 |

The loader controls also check the first TIMER. They do not admit
six more complete scans. The tests exclude other payloads, metadata,
rate combinations and text-file combinations. Go has not reproduced
all six output files for these variants.

Repeat with the pinned host and the disposable watchdog setup from
the tick 44 section. A failed observer run produces no case file.
Retry just that key with `--case` before packing the complete set.

```sh
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_message_paths "$scratch/messages" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_message_paths.py "$scratch/message_paths.json.gz" --pack "$scratch/messages"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run November
```

### Radio retention and mount timing

The 21 November Base controls reuse the original six inputs and vary
only YTRMSG.DAT or the ASCII mount length at each rate. Every observed
launch agrees with its clean DOS run on six output files and logs.
Six additional instruction traces check the shorter message paths.
A separate decoder trace checks the short-mount cursor boundary.
The portable fixture pins input and output mail, six output hashes,
handler positions, heap addresses, message work and post-tax port data.

At 14750 cycles/ms and 60 bytes, the 14 variants include an empty file,
either original record alone, the first alone marked read, either or
both marked read in the pair, exchanged addresses, separate sender and
recipient changes, nonzero trailing words, two nonzero flag variants
(including a negative value) and a zero exponent with nonzero low bytes.
A zero MBF exponent discards the row. DOS rewrites the first 84 bytes of
each survivor in order and clears the final two bytes. Each input needs
a seek/read pair. Each survivor needs a seek/write pair. An empty file
omits eight calls, a single discarded row omits six and a single retained
row omits four relative to two retained rows. The first retained row
takes a distinct setup path if the first input was discarded.

Heap placement follows survivors. Each missing survivor removes three
size-5 tags and restores 18 bytes to the free span. The three retained
counts give three distinct port blocks despite identical final TIMER
positions. Go checks every recorded heap site, 11 boot checkpoints,
all 6750–6758 handler positions from the first TIMER, the final record
and the complete post-tax port block. The message costs are measured
dispatch and repeat counts. The timing forecast uses the existing
shared setup profile and the before files, without the target positions.

| Cycles/ms | Mount bytes | Seek 25 | Copy 102 | First TIMER | Last TIMER |
| --- | --- | --- | --- | --- | --- |
| 6000 | 36, 67 | 66023 | 103283 | 118488 | 16654392 |
| 6500 | 36, 55 | 65023 | 102354 | 117665 | 16639586 |
| 6500 | 56, 67 | 71523 | 108853 | 124164 | 16646085 |
| 14750 | 67 | 147523 | 185422 | 201183 | 16787691 |

At 6500 the 55-to-56-byte change moves the seek one tick later.
The copy and both TIMER endpoints move by 6499 cycles. At 55 bytes,
call 696 enters with 144 cycles and one left outside the grant. After
the clipped cursor write, a one-cycle restart runs before rollover.
Counting the failed check first predicted call 697 one cycle late.
The same correction matches the 36-byte launch.

These controls qualify only the listed combinations. They do not cover
new mail or deletion during this scan, arbitrary files, or a complete
Go replay of all six outputs. Use the pinned host, the disposable
watchdog from the tick 44 section and an empty output directory.

```sh
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_retention "$scratch/retained" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_retention.py "$scratch/retention.json.gz" --pack "$scratch/retained"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run NovemberRetention
```

### Mixed retention and deleted players

The mixed controls reuse the Base message templates and existing
November launch observers. A 1 denotes a retained row, a 0 an already
read row, in file order. At 14750 cycles/ms and 60 mount bytes the
patterns are `10101`, `01010`, `10001`, `00000` and `01100101`.
At 6500 cycles/ms the paired mounts give these final port TIMER positions.

| Mask | Retained | 55 bytes | 56 bytes | Difference |
| --- | --- | --- | --- | --- |
| `11111` | 5 | 16646085 | 16652586 | 6501 |
| `10101` | 3 | 16642807 | 16649325 | 6518 |
| `01010` | 2 | 16642807 | 16649325 | 6518 |
| `01100101` | 4 | 16649325 | 16655852 | 6527 |

The first TIMER moves from 117665 to 124164 in each pair. The
6499-cycle startup difference alone cannot predict the last TIMER.
The private forecast uses the input ordinal for the next read and
the survivor ordinal for the output seek. A discarded read after
the first row follows the corresponding write cost plus 31 cycles
and omits both output calls. The first survivor after a discard
uses the previously measured 1354-cycle path. These rules are inferred from the measured controls.
The additional radio timing holdouts below test these rules.

Each clean DOS run agrees with its instrumented run on six files
and logs. Go checks the radio bytes, message costs and refund sites,
11 boot positions, all 6760–6774 positions from the first TIMER,
the heap addresses, last record and entire post-tax port block.
Other rate, mount and file combinations remain outside this matrix.

The deletion control separately reuses the day-310 input from
`lifecycle_delete` with five distinguishable messages. It uses the
original lifecycle recipe at 00:00:02 and 2000000 cycles/ms on
November 6 and 7, with two unmodified DOS runs per day. The late
November port observer did not produce a complete trace for this
world and supplies no timing evidence for deletion.

| Input | Day 310 | Day 311 |
| --- | --- | --- |
| A to deleted slot 2 | Marked read | Removed |
| B from slot 2 | Marked read | Removed |
| C already read | Removed | Absent |
| D between survivors | Kept | Kept |
| E both addresses slot 2 | Marked read | Removed |

Only YTRMSG.DAT differs from the original day-310 outputs. This first
fixture retains six output hashes on day 310 and radio bytes on day 311.
The following section extends the same input to two complete days.
Use the same pinned observer and disposable watchdog as above in an
empty output directory.

```sh
PYTHONPATH="$scratch:$PWD/scripts" python3 -m recover_mixed_radio "$scratch/mixed" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_mixed_radio.py "$scratch/mixed_radio.json.gz" --pack "$scratch/mixed"
python3 scripts/test_recover_port_callbacks.py
go test ./internal/qbmaint -run 'NovemberRetention|Active|Player'
```

### Deletion and cloak expiry

`ReplayDeletionChain` accepts nine starting fingerprints. The first
three controls start on day 310 with Q eligible for deletion.
The baseline reuses the five messages above. The other two cases set
only R’s cloak at offset 125 in record 3 to an MBF SINGLE representing
0.01 or 0.05. Each day starts at 00:00:02 on November 6 or 7, 2026,
at 2,000,000 cycles/ms. Go takes all six files it produced on day 310
as the sole input for day 311. Each day compares YTDATA.DAT, YTNAME.DAT,
YTNEWS.DAT, YTYNEWS.DAT, YTRMSG.DAT and YTSCORE.ASC byte for byte.

| Starting cloak | Day 310 messages | Day 311 messages | Cloak bytes after expiry |
| --- | --- | --- | --- |
| Unchanged | A, B, D, E | D | No expiry |
| 0.01 | A, B, D, E, notice | D, notice | `00 00 cc 00` |
| 0.05 | A, B, D, E, notice | D, notice | `00 00 60 00` |

In both expiry cases Q’s deletion line precedes R’s expiry line and
the Xannor report. The private notice has flag 1, recipient 3 and
sender −2. It carries the November 6 timestamp and a space-padded
72-byte body. Day 311 drops the three newly marked messages, preserves
D and the notice in order, and copies the previous newspaper to
YTYNEWS.DAT. The zero exponent prevents a second expiry notice even
though the stored mantissa differs between cases.

Each control repeats the unmodified DOS run before measuring individual
helper calls in disposable copies. Ordinals are one-based within each
family. The first late reading changes from 1.97 to 2.03 seconds.

| Day | Calls at 7900 | First late | Calls at 7946 | First late |
| --- | --- | --- | --- | --- |
| 310 | 44 | 30 | 1 | 1 |
| 311 | 42 | 29 | 9 | 5 |

November replay now predicts these transitions. Tests check the caller,
timer and incoming RNG state at every helper and a stop beyond the
last call in each family. The day-311 Mercenary phase consumes the
final two calls at 7900. The five additional controls below
use the same six-file and helper checks. They add ten days, 60 output
files and 515 helper calls. The replay consumes only the initial files.

#### Same-player precedence and generated mail

* **short and long** move the expiry condition to Q, keeping R unchanged.
  Q last played on day 296. On day 310 expiry takes precedence over
  deletion at both 0.01 and 0.05. DOS leaves `00 00 cc 00` and
  `00 00 00 00` respectively. The second residue differs from R’s
  and is specific to this control. A, B, D, E and Q’s expiry notice
  are unread. On day 311 DOS deletes Q and marks all except D,
  retaining the five bodies in order. The day-312 continuation is described below.
* **pair and jackpot** reuse the November combat worlds with an inactive
  S in slot 4, last played on day 295. The original mail references
  to Q now address S. Day 309 deletes S and marks A, B and E.
  Two combat notices follow D and E in the pair case and seventeen
  in the fleet case. Q dies in the pair case and survives in the fleet
  case. Day 310 keeps D followed by all new notices. The jackpot
  input with these changes produces no award.
* **lottery** uses the October blocked-HQ world with P51 marked dead
  and last played on day 284. On day 298 DOS deletes P51 and awards
  P6 a planet in sector 1817. The sole message is the award notice.
  Day 299 retains it byte for byte and updates the awarded planet.
  The combined award control below uses a different world.

November runs use 00:00:02 at 2,000,000 cycles/ms. The table gives the
first helper at 2.03 seconds on each successive day. A dash means the
family never advanced from 1.97 seconds.

| Control | Days | 7900 | 7946 |
| --- | --- | --- | --- |
| short, long | 310, 311 | 34, 27 | –, 4 |
| pair | 309, 310 | 25, 42 | 2, – |
| jackpot | 309, 310 | 31, 37 | –, 18 |

October 25 starts at midnight at 200,000 cycles/ms. The port timestamp
advances at records 3339 and 4009 to 0.05 and 0.10 seconds respectively.
Both helper families start at 0.10. Family 7900 advances to 0.16 at
call 29 and 0.21 at call 41. Family 7946 advances to 0.16 at call 14.
October 26 starts at 00:00:02 at 2,000,000 cycles/ms with helper readings
of 1.97 throughout. These are measured schedules. No playable save or
CLI changes.

Reproduce in a new folder with the existing pinned DOSBox Staging host.
Use `--case base`, `--case short` or `--case long` for one chain.
The Go test pins each compressed archive and checks the original mixed
control independently.

```sh
python3 scripts/recover_deletion_chain.py "$scratch/deletion"
for name in base short long; do
  cmp "$scratch/deletion/deletion_$name.json.gz" "internal/qbmaint/testdata/deletion_$name.json.gz"
done
python3 scripts/recover_deletion_events.py "$scratch/events"
for name in short long pair jackpot lottery; do
  cmp "$scratch/events/events_$name.json.gz" "internal/qbmaint/testdata/events_$name.json.gz"
done
go test ./internal/qbmaint -run 'TestDeletion(Chain|Events)DOS'
```

#### Deferred purge and simultaneous award

Both same-player chains continue directly from Go’s six day-311 files.
On November 8 DOS removes A, B, E and the generated expiry notice,
leaving only D. In sector 712 a force of 97,128 Mercenaries loses 93
to a mine. The surviving 97,035 fight 16 Xannor farther along the
route. This survival path is restricted to the measured active world.

For the November 5 combined run, reuse the fleet deletion world,
set Q’s fighters to 1,000 and copy R into slot 44 with the name T.
DOS deletes S, kills Q during revenge and awards T planet slot 19
in sector 1957. Four incoming records precede eight combat messages
to Q and the award notice to T. On day 310 only D and the nine new
messages remain, in order. The awarded planet remains linked to
sector 1957 and owned by T.

| Control | Day | 7900 calls | First late | 7946 calls | First late |
| --- | --- | --- | --- | --- | --- |
| short and long, each | 312 | 46 | 34 | 12 | 9 |
| Combined | 309 | 335 | 95 | 3 | 2 |
| Combined | 310 | 45 | 41 | 11 | – |

Launch at 00:00:02 with 2,000,000 cycles/ms throughout. The observed
transition is from 1.97 to 2.03 seconds. Several candidate transitions
produce the same six files on day 309. The individual helper stops
identify call 95. Tests check all 510 calls and 24 output files across
the four days. The two purge fixtures start from pinned DOS observations
for acquisition only. The Go tests replay from day 310 without feeding
in any subsequent observations.

```sh
python3 scripts/recover_deletion_followup.py "$scratch/followup"
for name in purge_short purge_long award_309 award_310; do
  cmp "$scratch/followup/$name.json.gz" "internal/qbmaint/testdata/$name.json.gz"
done
go test ./internal/qbmaint -run TestDeletion
```

### November deletion clock prediction

For November 5–8 at 00:00:02, 2,000,000 cycles/ms and a 60-byte mount,
the eight November starts in `ReplayDeletionChain` use a running guest
cycle estimate. The historical transition tables above are comparison
data. No helper ordinal, trace or output file determines the tick.
The October blocked-HQ case still uses its recorded transitions.

Initial calibration used the 18 existing November days. The first port
TIMER marks the end of setup and the player scan. The per-record model
[below](#player-costs-and-rollover) supersedes the original flat charge
of ten million cycles per deletion.
Allow 18,780,000 cycles for the economy, subtract 80,000 per deletion
and add 180,000 for the initial day-309 layout. These are fitted
aggregate costs. The economy stays in the launch tick in these runs.

The pursuit estimate follows the previous Wanderer sector, leader
setup, revenge, candidate retries, first sector-table load, breadth-first
search expansions, actual arrivals, ground encounters, ship combat rolls
and deaths. Convert cumulative cycles to elapsed ticks by taking the
floor of cycles × 1,193,182 / (65,536 × 2,000,000,000). The first advance
from tick 36 to 37 occurs at cycle 109,850,803. The short hiring and
lottery suffix uses the resulting tick. Profiles still supply the tail
caller structure. Individual suffix positions are unmodelled.

After fitting, six new day-309 DOS controls changed Q’s fighters in the
jackpot start to 25, 2,000, 3,500, 5,000, 5,100 and 5,200. The last three
also set R’s cloak to 0.01, emptied mail or repeated the first three
messages, respectively. The first two runs made 454 and 238 helper calls
versus 46 for the others. All use the same internal fleet profile.
The public fingerprint check rejects all six.

Across 24 pairs of clean and observed DOS executions, the six output
files and four logs matched within every pair. The 18 original days
also reproduced the retained DOS files. Go matched 144 output hashes
and all 2,068 helper families and TIMER values. Maximum absolute errors
are now 3,121 cycles at the first port and 420,469 cycles across 1,986
mobile helper positions. The closest observed helper was just 169,687
cycles from rollover. Errors can exceed that margin elsewhere, so this
does not establish safe prediction on arbitrary inputs.

The pinned DOSBox Staging observer records DOS TIME (AH=2Ch) with
guest SP and remaining CPU budget. SP 37670 includes startup then port
one. SP 37644 and 37642 distinguish helper families here. The final
score read shares the second depth and is retained separately.
The compressed test fixture pins the canonical JSON containing input
and output hashes, first port position, helper samples and score.
Reproduce with the existing Frida module and a fresh scratch directory.

```sh
python3 scripts/recover_deletion_clock.py "$scratch/deletion-clocks" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_deletion_clock.py "$scratch/deletion_clock.json.gz" --pack "$scratch/deletion-clocks"
go test ./internal/qbmaint -run TestDeletion
```

### Player costs and rollover

The same launch now has 40 player traces. These cover the original 18
days, ten controlled edits to the day-309 jackpot start and twelve edits
to the day-309 award start. The six fleet experiments above remain
separate. The observer collects DOS reads, writes, seeks and TIME calls.
It checks the 50 outer seeks (137-byte records 2–51, SP 37652), then
measures from each read to the next. Slot 51 ends at the first port
TIMER and includes closing overhead. SP 37626 identifies nested reads.
For all 18 overlapping days the tests also compare the complete helper
samples and output hashes to the prior observer.

The fitted startup estimate is 17,202,575 cycles plus 2,849 per incoming
message and 1,316 per retained write. Ordinary empty slots cost about
3,087 cycles, occupied slots about 3,964 plus 700 for an active cloak.
Expiry includes the notice and costs about 290,600. Varying S alone
produced 3,087 cycles empty, 4,664 live or recently dead, and 289,957
at expiry. Slot 2 has an 84-cycle entry adjustment. These are guest
budget estimates including DOS service effects, not instruction counts.

Deletion rereads the player before each of the planet and sector passes.
The model splits the rest into four intervals. The last sector read
starts the mail interval and the last reference includes returning to
the outer scan. The extra write costs come from controlled differences.

| Interval | Baseline cycles | Changed input and observed effect |
| --- | ---: | --- |
| 100 planets | 325,245 | Assigning the Wanderer to S added 1,261 |
| Sector scan to last of 3,000 | 9,293,000 | First matching garrison added 1,272 locally, each adjacent match 1,104 |
| Last sector through radio cleanup | 10,160 | About 2,940 per retained message plus 780 for a matching participant |
| 50 player references and return | 174,155 | Changing R’s killer to S added 1,090 |

Six garrisons belonging to R triggered no ownership writes when S was
deleted. One matching sector or planet caused a write but no net shift
at the next outer read. Six sectors plus the planet shifted it 6,200
cycles. Thirteen sectors and the killer reference shifted it 13,490.
Individual costs do not always add exactly. Across the 40 scans the
largest absolute errors were 2,262 cycles for a slot and 1,983 at port
one. The ten jackpot edits qualify scan timing and write counts only.

For pursuit, the original first route budget included a 27,000-cycle adjustment
for accumulated error on the original award route. The extended mail
cases append copies of message D without changing its participants.
Initial sweeps used 10, 20, 30, 40 and 50 copies. After calibration,
21 through 27 tested the transition. At 24 copies, call 94 reached DOS
TIME at cycle 109,849,608, just 1,195 cycles before the first integer
cycle of tick 37. Call 95 landed after rollover. The linear estimate
returned 1.97 there and was also early at call 94 for 25, 26 and 27
copies and call 90 for 40 copies. All five were retries. The correction
below brings all 4,056 readings into agreement with DOS and preserves
the 72 output hashes. All 22 experimental starts remain outside the
public allowlist.

Reproduce paired clean and instrumented runs with the pinned host.
Packing checks the canonical JSON digest. Use a new output directory.

```sh
python3 scripts/recover_player_cost.py "$scratch/players" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_player_cost.py "$scratch/player_cost.json.gz" --pack "$scratch/players"
go test -count=1 ./internal/qbmaint -run TestDeletionClockDOS
```

### Pursuit rollover

This section records the earlier calibration and its regression controls.
[Award service work](#award-service-work) supersedes the interpolation
and flat retry charge. The isolated write-burst comparison remains a test.

For the November 5 day-309 award route at 00:00:02, 2,000,000 cycles/ms
and 60 mount bytes, the last fatal encounter prints a report before
candidate search resumes. A linear cost misses changes in the remaining
CPU slice. In particular, the first character lands at cycle 102,234,068
for 21 through 23 extra copies of D despite different player scan costs.

**Calibration.** Reuse the original launch and twelve extended mail
traces. Complete the sweep from zero through 50 with 38 more paired
DOS runs. For each extra retained D the model charges 2,849 + 1,316 +
2,940 cycles. Subtract the unextended route estimate (102,335,072)
from the simulated budget after travel. Map that extra work to the first
one-byte write after the last ship report file close (AH=40h, SP 37598).
The capture script recursively splits the line at the largest absolute
entry error until each segment fits within one ordinary character
(6,054 cycles). This gives 26 anchors from write positions alone.
Outside the measured interval the original aggregate estimate remains.
The origin of the earlier plateaus still needs instruction-level study.

**Report and retries.** Advance the text-mode draw deadline from cycle
102,281,644 at about 63,555 cycles per line. For 41 transitions consume
the smaller of 5,991 cycles and the remaining slice, then add 63.
The final transition takes at most 6,169 cycles and ends no later than
71 cycles past the deadline. From the terminator allow 7,664 cycles
to the 86-byte message append and 27,879 more for dispatch. Consecutive
post-report candidate retries use a fitted 22,100 cycles. Other paths
keep their previous charge. Go selects ticks from elapsed cycles without
reading a clock schedule or the DOS output.

**Checks.** Six additional DOS pairs change both sender and body at
23, 24, 25, 26, 27 and 40 copies. They test content independence at
known workloads and are excluded from the fit. Clean and instrumented
runs must agree on all six files and four logs. The pinned projection
keeps input and output hashes, write positions, remaining slices,
message position and helper samples. From the measured first write,
the isolated report model matches all 2,451 write positions within
one cycle. From the input files alone, maximum entry error is 5,686
cycles and maximum mobile helper error is 78,549 cycles. All 19,266
helper families and TIMER values and all 342 output hashes agree.
The closest sample, call 88 at 43 extra copies, was just 1,147 cycles
before tick 37. The larger position errors elsewhere preclude a general
accuracy guarantee. Only the unmodified start is publicly admitted.

```sh
python3 scripts/recover_pursuit_rollover.py "$scratch/rollover" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_pursuit_rollover.py "$scratch/pursuit_rollover.json.gz" --pack "$scratch/rollover"
go test -count=1 ./internal/qbmaint -run 'TestDeletionClock|TestPursuitRollover|TestAwardReport'
```

### Award service work

**Scope.** The November 5 award replay now derives report entry and
each retry interval from work between DOS services. This removes the
26-point entry curve and the 22,100-cycle charge for this route.
The normal-core counts still come from native execution. Two fixed
boundaries remain at 2,000,000 cycles/ms and 60 mount bytes, the first
startup TIMER at 15,735,898 and the pending loader callback at 21,560,361.
Other deletion profiles retain their existing timing models.

**Acquisition.** Reuse the day-309 inputs from the rollover sweep.
Repeat eight controls with the pinned DOSBox Staging observer. Require
identical files and logs between clean and observed runs, then compare
the six hashes and 331 mobile samples against the retained control.
For each DOS service record AH, actual returned bytes, stack site,
outer normal-core cycles including nested execution, and the core offset
of any four external VGA cursor writes. The observer excludes external
I/O from core work. The 12-byte little-endian rows in `pursuit_work.gz`
contain no service positions, tick values or measured I/O delays.
The test archive holds the six additional paths and a digest of every
run's sequence of absolute DOS positions as little-endian uint32 values.

**Accounting.** Advance the existing PIC queue through text-mode lines,
frame changes, PIT and loader events. A read charges at most 1,953 cycles
for port 33, limited by the available slice. Each transferred byte costs
four cycles up to the end of the millisecond. At the cursor offset,
charge four writes of 1,465 cycles each, clipped together to that slice.
Add the remaining core work. The last close followed by a one-byte
write at SP 37598 marks report entry. A candidate retry runs from
one mobile TIME service through a seek and a 137-byte read to the next
TIME service. Its cost varies with the execution path and available
I/O budget. The seven hiring and lottery tail samples still use the
final mobile tick.

**Two different checks.** With each run's own work, all 338,452 DOS
positions agree exactly, including 2,304 candidate intervals across
0, 10, 11, 24, 37, 39, 43 and 50 extra messages. These are reconstructions
from observed core work. To predict the full sweep, Go uses only the
zero and 50-copy paths. Repeat the mail-retention quartet and ownership
cleanup pair for each extra message, keeping the final loop exits
separate. Use the nearer endpoint's port and economy work and the
original mobile path. The other six paths never enter prediction.
The 57 cases include the two source cases and six sender/body variants.
They were already observed before this work.

In the original shared-path baseline, all 57 report entries agree within one cycle. Of 16,416 retry intervals,
8,971 are exact and 16,133 agree within one cycle. The largest interval
error is 1,933 cycles and the largest mobile position error is 13,171.
All 19,266 clock readings and 342 output hashes agree. Decoder restarts
and interrupt service remain in their original core intervals when work
is reused. Predicting those paths independently and validating other
routes and launch rates remain open. Public admission stays unchanged.

Use empty scratch directories for the raw captures and packed output.

```sh
mkdir -p "$scratch/packed"
python3 scripts/recover_pursuit_work.py "$scratch/work" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_pursuit_work.py "$scratch/work" --pack "$scratch/packed"
go test -count=1 ./internal/qbmaint -run 'TestAward|TestPursuitRollover|TestDeletionClock'
```

### Candidate execution and interrupts

The November 5 day-309 forecast now replaces the candidate work in the
shared mobile path. The scope remains 2,000,000 cycles/ms, a 60-byte
mount and the award fleet at ticks 36 and 37. The baseline above is
retained for comparison.

**Guest work.** Defer advancing TIME at caller 3284h until the draw
selects a sector. Use the post-draw 24-bit state to count normalization
shifts (five dispatches per leading zero with a byte shortcut), the
3000 multiplier's low product, rounding and alignment for adding one
and then 51. The later TIMER path adds 38 dispatches. Seek through
read entry takes 27 dispatches plus 136 extra REP iterations.

Groups 1–7 already have targets. After the death, groups 8–19 exhaust
25 attempts each. Count the scan of players 2–51 on a private copy of
the RNG. Each slot contributes 332 instructions plus index width,
carry and draw-dependent work. Account for cold entry, the two cloak
comparisons at slots 3 and 44 (including a matching high word), and
the attempt limit. The terminal paths use route-specific dispatch
counts for travel and overrides. The last TIME closes the observation
before its seek. This gives seven preferred paths, 288 retries and
11 transitions to travel per run. Fixed dispatch counts describe this
route only.

**Scheduling.** Remove the original mobile decoder overhead before
moving work. In `mobile_exits.gz` the low six bits count failed grant
decrements, bit six marks one before the cursor writes and bit seven
marks IRQ0 (vector 8 nesting 1Ch, 1,480 cycles). Only the zero-copy
mask enters prediction. Advance the PIC queue through foreground work
on each side of cursor I/O, scheduling the interrupt and decoder exits
where the new grants expire. A clipped cursor write leaves a one-cycle
failed check only while the millisecond still has budget.

**DOS checks.** Eight paired clean and instrumented runs reuse the
inputs above. Three more pairs sample instruction dispatch and REP
counts in 52 service intervals. Acquisition requires identical files
and logs. Packing checks the original service work and position digests,
helper observations and six output hashes. The test projection retains
sector numbers from DOS seek offsets, decoder masks and dispatch summaries.
All 2,448 sectors and 7,344 foreground costs agree. With each control's
other measured work, replacing the triples and rescheduling the mobile
span reproduces all 338,452 service positions across the eight runs.

In the candidate-only baseline across 57 cases, all report entries,
19,266 helper readings and 342 output hashes agree. Of 16,416 retry
intervals, 16,319 are exact and 20 more differ by one cycle. The worst
interval error is 1,933 cycles and the largest mobile position error is
9,388 cycles. The remaining 77 larger interval differences are open.
Setup, economy and other mobile paths still reuse observed work. The two
launch boundaries and the final-tick assumption for the seven hiring
and lottery samples remain. No new public starts are admitted.

Use fresh scratch directories and the same pinned observer as above.

```sh
mkdir -p "$scratch/packed"
python3 scripts/recover_candidate_paths.py "$scratch/candidates" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_candidate_paths.py "$scratch/candidates" --pack "$scratch/packed"
go test -count=1 ./internal/qbmaint -run 'TestAward|TestCandidate|TestPursuitRollover|TestDeletionClock'
```

### Award launch and retries

This supersedes the two fixed launch positions and the 97 retry
differences above for the November 5 day-309 award route at 2,000,000
cycles/ms and a 60-byte mount.

**Boot.** Reuse the November shell cursor groups, command costs, EXEC
and two short reads. The shell starts at 11,560,349. The callback
queued 13 cycles later has a five-millisecond delay. Rolling the
binary64 deadline forward and truncating gives 21,560,361. At DOS
call 23 (15,150,816) the loader reads 65,024 bytes. At call 24
(15,412,896) only 5,144 of 6,224 requested bytes remain. Charge
rate/1024 plus four cycles per returned byte, clipped to the remaining
millisecond, then 31 and 23 dispatches respectively. Both reads fit
this time. Seek starts at 15,435,448. The existing loader and video
paths reach the first application TIMER at 15,735,898. The public
November boot estimator retains its original rate limits.

The November 6 control at 10,858 cycles/ms and 36 mount bytes reaches
call 23 exactly at 86,864 with no grant left. DOS enters call 24 at
86,895 and seeks at 97,745. The earlier whole-tick formula predicted
108,603. Both fixtures check the modeled second read directly.

**Two causes of retry drift.** The eight mobile appends start with
four retained records plus the extra copies. Each EOF seek uses the
bit width of 86 times the current record count. The next seek includes
the same division normalization as retention, two dispatches per bit
of the next ordinal and 135 extra dispatches on the first append.
These small differences move the first retry scan relative to I/O
clipping. Later, group 10's final candidate can land on tick 36 or
37. Select the corresponding zero- or 50-copy path for the 29 travel
reads, removing the source decoder decrements before rescheduling.
The travel costs themselves are still measured. No per-case retry
corrections or recorded clock schedule enter prediction.

**Checks.** The new launch observer compares clean and observed files
and logs, checks the six retained output hashes, and captures calls
0–122 and the pending queue deadline. The eight existing controls check
the normalized append and travel work. Additional clean/observed runs
with 2, 31 and 46 copies agreed on all 24 append pairs and 87 travel
reads. Those three exploratory traces are local only.

Across the retained 57 cases, all 16,416 retry intervals, report entries
and mobile positions from helper 3 through 331 agree exactly. Six
first helpers are one cycle early (1, 10, 19, 28, 37 and 46 copies).
With two copies, helpers 1 and 2 are 8,060 and 9,388 cycles late.
All 19,266 clock readings and 342 output hashes still agree. Setup and
economy use shared work, and the seven tail samples still assume the
final mobile tick. Gameplay, saves and admission are unchanged.

```sh
python3 scripts/recover_award_boot.py --frida-module "$FRIDA_MODULE" > "$scratch/award_boot.json"
cmp "$scratch/award_boot.json" internal/qbmaint/testdata/award_boot.json
python3 scripts/recover_award_boot.py --boundary --frida-module "$FRIDA_MODULE" > "$scratch/boundary.json"
cmp "$scratch/boundary.json" internal/qbmaint/testdata/loader_boundary.json
go test -count=1 ./internal/qbmaint -run 'TestAward|TestCandidate|TestPursuitRollover|TestNovember|TestLoaderBoundary'
```

### Award heap and travel

This replaces the travel path selection and resolves the eight early
differences in the preceding day-309 forecast. It uses the same November
5 award world, 60-byte mount and 2,000,000 cycles/ms.

**Port heap and final cursor.** The two-copy case diverged during the
port scan. Temporary string allocations wrap through seven usable
spans. Each extra retained message adds three six-byte blocks to the
third span and shifts the later live strings by 18 bytes. Run the same
allocation walk as the November Base with the award layout and charge
the change from the zero-copy layout at DATE, TIMER and the preceding
read. This moves expensive coalescing work between DOS calls, changing
the time available for disk I/O. The shared zero-copy service path
still supplies the other work. Individual intermediate port service
positions are not established as exact.

The last cursor update before mobile entry can exhaust its grant.
Rescheduling the write also charges the failed decoder decrement in
the six cases that were one cycle early. Direct replay of a run's own
work continues to use its recorded charge.

**Travel.** Each sector visit contains two seek/read pairs. Each seek
costs 27 dispatches and 136 additional REP iterations. The read paths
include adding 51 to the sector, conversion to a physical record number,
and comparisons of positive SINGLEs. Matching high words require another
comparison. The second read normally scans 50 slots using a private
copy of the RNG. The first seven groups intercept player 2 on the first
draw at 712. The model includes cold entry, single-fighter and sector
1 comparisons, and route-specific exit work. Fixed branch costs were
inferred for this fleet. The formulas do not read stored travel costs.

The original travel forecast replaced 1,828 foreground costs for 457 visits in groups
1–18 before applying the scheduler. The test clears those costs before
regenerating them and compares every service against eight normalized
DOS paths. Group 19 travels after helper 331. Its 25 visits and 100
costs are checked separately up to the leader encounter. The following milestone extends that boundary.

**Controls.** Clean and observed DOS runs with 0, 1, 2 and 50 extra
messages must agree on files and logs. Verify the retained output
hashes, mobile clocks and both original endpoint programs. Compare
12,000 heap cursor positions (DATE, TIMER and seek at 1,000 ports in
four worlds), the last cursor work, both sector seeks on all 19 routes
and the final group's decoder-adjusted costs. Across all 57 retained
cases, every mobile position (18,867), retry interval (16,416), report
entry (57), clock reading (19,266) and output hash (342) matches.
These controls do not extend the public allowlist.

Use a new output file with the pinned observer.

```sh
python3 scripts/recover_award_travel.py --frida-module "$FRIDA_MODULE" "$scratch/travel.gz"
cmp "$scratch/travel.gz" internal/qbmaint/testdata/award_travel.json.gz
go test -count=1 ./internal/qbmaint -run 'TestAward|TestCandidate|TestPursuitRollover|TestNovember'
```

### Award search, combat and lottery

For the November 5 day-309 deletion award at 2,000,000 cycles/ms and
60 mount bytes, the forecast now advances through helper 338. No
helper positions or BIOS ticks from the reference traces are inputs.

* Count each FIFO expansion as it happens. The fixed 531 dispatches
  exclude the head increment, six warp conversions and visits, and
  extra word comparisons. A vacant slot costs 68. A nonzero slot pays
  for integer normalization and either 66 dispatches on a revisit or
  172 plus a tail increment on discovery. Finish the entire row on
  discovery of the target. Count 174 per predecessor and charge the
  first sector address. The initial table load and subsequent clears
  have different fixed entry costs.
* Seven player-2 interceptions at sector 712 have 9, 247, 938, 202,
  587, 11 and 104 rounds. Replay a copy of the post-detection RNG.
  Count both evaluations of the remaining strengths, the below-500
  branch, draw normalization and the appropriate loss increment.
  The word comparison with 500 costs one extra cycle for 501 and
  three for 500. The following milestone derives decimal conversion of the
  seven observed casualty counts.
  Other combat strengths, shields and batch paths remain unqualified.
* Replace the old terminal timestamp with the last candidate triple,
  all 25 final visits and the remaining foreground services. The
  leader arrives at 712 with no selected live ship. Carry the same
  interrupt queue through hiring, three Mercenary moves, selection
  and both award draws. Stop on entry to the last call. The following milestone replaces the measured movement costs.

**Evidence.** Three paired clean and instrumented runs with 0, 2 and 50
extra messages agree on logs and files within each pair. Check each
against the original 338 observations and six hashes. After removing
decoder restarts, the 18,144 service rows from the last retry through
the last lottery call match across layouts. The packed data contains
service identities, byte counts, foreground work and cursor offsets.
Its uncompressed SHA-256 is
`3f95810254cb708e220ba26d1a9bb21157519adc90fdcece1cd794174c7f4270`.

Use a fresh scratch directory with the pinned observer. Omit
`--frida-module` to repack existing raw observations in a directory
without an output file.

```sh
python3 scripts/recover_award_leader.py "$scratch/leader" --frida-module "$FRIDA_MODULE"
cmp "$scratch/leader/award_leader.gz" internal/qbmaint/award_leader.gz
go test -count=1 ./internal/qbmaint -run 'TestAward|TestCandidate|TestPursuitRollover'
```

Check each search and combat service against normalized DOS work
before relying on cumulative positions. Across 57 retained starts
the 18,867 mobile positions and 399 later positions agree exactly.
All seven later calls remain on tick 37. A rollover during hiring or
lottery and other launch rates need new controls.
These results leave playable maintenance and save formats unchanged.

### Casualty formatting and Mercenary movement

The day-309 award forecast now counts decimal conversion from the
integer. The DOS runtime selects a power of ten by binary width.
For the observed DOUBLE path, count six dispatches per remaining
shift, six per subtraction (digit sum plus eleven final borrows)
and three per printed digit. The first use adds 30 binding dispatches.
The movement line also uses a shorter SINGLE path for the origin.
Its high decimal group runs for 1139. The observer counts these loops
directly in seven casualty reports and six movement fields.

The scheduler waits for each target draw before charging its TIME
service. The same FIFO search now serves both fleets. Compute the
announcement, seek/read pairs and destination update from current
force, origin, route, RNG state and cold entry. The final write resumes
the descending scan at physical record origin + 50.

| Origin | Target | Force | Visits | Services |
| ---: | ---: | ---: | ---: | ---: |
| 2368 | 426 | 97337 | 15 | 84 |
| 1139 | 1789 | 1 | 35 | 120 |
| 426 | 1865 | 97337 | 22 | 97 |

The last movement reuses the first deposit. The test clears every
foreground cost and cursor offset for these 301 services, preserves
the DOS call identities and transfer sizes, then compares each rebuilt
row to the retained normalized program. All 57 end-to-end controls
still match at 19,266 helper positions and 342 output hashes. Fixed
entry and string costs remain specific to these paths. The lottery still depends on measured work. Other forces, layouts and clock crossings remain open.

**Live strikes.** Two November 6 day-310 reruns use the original
`hunt2321` and `hunt2559` inputs. Group 20 reaches player 3 after
one and twelve hops respectively. In each case the selected sector
equals the live position. Starting at the final candidate reseed,
one draw plus 50 per candidate scan and 50 per visited sector gives
fighter-entry states `742e68` and `f50da6`. The independent DOS
`5a25` probes, all six output files and repeat controls agree. This
verifies arrival and combat order separately from day-309 timing.
The day-309 target remains dead. No save or playable change.

```sh
python3 scripts/verify_award_format.py --frida-module "$FRIDA_MODULE"
go test -count=1 ./internal/qbmaint -run 'TestAward|TestActiveFollow|TestPursuitRollover'
```

### Award scans and live strike timing

For the November day-309 award, clear all foreground costs and cursor
offsets in services 22657 through 38050 before scheduling. Keep the
function, width and stack of each DOS call. Compare every regenerated
row with the original normalized program on all 57 starts.

| Stage | Services | Work checked |
| --- | ---: | --- |
| Base search | 2,872 | 1,434 sector probes, reread and write |
| Hire | 215 | One fighter at 1139, report and EOF search |
| Desertion | 6,000 | Ascending pass with eager draws for occupied sectors |
| Idle | 6,006 | Descending pass and three activation writes with seeks |
| Movement | 301 | The three routes above |

The ascending passes use the physical record width, carry on increment
and comparison with record 3051. The reverse pass normalizes an extra
bit at powers of two and reads the mutable garrisons. The hire and
desertion draws share the normalized product and rounding paths with
candidate selection, scaled by 2999 and 100 respectively. Fixed block
counts cover the observed cold entries, tax of 10 on 100, 69-byte
announcement before CRLF and final 128-byte text block. These controls
exercise the check for desertion without a defection. They do not
qualify other balances, report sizes or a patrol holding position.

On November 6 at 00:00:02, 2,000,000 cycles/ms and a 60-byte mount,
both hunts share a measured final report write at cycle 112474843.
From there the test traverses the warp graph, advances the event queue,
charges 50 player draws per hop, then follows losses for 500 attackers
against 18 defenders. The roll comparison includes the high-word tie
path at half scale. Entry, settlement and mail overhead are bounded
dispatch counts for this layout.

| World | Hops | First fighter draw | Draws | First mail call | Samples | Services |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| hunt2321 | 1 | 112530007 | 33 | 112566179 | 68 | 8 |
| hunt2559 | 12 | 113249333 | 42 | 113294461 | 86 | 52 |

The observer checks clean DOS output against all six retained files,
then compares files and logs with both instrumented runs. The service
trace must agree with the instruction hook removed. Samples record PC,
cycle and RNG state at the loop test, draw and settlement. Use the pinned
DOSBox Staging host, Frida module and a fresh output path.

```sh
python3 scripts/recover_live_strike.py --frida-module "$FRIDA_MODULE" "$scratch/live_strike.json"
cmp "$scratch/live_strike.json" internal/qbmaint/testdata/live_strike.json
go test -count=1 ./internal/qbmaint -run 'TestAward|TestActiveFollow|TestPursuitRollover'
```

### Strike launch and hiring controls

The private strike replay starts at the November launch with a 60-byte
mount and 2,000,000 cycles/ms. Move player 3 to sector 2322 for the
separate foreground observation. Store DOS call identity, returned byte
count, stack, core work and cursor offset. Core work includes the
observed interrupts and decoder restarts. Neither strike supplies a
starting position. The scheduler computes the first TIMER, loader
deadline, transfer debits and cursor waits, then carries the same event
queue into the route search.

Both sector 2321 and 2559 match hashes covering 22,176 positions each
before the report write. The test checks all 39 helper clocks and reseeds
per run against the active replay and uses the final computed seed for
travel. Cycle 112474843 is now a result. The original instruction and
service observations still check the fights and first mail calls. This
does not predict arbitrary foreground work or other rates.

**November 5 hiring.** Start with the unmodified six-file day-309 award
input at 00:00:02. Change only the balance in record 3053 at offset 89,
or keep 100 credits and place T’s fighters in sector 2999. Go uses
the last mobile tick for the remaining draws. The number of calls follows
placement, movement, mine and lottery decisions. Compare the resulting
helper families and timers against DOS. All 66 calls across these eight
controls land on BIOS tick 37, including the two-draw mine helper.

| Balance | Sector 2999 | Observed result |
| ---: | --- | --- |
| 90 | Empty | Tax 9, no hire |
| 200 | Empty | Tax 20, one group of 2 |
| 900 | Empty | Tax 90, one group of 9 |
| 1,000 | Empty | Tax 100, ten groups of 1 |
| 100 | 1 or 10 | T’s fighters desert and activate in the descending scan |
| 100 | 50 or 100 | T keeps the garrison |

The ten-group run includes a pickup of 4,287,577 fighters from
Mercenary Base and a fatal mine at 712. The printed score is
438,492,290 with rank 1630082.86%. The observed result is consistent
with adding sector points in ascending order in SINGLE precision,
using the accumulator for the percentage and printing eight significant
digits in the nine-digit score field. Six additional controls change
the initial patrol in sector 2368 from 97,337 to 97,338 through 97,343.
These distinguish per-sector rounding from a single conversion of the
total. All 14 controls match all six final file hashes. The six patrol
controls use repeated clean DOS runs. The other eight compare clean
and service-observed runs. Exact cycle positions for these alternative
tails remain unqualified. The original 57 award schedules are separate.

Use fresh filenames with the pinned host and Frida setup above.

```sh
python3 scripts/recover_strike_launch.py --frida-module "$FRIDA_MODULE" "$scratch/strike_launch.gz"
gzip -dc "$scratch/strike_launch.gz" | shasum -a 256
python3 scripts/recover_hiring_controls.py --frida-module "$FRIDA_MODULE" "$scratch/hiring_controls.json"
cmp "$scratch/hiring_controls.json" internal/qbmaint/testdata/hiring_controls.json
go test -count=1 ./internal/qbmaint -run 'TestActiveFollow/hunt|TestStrikeLaunch|TestAwardHiring'
```

The launch digest covers the decompressed work and two position hashes.
Both fixture digests are pinned in the tests. No new public fingerprints
or save fields are added.

### Radio timing holdouts

The November base launch at 14,750 cycles/ms and 60 mount bytes now
validates the two original templates and copies of the first. Only
the four-byte flags may vary between canonical read and unread values.
The model uses the input ordinal to cost each read and the retained
ordinal for the next output operation. The number retained selects the
heap layout. The 55/56-byte mount controls retain their existing limits.

The Go shape test exercises all 504 masks of length three through eight
and checks survivor bytes and the predicted number of calls. Eight
new paired clean and observed DOS runs test exact timing independently
using `001`, `1100`, `00100`, `110011`, `0101010`, `11100001`,
`00000000` and `00000001`. Compare all positions from the first TIMER
through the last port, message costs and refunds, heap sites, radio
bytes and the complete port block. This remains a forecast for the
base world. It does not predict the post-combat clock schedule or
replace measured startup costs.

```sh
python3 scripts/recover_radio_forecast.py "$scratch/masks" --frida-module "$FRIDA_MODULE"
python3 scripts/recover_radio_forecast.py "$scratch/radio_forecast.json.gz" --pack "$scratch/masks"
go test ./internal/qbmaint -run TestNovemberRetention
```

### Day 311 and paired outbreaks

`ReplayCivilChain` takes the same day-310 inputs as `ReplayCivilMaintenance`.
It supplies all six generated files to day 311, with no intervening edits.
All continuations start at 00:00:02 on November 7, 2026 with 2,000,000
cycles. They inherit different group locations, planets and stock levels.
The helpers therefore reach the next timer tick at different ordinals.
The Mercenary phase continues the existing helper counters. For the
second-3 standard-speed predecessor the first family changes on call 42,
during movement. Treating the entire tail as late loses this distinction.

| Day-310 second / cycles | Day-311 outcome | First late call by family |
| --- | --- | --- |
| 2 / 2,000,000 | Q's new planet grows in slot 44, Base survives attacks | 31 / none |
| 3 / 2,000,000 | R's new planet grows in slot 47, Mercenaries attack Xannor | 42 / none |
| 4 / 2,000,000 | Base civil war repeats, a mine interrupts routing | 36 / 14 |
| 3 / 400,000 | Base civil war repeats, slot 64 and Wanderer face attacks | 35 / none |
| 3 / 200,000 | Base civil war repeats, neutral production faces attacks | 41 / none |
| 3 / 100,000 | Base civil war repeats, neutral production faces attacks | 41 / no calls |

Both lottery titles enter the physical scan before slot 64 and consume
three event rolls each in their respective runs. The Base stays quiet
on these paths. The other four schedules trigger civil war again.
Day-310 fractional ground enters the next interest and bonus calculation
before flooring. On slot 64, depletion writes a zero with a nonzero
mantissa. Attacking an already empty garrison preserves the existing
zero bytes. The three slower predecessors have independent DOS checks
of production gates, damage draws and round counts on the following day.

The original six continuations retain all files and 287 helper calls. The alternative
population checks six more continuations by file hash. The 12 first
days were already counted. This experiment does not cover day 312.

`ReplayPairedOutbreaks` starts a separate day-310 experiment. Set both
the Base and one other planet to 5,000,000 ground after the same day-309
predecessor. Run at seconds 2, 3 and 4 with 2,000,000 cycles.

- The Wanderer (4052) and Xannoron (4151) each trigger alongside the
  Base at all three times. Xannoron retains its fractional ground when
  receiving its whole regeneration increment. The observed productivity
  tie 142842.25 prints as 142842.3.
- The neutral planet (4115) triggers at seconds 2 and 3. It consumes a
  debit draw even when its bank is empty, stores the raw zero `00 00 80 00`
  and omits the expense line. At second 4 only the Base triggers.
- At second 2 the neutral case changes helper clocks on calls 27 and 9.
  The Wanderer case changes on 25 and 8. Using the latter for both cases
  gives the same final world but misreports two attacking forces. The
  complete reports and both sets of traces are retained.

All nine cases check independent DOS states at the four planetary gates
and every selected damage and debit draw. Four have full archives with
233 helper calls. Five compare all six file hashes. The schedules are
measured inputs. The tests do not establish a general clock predictor.
The playable test injects the observed neutral-case states into a synthetic
three-planet gate sequence, checking draw order and private accounting.
The production scheduler and version-35 save layout are unchanged.

Reacquisition uses the same pinned tooling as the preceding controls.
Each script checks fresh clean outputs before retaining separate probes.

```sh
go test -count=1 ./internal/qbmaint ./internal/game -run 'ActiveCivilChain|ActivePairedOutbreaks|CivilWarPair'
scratch=$(mktemp -d)
python3 scripts/recover_active_civil_next.py "$scratch/next"
python3 scripts/recover_active_outbreaks.py "$scratch/pairs"
for capture in "$scratch"/next/* "$scratch"/pairs/*; do
  cmp "$capture" "internal/qbmaint/testdata/$(basename "$capture")" || exit 1
done
```

### Mixed outbreaks, pursuit and occupation

Twelve additional runs check 72 output files, 578 helper calls and 24
exhaustion probes. Each start requires an admitted six-file fingerprint.
The dates are November 6 and 7, 2026 at 2,000,000 cycles. All launches
use 00:00:02 except the two mixed starts below. The measured clock changes
are specific to these profiles, including a change during the Mercenary
and lottery phase in the sparse 2321 case.

`ReplayOutbreakChain` feeds the six computed day-310 files into day 311.
The three Wanderer/Base starts reuse the paired archives at seconds 2, 3
and 4. Both planets experience civil war again on day 311 in all three.
The two additional starts each cover both days.

| Start | Day 310 in scan order | Day 311 |
| --- | --- | --- |
| pc, second 3, Xannoron ground set to 5,000,000 | Base plague then Xannoron civil war costing 843,139 | No new outbreak |
| cp, second 4, crowded Base and three Xannoron rates of 330,000 | Base civil war costing 21,466,556 then Xannoron plague | Base civil war again |

In cp, the later plague report repeats the civil-war expense. There is
only one debit draw at 18cc and the resulting balance confirms one charge.
The replay preserves the repeated text. Playable reporting stays private.

In sector 2559 a single Mercenary takes 2,253 whole fighters from fractional
stock, leaving 2,254 in the garrison through day 311. Planet production
resumes the next day. In the second-2 paired continuation one Mercenary
takes 218,586 fighters on Wanderer, leaving 218,587 in sector 554. Both
reports announce capture, yet the planet owner at offset 73 stays zero.
A garrison and a change of title must be tested separately.

`ReplayLeaderPursuit` covers five day-310 variants of the m2364 survivor.
The leader scores 9,770,600. With the original groups the leader survives
in 2321 and dies in 854 during an ordinary encounter. With all group slots
filled, group 20 starts in 2315 with 500 fighters. Protected sector 7
causes a fallback to 1223. The exposed leader dies in 2321 or 2559.
Independent stops at 25a0 and 260e check target selection. The first
fighter draw at 5a25 occurs 101 or 651 draws after the last candidate
reseed for the one-hop and twelve-hop pursuits respectively. The Go
model accounts for these states by completing 50 checks per sector,
including the destination, before striking. The probes establish the
states for these paths. The next controls vary score, cloak and fleet occupancy.

The ordinary test uses the retained archives. With the pinned DOS tools,
`--check` compares fresh before and after files, controls and repeats to
the archives and writes independent probes under a new directory. Omit
`--check` to acquire fresh archives there as well.

```sh
go test -count=1 ./internal/qbmaint -run 'ActiveFollow|ActiveCivilChain|ActivePairedOutbreaks'
scratch=$(mktemp -d)
python3 scripts/recover_active_follow.py "$scratch/check" --check
cmp "$scratch/check/follow_checkpoints.json" internal/qbmaint/testdata/follow_checkpoints.json
```

### Day 312 and pursuit limits

`ReplayOutbreakThrough312` starts from the same five inputs and clocks as
`ReplayOutbreakChain` and returns three days. November 8, 2026 uses 00:00:02
and 2,000,000 cycles. Go supplies all six intermediate files. The DOS check
separately starts from each archived November 7 result. The tests require
identical intermediate bytes. The original two-day API is unchanged.

| Start | Day 312 observation | First late helper call by family |
| --- | --- | --- |
| cp | The 2,254 Mercenaries stay in sector 2559. Slot 64 stays neutral and stock reaches 1,522.982666. R's new slot 36 in sector 2033 enters the production scan. | 31 / 3 |
| pc | No new outbreak. The Base and Xannoron survive. | 41 / none |
| pair2 | The Wanderer moves to 2773. The 218,587 Mercenaries leave 554 and finish in 411. | 39 / none |
| pair3 | Two Xannor attack the Wanderer and are destroyed. | 41 / none |
| pair4 | One Mercenary attacks 345 Xannor and loses. | 41 / none |

In all three paired chains only the Wanderer has another civil war.
Neither occupation transfers the planet title through day 312. The test
checks the planetary RNG gates in scan order and independently counts
damage and debit calls. The treasury falls from 73 to 66 after seven
credits of tax. The original single-Base population series ends on day 311.

#### Leader controls

`ReplayLeaderPursuit` admits twelve more six-file fingerprints derived from
`hunt2321` at 00:00:02 on November 6. Each changes one stored score, one
cloak field or the fleet configuration. The original start has 20 occupied
slots, score 9,770,600 and cloak 0.20. Score changes are diagnostic edits
to the stored value used before the day's scoring pass.

| Variation | Second targeting draw at 260e | Fighter-loop calls at 5a25 |
| --- | ---: | ---: |
| Score 2,499,999 | 0 | 0 |
| Score 2,500,000 or 2,500,001 | 1 | 33 |
| Cloak 0.66, 0.89 or 0.8956670165061951 | 1 | 33 |
| Cloak 0.8956670761108398, 0.90, 1.00 or diagnostic 1.50 | 0 | 0 |
| Slot 20 cleared together with its force | 1 | 35 |
| Slots 19 and 20 cleared together with their forces | 1 | 39 |

The last visible and first hidden starting values are adjacent SINGLEs.
The first roll from the observed state at 25a0 is 0.5156670212745667.
Applying daily wear of 0.05 and then comparing the roll against remaining
cloak minus 0.33 reproduces the split. The sampled thresholds straddle
the roll. Exact equality remains open. The next controls vary the state and ties.
The score result is specific to these settings.

With a successful pursuit, R dies in 2321. With fallback, R survives and
group 20 hits mines in 712. The helper at 7312 yields 135 losses from 500,
leaving 365 fighters and one mine after the group's mine placement.
The newspaper records the loss and the faction ledger charges 135.
Starting with 18 or 19 occupied slots exercises allocation before pursuit.
The end strengths in 2321 are 1,431 and 2,406 respectively.

The 17 runs add 102 file comparisons, 772 helper calls and 34 exhaustion
checks. Pinned archives include clean runs, repeats and per-call probes.
The following check repeats clean runs and independent RNG probes. Omit
`--check` with a new output path to reacquire the full helper archives.

```sh
go test -count=1 ./internal/qbmaint -run 'ActiveFollow|ActivePursuitLimits'
scratch=$(mktemp -d)
python3 scripts/recover_active_limits.py "$scratch/check" --check
cmp "$scratch/check/limits_checkpoints.json" internal/qbmaint/testdata/limits_checkpoints.json
```

### Leader selection and launch clocks

`ReplayLeaderPursuitAt(before, second)` accepts measured combinations of
six-file inputs and launch second on November 6, 2026 at 2,000,000 cycles.
`ReplayLeaderPursuit` still selects second 2. The 16 additional runs check
96 outputs, 662 helper calls and 32 helper exhaustion probes. Nine starting
worlds are new. The other inputs reuse the unedited full fleet and two
previous score controls.

#### Selecting a player

The second-2 variants start from the retained `hunt2321` world. Q is
reactivated with 18 fighters and R's starting cloak. The alternate S
controls instead copy R into record 4 and change its name, location and
score. This diagnostic clone retains R's team field without a roster edit.

| Controlled change | Result |
| --- | --- |
| Q and R tied at 9,770,600 in 2559 and 2321 | Group 20 kills Q in 2559 |
| Swap sectors, keeping the tie | Group 20 kills Q in 2321 |
| Both in 2321 | Only Q dies in the targeted encounter |
| Increase Q's score by one | Q remains the target |
| R and S tied, then S ahead by one | R dies on the tie. S dies when ahead |
| Start Q at cloak 1.0 on the Q/R tie | Both survive. Group 20 falls back to 712 |
| Start R at cloak 1.0 instead | Q dies in 2559 |

The Go scan keeps the first named record with the maximum positive score
and carries its identity through detection and combat. These observations
support record order for the tested players. A selected ship must still be
present at arrival. Arbitrary roster histories remain outside this replay.

#### Separating detection from combat

The original second-2 control and two further launch clocks give distinct
states before 25a0. In each case, the stored scores 2,499,999 and 2,500,000
give zero and one hits at 260e respectively with a starting cloak of 0.20.

| Launch second | Pre-detection state | Draw, rounded | Below-threshold group 20 destination | At threshold | First late call below / at |
| --- | ---: | ---: | ---: | ---: | --- |
| 2 | 12308822 | 0.51567 | 712 | 2321 | 39 / 38 |
| 3 | 6641750 | 0.38839 | 1096 | 2321 | 41 / 40 |
| 4 | 6434902 | 0.80038 | 1981 | 2321 | 33 / 32 |

At 9,770,600 with starting cloak 0.875, second 3 misses and second 4
detects. At second 4, ordinary combat kills R even in the below-threshold
control. Both runs record 37 fighter-loop draws at 5a25. Only the targeted
run reaches 260e. Inferring pursuit from a death alone would misclassify
this control. The schedules encode measured helper transitions. They do
not predict those transitions from an arbitrary world's workload.

Playable maintenance and replay now use `qbplayer.PursuitDetected` with
their existing float64 and SINGLE arithmetic respectively. The playable
test feeds the three observed draws to the existing lowest-ID tie rule and
checks fallback. Playable routing still uses current positions and its own
random stream. The second DOS targeting draw, full record replay and DOS
clock schedules stay outside playable maintenance. Save version 35 is unchanged.

The ordinary tests pin the archives and independent stops. With the same
pinned DOS tools, repeat clean controls and stop probes as follows. Omit
`--check` on a new directory to reproduce the full helper logs.

```sh
go test -count=1 ./internal/qbmaint ./internal/game -run 'ActiveLeaders|XannorLeaderControls'
scratch=$(mktemp -d)
python3 scripts/recover_active_leaders.py "$scratch/check" --check
cmp "$scratch/check/leaders_checkpoints.json" internal/qbmaint/testdata/leaders_checkpoints.json
```

### Position selection and earlier deaths

The fourth measured clock adds one six-file run on the existing `tie2`
world. Launch at 00:00:06 on November 6, 2026 with 2,000,000 cycles.
The first timer family advances from 5.98 to 6.04 on call 38 of 40.
The second family has no calls. Both exhaustion checks pass. Four existing
world and clock pairs supply the other comparisons without increasing the
run count.

#### Live and cached positions

The [previous analysis](../yt-xannor-revenge/RECOVERY.md#top-player-final-overrides-and-special-group-20)
identified the strict comparison at 261b. The second targeting draw at
260e runs after detection. In the unmodified tied world Q's live value
at 7b84 and cached value at 18fc both hold sector 2559. R's neighboring
entry at 1900 holds 2321.

For a diagnostic only, a disposable copy changes the displacement in
`ADD SI,18f4` at 262e to 18f8. The load now reads R's entry if the cached
branch runs. A stop at 2640 records the chosen position before validation.
The normal and redirected probes agree on the post-draw RNG state.
The clean six-file comparisons use the original executable exclusively.

| Launch second | Second draw | Normal selection | Redirected selection |
| --- | ---: | ---: | ---: |
| 2 | 0.5502090454101562 | 2559 | 2321 |
| 6 | 0.24277496337890625 | 2559 | 2559 |

This isolates the two sides of the comparison. The exact .25 tie is a Go
regression against the recovered branch instruction. Neither launch draws
exactly .25. No concurrent player movement was induced or observed.
The replay uses the same starting sector for both sources. Playable
maintenance keeps its locked position and existing random stream.

#### What survives an earlier kill

Independent stops sample the group number at 7b8c, retained ID at 7b88,
destination at 7b84 and the selected player's cache. Counters distinguish
entry to the group-20 path at 3cde from fighter-loop draws at 5a25.

* At second 3, group 20 enters the targeted path with R still in 2321.
  The first fighter draw has the same RNG state as the arrival stop.
* At second 4, group 10 loses to R in 2321 and group 11 kills R.
  Group 20 does not fight. By group 20's
  arrival, record 3 and destination 2321 remain selected, while the
  cached sector holds raw zero `00 00 80 00`. There is no further fight.
* Below threshold at second 4, group 10 also starts combat. Both cases
  use 37 fighter draws, but the below-threshold run never reaches 3cde.

The script checks two clean runs before each set of disposable stops.
It pins the DOS tools and reuses the four earlier archives. To repeat
all five comparisons including a fresh second-6 helper archive, run

```sh
go test -count=1 ./internal/qbmaint -run 'ActivePositions|ActiveLeaders'
scratch=$(mktemp -d)
python3 scripts/recover_active_positions.py "$scratch/positions"
for f in positions_checkpoints.json positions_tie6.json.gz; do
  cmp "$scratch/positions/$f" "internal/qbmaint/testdata/$f" || exit 1
done
```

Use `--check` with a fresh directory to repeat the controls and stops
while reusing the second-6 helper archive.
