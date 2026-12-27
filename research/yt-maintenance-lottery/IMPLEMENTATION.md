# Bounded super-planet awards and safe inactive-player retirement

Save version 18 implements this milestone using the existing locked, atomic daily
maintenance transaction. The [original-DOS recovery](RECOVERY.md) remains the
research reference; the policies below intentionally avoid its stale-slot,
orphan-owner, duplicate-alias and same-day defects.

## Daily award

After Mercenary and Xannor actions, one random gate enters at `draw>=.5`.
Selection then takes one sorted living-player candidate, one ordinary planet
slot 2–98, and one sorted non-Union sector. There are no retries on an occupied
slot, occupied sector, HQ, defense or minefield. The lottery excludes slots 99/100
to leave room for faction restoration; existing player-created or legacy planets
in those slots are preserved. A full world or no living players completes promptly.

New planets receive a bounded alias-derived name (at most 41 ASCII characters),
current UTC production timestamp, three `draw * draw * 3000` production rates,
1–100 ground and 0–999,999 whole credits. All cargo/weapon stocks start at 0.
No prior record or same-day production is inherited. These use the modern
random source and integer credit rules, not exact BASIC RNG/MBF parity.

The owner, planet/sector link, unread private system radio and public winner
snapshot save together. Only the private message contains the sector. Existing
MESSAGES/INBOX and login delivery handle the notification in both interfaces;
the newspaper displays the public winner. System radio has a distinct stored
kind and sender 0; ordinary callers cannot send from that identity. A full 4096
message archive or exhausted message/news sequence prevents the award rather
than creating an unannounced planet or discarding existing private history.

## Retirement and returning identities

Before economic/NPC phases, a dead account qualifies when **both** its death date
and its most recent authenticated login date are at least 14 UTC calendar days
old. The cutoff is inclusive. Living players, recently killed ships and recently
active identities remain. A separate LastActivity date records successful
compact/classic logins without changing established alias-selection behavior;
legacy LastLogin also counts, and missing activity falls back to world creation.
The default has no daily cloak decay or expiry-dependent retirement exemption.

Retirement releases remaining port titles and treasuries, releases planetary
ownership/ground, removes attributed mine layers and residual defenses, removes
team membership with the established vacant-captain succession rule, revokes
landing access and clears a matching revenge target. Other mine layers retain
order and quantities. Ship assets/turns/score become zero. Released planets retain
banks and stock; subsequent production can regrow neutral ground that same day.
The public journal records an alias-only retirement notice. Retirement defers if
its public event cannot be prepared because journal metadata is exhausted.

Player identity, numeric ID, death attribution and private radio/battle snapshots
remain in an inactive record. IDs are **never reused**, including aliases that
match other historical callers. Retired accounts disappear from rankings and
recipient searches. Existing sender/recipient and killer references therefore
remain valid and cannot become another user's history. There are 50 non-retired
player slots, with a finite 256-identity lifetime archive; registration refuses
at archive capacity rather than reassigning an ID. This is an explicit prototype
limit, not an unbounded account archive or an administrative purge facility.

The same authenticated identity can return when an active slot is available.
It receives a new ship generation and 500 turns, keeps its own history and ID,
and gets a retirement notice. Released estates are not restored. Old bound
sessions remain invalid. Another identity receives a new monotonically assigned
ID; full active capacity also blocks reactivation without partial changes.

## Persistence and compatibility

Version 17 and earlier supported saves upgrade in memory without fabricating past
activity, retirements or award events. A read alone does not rewrite the file;
the next successful update persists 18. Legacy headers carrying version 18
activity/retirement/system-message/news fields or expanded identity bounds are
rejected. Existing assets and histories are preserved by migration; normal
subsequent maintenance can retire qualifying accounts. Stop the door and back up
its data before updating all nodes. Older binaries cannot read version 18.

Same-day/rollback maintenance still consumes no draws and makes no changes.
The existing store lock, validation, atomic replacement and explicit committed
DurabilityError apply to the whole operation. Failed callbacks/validation write
nothing; a successful rename with failed directory sync is already committed
and must not be replayed as a resource-spending retry.

## Validation

- Focused game tests cover the inclusive gate/cutoff, current living eligibility,
  fresh initialization, private location, occupied/reserved/hazardous/full
  placement, exhausted metadata, whole-credit bounds, identity/active limits,
  private history, team cleanup, reactivation and strict migration fields.
- 32 seeded worlds each run32 award attempts and validate planet/link/message
  conservation and protected/reserved bounds after every attempt.
- Store tests cover rollback, invalid-save rejection, concurrent daily calls,
  stale sessions, committed durability/replay, retained private participants and
  read-only version 17 migration. Existing version 12/13 fixture builders explicitly
  omit fields absent from those formats.
- The real terminal smoke exercises actual CLI retirement, persisted award
  notification/acknowledgement, public/private separation and same-identity
  return in compact and classic modes. Its award is a saved fixture; deterministic
  game/store tests exercise actual creation. Existing affected radio, newspaper,
  faction, mines, missiles, salvage, spies and team smokes use the current schema.
- Full race-enabled Go suite and vet, the research verifier/eleven corruption
  controls, all 4682 original archive hashes and Linux/Windows cross-builds pass.

Native/live BBS acceptance and native Windows durability remain separate.
Remaining maintenance events (including plague/civil-war parity), HQ credit
rewards, other equipment and exact DOS RNG/rounding require later milestones.

## Player maintenance in the current source build

`qbmaint.ReplayPlayerRecords` admits the original world fingerprint and
declared day of each of 41 DOS controls. It predicts all 50 raw player
records per run. The same starting bytes occur on days 298 and 299.
The model preserves stale alias bytes, distinguishes expiry from deletion,
clears membership and auxiliary fields, rewrites deleted killer attribution,
and adds physical defense points after slot scoring. This order explains
the unnamed slot with 12,299 points (−1 plus 123 fighters × 100).
The two measured cloak expiry zeros and the deletion auxiliary zero retain
their distinct source mantissas. No general FAC residue rule is inferred.

`ReplayPlayerCleanup` also authenticates the original name and radio inputs
for the 24 cleanup cases. It compresses previously read messages before
marking records involving deleted identities, filters duplicate login aliases
and appends private expiry notices. Tests compare complete name and radio
files, including next-day compaction. Neither API reconstructs a whole
active-player DOS world. They do not simulate the lottery's later writes,
tax-funded hires, active-player combat or all news and scoreboard files.

```sh
python3 scripts/verify_maintenance_lottery.py
go test ./internal/qbmaint -run TestPlayerMaintenanceControls
go test ./internal/store -run 'DailyCloak|MaintenanceProcessExit'
```

Playable worlds can opt into the same SINGLE cloak subtraction at creation.
Whole-point rounding in the game avoids an artificial loss of purchase capacity.
Daily wear runs before NPC actions. The game keeps the existing identity,
retirement and award safeguards. A dead playable ship already has zero
energy. Private notices use the modern radio archive and stable player IDs.
See [host checks](../../docs/MAINTENANCE_ACCEPTANCE.md).

## Conditional active-world composition in Go

The earlier cleanup and rank APIs remain available. Two additional research
APIs return selected fields and reports for pinned before worlds. Neither
returns a complete save. Their tests reuse the original compressed DOS files
and side-file bytes. The [independent DOS checks](../yt-maint/ACTIVE_CHAIN.md) retain new observations separately.

### Ship arrival

`ReplayShipRoute` applies player cleanup, intercepts in ascending record order
along group 2's route from 100 through 101 to HQ 1114, then calculates scores.
The ordinary arrival test admits equality per the later
[BRUN flags analysis](../yt-xannor-revenge/RECOVERY.md). Combat preserves the
fighter/shield tie distinction, the 500/5000 thresholds, exponent-zero
residues and the stale saved shield field on death. The diagnostic negative
killer marker can cause death mail even on a surviving record.

The two estate examples exercise clearing a port's title and treasury,
removing a team member while retaining the captain, and transferring 37
deployed fighters to the Mercenaries. A failed path from 300 to 103 logs an
error and still permits a second activation. The next path crosses HQ and
leaves 68 defenders. The replay rejects other estate continuations.
The isolated captain control has a blank team name. The separate active chain includes two named teams. The score pass rounds SINGLE
components with credits last, consistent with the large-inventory example.
The evidence does not uniquely determine a general evaluation order.

The 32 [ship controls](../yt-xannor-ships/RECOVERY.md) compare all 50 player
records per run, the modeled sector, roster and port fields, the scoreboard,
news and radio bytes. The original inputs were inferred. A separate strong-ship probe now confirms the arrival state. Filtering
24-bit pre-scan states by cloak visibility, the weak ship's three rounds,
the strong and shield-only losses, and the boundary cases left candidates
`460899` and `82e8f6` in the tested search. The HQ control distinguishes
90 versus 95 human fighter losses after the intervening scan. The former
state is also consistent with low byte 68, RANDOMIZE at 0.05 seconds and
51 advances. The estate test uses 0.21 seconds for movement. These are
conditional reproductions using outcomes to constrain timing.

### Lottery and reports

`ReplayPlayerLottery` uses the isolated no-exit HQ profile. The 19 attempted
routes consume allocation, fallback, candidate and player-scan draws.
The final target uses the earlier group-20 fallback. Physical desertion
precedes the gate. Each eligibility failure terminates selection immediately.
Recent dead names can win. Awards leave mines in place, preserve the old
planet date, time, fighters and plasma, and replace the link, production,
bank and ground fields. The test compares complete 137-byte awarded records,
their links, the player block, 19 route diagnostics, deletion and award news,
radio bytes and final scoreboard in 12 controls including six wins.

The low byte and centisecond schedules in `TestPlayerLottery` are hypotheses.
The top target uses a bound of 2,993 plus seven. Fallback targets use 3,000.
The repeated no-exit targets constrain a 56-draw spacing between groups.
The usual low byte 67 and first two midnight TIMER values of 0.05 and 0.10
seconds reproduce the route list. The full-planet case starts at 227.
The bank and rate bytes constrain the selection reseed. The tested midnight
and 08:00 mixes are 0xa929 and 0x8f45. Failed choices cannot establish
an unobserved random draw. No native start-to-finish state trace is claimed.

```sh
python3 scripts/verify_xannor_ships.py
python3 scripts/verify_maintenance_lottery.py
go test ./internal/qbmaint -run 'ShipRoute|PlayerLottery|ActiveAdmission|LotteryRejection|HiringChains'
```

### Whole-world qualification

The initial [active chain](../yt-maint/ACTIVE_CHAIN.md) qualifies five funded
worlds over two days, including captain death, transfer of a personal
deployment and rankings for two named teams. `ReplayLotteryGrowth`
replays the winning record into the next day. The new controls independently
measure the RNG around that economic update and the first helper clocks
at two cycle settings. The [lifecycle controls](../yt-maint/ACTIVE_CHAIN.md#whole-world-lifecycle-controls)
now check the October award and following day across all six files. A
separate November award follows 18 surviving ship encounters. Its following
day grows the award and replenishes 18 mobile groups. Multiple
deployments and victims, revenge and deletion are covered under the documented clocks.
The separate [v7 hiring chain](../yt-maint/REPLAY_CLI.md#five-day-tax-and-hiring-replay-v7)
already has whole-file qualification for its inactive-human profiles.
Playable maintenance retains its current death, privacy and award policies.
