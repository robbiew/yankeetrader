# Recovery evidence

These notes record reverse engineering of Yankee Trader 3.6 and the subsequent
Go implementation milestones. They distinguish observed DOS behavior, static
leads, validated outcomes and deliberate modern policies. Historical reports are
not promises of complete modern parity, and a research-era “next” or
“unimplemented” statement is not the current project backlog.

Start with the [current reconstruction baseline and ordered backlog](RECONSTRUCTION_PLAN.md#current-work),
checked against merged main through PR #153, using current save format **35**.
The twenty-control source generator, safe projection, playable `qb36-v1` recipes,
Genesis/admin reset integration and bounded multi-day acceptance are implemented.
Direct and bounded inline SINGLE arithmetic, SINGLE/DOUBLE INT/FIX and signed16
conversions are also complete within their documented native controls.
[Direct DOUBLE addition](yt-mbf-double-add/RECOVERY.md) and
[direct subtraction](yt-mbf-subtract-double/RECOVERY.md) are qualified by native
controls. [Bounded inline addition](yt-mbf-inline-add-double/RECOVERY.md)
is merged in PR #138; do not repeat it. [Bounded inline subtraction /9e](yt-mbf-inline-subtract-double/RECOVERY.md)
is now qualified separately with synthetic controls. [Direct DOUBLE multiplication](yt-mbf-multiply-double/RECOVERY.md) is now
qualified by its separate native corpus and Go APIs. [Bounded inline /96](yt-mbf-inline-multiply-double/RECOVERY.md) is qualified
separately with synthetic controls. [Direct DOUBLE division](yt-mbf-divide-double/RECOVERY.md) is now qualified,
including distinct early/late underflow residues and both error kinds. [Bounded inline /8e](yt-mbf-inline-divide-double/RECOVERY.md) now qualifies
that separate synthetic entry/frame slice. Direct division PR #144 is merged; the inline PR now targets main. After its merge, audit
remaining runtime/maintenance gaps against implemented APIs and open work.
The [root README](../README.md#playable-feature-overview) describes playable
features and usage; the [sysop guide](../docs/SYSOP.md) covers modern save exports,
backups and restoration. DOS save import/export remains unsupported.

Earlier completed gameplay milestones include [season administration](../README.md#season-administration)
(save 30), [extended newspaper events](yt-newspaper/remaining/RECOVERY.md)
(save 31), and the [direct Xannor fighter-casualty turn bonus](yt-xannor-turn-bonus/RECOVERY.md)
(save 32). Newspaper registration/team/combat coverage is implemented; general
“remaining newspaper events” deferrals in older reports are historical. Private
port-sale notices are implemented as private mail, not public acquisition news.
The [port generation and startup pricing slice](yt-port-generation/RECOVERY.md)
is implemented as an opt-in new-world profile (save 33). The [warp-generation slice](yt-warp-generation/RECOVERY.md) adds independently
opt-in DOS map rules (save 34), including repaired connectivity and Earth shortcuts.
The [RNG seeding follow-up](yt-rng-seeding/RECOVERY.md) verifies raw seeding and
selected exact graph replay; the complete bounded source generator is now
implemented separately. General numeric/runtime parity, production DOS maintenance
and target-BBS acceptance remain separate boundaries.

Included here:

- [QuickBASIC RNG seeding](yt-rng-seeding/RECOVERY.md): raw timer/seed/RND traces, preserved zero residue, shared primitive and bounded exact graph replay.

- [DOS warp generation](yt-warp-generation/RECOVERY.md): native ordinary/long-edge, repair and shortcut controls, positive-half-up rounding and independent save 34 map profile.

- [Port generation and startup pricing](yt-port-generation/RECOVERY.md): fresh pre/post-maintenance DOS worlds, recovered naming/economy rules and the opt-in save 33 implementation; exact DOS graph/RNG remains separate.

- Recovery reports for initialization, maintenance, planets, teams, trading, combat and Genesis, plus the spreadsheet assessment.
- Runtime-aware annotated YT.EXE listings used to recover planet routines.
- Compressed before/after saves, logs and keystrokes for all 24 counted DOS planet experiments. `planet-snapshots.json` contains hashes of their **uncompressed** bytes. No executable is embedded in these snapshots.
- Original-DOS sector mine-placement transcripts, inputs, emulator logs and compressed before/after saves, with an independent verifier for stock, field and turn deltas.
- Compact Go golden fixtures in `../internal/game/testdata`, with original snapshot hashes. Nineteen planet scenarios supplied the initial implementation fixtures. Relocation and ground-force assault are now implemented separately; their original experiments remain archived as historical evidence.

Run `python3 scripts/verify_planet_evidence.py` from the repository root to check the packaged snapshots and golden provenance. Go tests run without Python or the original DOS distribution.
Run `python3 scripts/verify_mine_placement.py` to validate the mine-placement sessions and expected outcomes.

The complete DOS distribution, workbook, Ghidra project, original validators and raw experiments are preserved in [`../archive/`](../archive/README.md). Original EXE hashes are in `executable-inventory.json`. Historical reports and logs retain their original source locations as provenance.

From the repository root, regenerate the compact planet fixtures with `python3 scripts/export_planet_evidence.py archive`. Refresh this research bundle with `python3 scripts/package_research.py archive`. The exporter retains the DOS money-rounding results as evidence; Go tests explicitly expect corrected, conserved balances instead.

Older experiment scripts expect DOS files beside `analysis/` and write results into that tree. Prepare a disposable workspace with `python3 scripts/prepare_recovery_workspace.py /tmp/yankeetrader-recovery`, then run them there. The destination must not already exist. See the archive README for details.

- [Exact graph/port stream replay](yt-port-replay/RECOVERY.md): six complete clock targets, raw 137-byte port records, twelve native phase states and independent corruption checks; research only.

- [Complete pre-maintenance initializer replay](yt-initializer-replay/RECOVERY.md): all 4,151 records synthesized across ten bounded targets, including configuration/planet FIELD inheritance, sector FAC residues and fresh date/path/auxiliary controls. Research only.

- [Proposed QB production compatibility contract](yt-initializer-replay/COMPATIBILITY_CONTRACT.md): explicit raw state/date, exact source versus modern projection, admission failures, saved provenance and repeat-layout reset policy. Design only; next implementation is the bounded Go source generator and portable fixtures.

- [Pure Go initializer source generator](yt-initializer-replay/GO_IMPLEMENTATION.md): ten complete native golden cases and RNG endpoints, portable hash fixtures, original DATA verification and bounded no-partial-output failures. Safe playable projection remains next.

- [Safe QB source projection/admission](yt-initializer-replay/PROJECTION.md): unpublished modern candidates, collision/protected-HQ/connectivity rejection, current UTC stocks/watermarks and independently seeded required-home bootstrap. CLI/save/reset integration remains next.

- [Direct SINGLE comparison flags and branch conditions](yt-mbf-single-compare/RECOVERY.md): 216 native controls, retained source/ABI, 203 original-byte direct callers; isolated Go primitive and immutable evidence checks.

- [Direct DOUBLE comparison flags and branch conditions](yt-mbf-double-compare/RECOVERY.md): 486 native controls, retained source/ABI, thirty direct callers, full four-word ordering; inline /a6 excluded.

- [Bounded inline SINGLE comparison /a5](yt-mbf-inline-single-compare/RECOVERY.md): 275 full native flag/branch controls and 21 resolver-only controls, sixteen static callers, reused resolver/direct APIs; inline DOUBLE remains separate.

- [Bounded inline DOUBLE comparison /a6](yt-mbf-inline-double-compare/RECOVERY.md): 329 full eight-byte flag/branch controls, nineteen resolver-only controls and seven static callers; retained resolver/direct evidence reused.

- [Raw sign/zero-test entries /a7–/aa](yt-mbf-sign-zero/RECOVERY.md): 248 native flag/branch controls, 102 original-byte callers and a four-byte source supplement; existing comparison-against-zero primitives reused.

- [Bounded pure Go clean-port maintenance replay](yt-maint/GO_CLEAN_PORT_REPLAY.md): 32 existing native blocks / 32,000 exact records, portable before-only inputs, unchanged independent Python reference and guarded research-only API.

- [Bounded Go inactive rank-cache/watermark writer](yt-maint/GO_INACTIVE_RANK_REPLAY.md): 1,632 exact native fields across 32 retained runs, before-only synthesis and complete unrelated-byte preservation; active rankings excluded.

- [Bounded Go initial Wanderer creation/placement](yt-maint/GO_WANDERER_BIRTH_REPLAY.md): 29 whole native records and links, three declared later-encounter exclusions, raw TIMER seeding and inherited bytes; other NPC phases excluded.

- [Bounded Go Xannoron creation](yt-maint/GO_XANNORON_BIRTH_REPLAY.md): 32 native whole records/HQ links, Go-modeled Wanderer prefix, raw timestamp/rounding/state continuation and explicit admission bounds; no new captures.

- [Bounded Go initial mobile groups](yt-maint/GO_INITIAL_MOBILE_GROUPS.md): 29 existing native field inventories, before-only Go birth handoff, bounded plain routes and modeled RNG continuation; three late-clock combat targets excluded.

- [Bounded Go Mercenary Base birth](yt-maint/GO_MERCENARY_BASE_BIRTH.md): 29 complete existing native records/links, Go-modeled birth/mobile prefix, raw inherited FAC residues and one-draw reseed continuation; no new captures.

- [Bounded Go initial NPC tail](yt-maint/GO_INITIAL_NPC_TAIL.md): 29 whole native YTDATA worlds match Go writer composition; eager desertion/conditional lottery RNG is separately modeled, with no new captures or six-file claim.

- [Bounded Go initial auxiliary files](yt-maint/GO_INITIAL_AUX_FILES.md): source-qualified bootstrap news/scoreboard, separate native clocks, preserved DOS bytes and 29 complete six-file native output comparisons; no new captures or production integration.

- [Research-only initial maintenance API](yt-maint/GO_INITIAL_MAINTENANCE_API.md): explicit before-file/phase recipe orchestration, 29 complete six-file native comparisons, composed RNG statistics and atomic phase failures; no new captures or playable integration.

- [Bounded Go Wanderer assault](yt-maint/GO_WANDERER_ASSAULT.md): 54 modeled steps across three repeated observed late runs, three complete native final records, raw arithmetic/zero residues and unchanged ordinary-profile admission; integration remains separate.

- [Explicit Go late-clock integration](yt-maint/GO_LATE_CLOCK_INTEGRATION.md): forward routing/shared pursuit, bounded assault receipts, reduced-force downstream phases and encounter news; all six files match in 32 existing observed runs while historical APIs stay strict.

- [Research replay recipe/CLI adapter](yt-maint/REPLAY_CLI.md): versioned raw-clock recipes, verified before/source hashes, exclusive complete-bundle publication and32 existing six-file CLI comparisons; not modern maintenance or DOS save interoperability.

The [bounded Go evolved-port replay](yt-maint/GO_EVOLVED_PORT_REPLAY.md) reuses
the three-day convergence captures for port-only modeled handoff, with wider
cargo sums and complete native-block validation; full Go evolved maintenance
remains separate.

The [bounded Go evolved-planet economy](yt-maint/GO_EVOLVED_PLANET_REPLAY.md)
qualifies nine modeled phase worlds /27 updates against the existing Python
phase, with complete native-chain and RNG witness checks kept separate from
intermediate model receipts. Complete Go convergence composition now has a separate bounded API.

[Bounded Go existing-home/mobile continuation](yt-maint/GO_EXISTING_HOME_CONTINUATION.md)
now follows the Go planet phase through existing-home reuse, physical cache
normalization and peaceful routes to the pre-Mercenary boundary. Six complete
modeled phase worlds are qualified separately from full native-chain checks.
The Mercenary/lottery tail and auxiliary output are now migrated separately;
full cross-day Go chaining now has a separate bounded API.

[Bounded Go evolved-tail replay](yt-maint/GO_EVOLVED_TAIL_REPLAY.md) qualifies
physical-sector desertion, retained empty-route Mercenary movement/reactivation
and inactive-player lottery selection against 15 modeled Python phases, with
540 native files and independent RNG/cache qualification kept separate.

[Bounded Go day-one convergence admission](yt-maint/GO_CONVERGENCE_DAY_ONE.md)
now preserves the active Haven while restoring missing homes and routing mobile
groups. Three complete modeled phases and direct Go port/economy/home/tail
composition are qualified separately from full native-chain file/RNG/cache
audits. Evolved auxiliary/final metadata is now implemented; complete cross-day
Go chaining now has a separate bounded API.

[Bounded Go evolved auxiliary/final metadata](yt-maint/GO_EVOLVED_AUXILIARY.md)
qualifies all six outputs in nine retained day cases, including direct per-day
Go phase composition. Complete cross-day Go chaining is now qualified separately; native evidence
and intermediate modeled inputs retain separate provenance.

[Complete Go three-day convergence chaining](yt-maint/GO_CONVERGENCE_CHAIN.md)
uses only its own six-file children after the original three inputs. Nine day
results match native-qualified hashes across three independent source-clock
sequences. [Research recipe/CLI v2](yt-maint/REPLAY_CLI.md#three-day-chain-recipe-v2) now
exposes this bounded chain through a separate profile and isolated three-day
bundle; the existing v1 profiles remain intact.

[Bounded Go ordinary/occupied-planet economy](yt-maint/GO_OCCUPIED_PLANET_REPLAY.md)
qualifies 30 modeled phases /24 updates from the existing ten-case corpus, with
actual Go port handoffs and separate 1080-file/1872-witness native qualification.
No acquisition is repeated. The foreign-defense primitive is now qualified
separately; strong neutral-planet ground combat is now qualified separately.
Occupied-world routing/news/score composition remains next.

[Bounded Go foreign-defense combat](yt-maint/GO_FOREIGN_DEFENSE_REPLAY.md)
qualifies 63 modeled encounters and 24 synthetic gate/batch controls separately
from the full native-file/RNG witness audit. Routing and casualty publication
remain distinct integration work; no captures or production behavior changed.

[Bounded Go strong neutral-planet ground assault](yt-maint/GO_NEUTRAL_GROUND_ASSAULT.md)
qualifies 57 modeled attacks and 36 synthetic controls while retaining original
capture hashes. Next integrate both combat primitives into bounded occupied-world
routing, shared pursuit, scan suppression and casualty publication.

[Bounded Go occupied-world home/mobile routing](yt-maint/GO_OCCUPIED_ROUTING_REPLAY.md)
qualifies 30 complete modeled phases /120 combat events, including actual Go
port/economy handoffs, shared pursuit, scan suppression and moving-group writes.
Casualty news/scores and complete occupied six-file Go composition remain next.

[Occupied casualty news and faction scores](yt-maint/GO_OCCUPIED_REPORTS.md)
qualify 30 five-file report sets, including actual Go combat-event handoffs,
while retaining modeled-final-world and native whole-run provenance boundaries.
Next compose the downstream tail/final metadata and complete occupied Go outputs.

- [Go occupied six-file replay](yt-maint/GO_OCCUPIED_RECORDS.md): before-only
  composition of existing Go phases through final metadata and reports, 30
  complete sets with retained native qualification; research API only.

- [Occupied research CLI v3](yt-maint/REPLAY_CLI.md#occupied-day-306-profile-v3):
  30 existing-fixture recipes, before/source checks and fresh six-file publication
  with modeled faction/combat/tail receipts; no production maintenance selection.

- [Bounded Go held-friendly stock pickup](yt-maint/GO_FRIENDLY_STOCK.md):
  24 modeled Mercenary phases from existing four-day replay; distinct cached
  physical force, receipt actor, whole stock and zero residues; native 864-file /
  1104-child-witness qualification remains separate.

- [Bounded Go departed garrison/stock](yt-maint/GO_DEPARTED_STOCK.md): 24 modeled
  phases /66 calculated activations, including later descending-scan reactivation;
  distinct local physical force and incoming pickup actor; retained 864-file /
  1152-child-witness native qualification.

- [Bounded Go neutral-owner/mine pickup](yt-maint/GO_NEUTRAL_OWNER_STOCK.md):
  18 modeled phases /27 activations, incoming count-two mine damage before local
  addition and distinct neutral transfer; retained 648-file /855-child-witness
  qualification remains independent.

- [Bounded Go fatal Mercenary defense/stock continuation](yt-maint/GO_DEFENDER_STOCK.md):
  24 modeled phases from existing five-day Python replay, unit-casualty fatal
  offense and extinct next-day scans; retained 864-file /1074-child-witness
  qualification remains independent.

- [Bounded Go victorious gateway continuation](yt-maint/GO_GATEWAY_VICTORY.md):
  12 modeled phases /21 activations, source-selected victory without immediate
  pickup; selected 432-file /660-witness qualification is distinct from the wider
  gateway 1296-file /1962-witness audit.

- [Bounded Go clear-gateway stock conversion](yt-maint/GO_CLEAR_GATEWAY_STOCK.md):
  36 modeled phases for twelve positive SINGLE values, whole-only transfer and
  silent subunit capture; independent 1296-file /1656-witness qualification.

- [Maintenance-chain composition audit](yt-maint/MAINTENANCE_COMPOSITION_AUDIT.md):
  current complete Go/CLI profiles, distinct stock/gateway phase boundaries and
  dependency-ordered gaps; next is evolved occupied-combat child economy.

- [Bounded Go evolved occupied-combat planet economy](yt-maint/GO_EVOLVED_OCCUPIED_PLANETS.md):
  24 day-307/308 modeled phases, 78 planet updates and 234 eager draws; independent
  retained 864-file /1242-child-witness qualification, with separate admission.

- [Bounded Go evolved occupied-combat home/mobile continuation](yt-maint/GO_EVOLVED_OCCUPIED_MOBILE.md):
  24 phases /465 routes /108 ground assaults, actual Go economy handoffs and nine
  no-travel mine counter-cases; retained 864-file /1242-child-witness qualification.

- [Bounded Go evolved occupied-combat tail/reports](yt-maint/GO_EVOLVED_OCCUPIED_TAIL_REPORTS.md):
  24 phase/report sets, selected unit victory, once-only lottery and source/public
  faction ledger; retained 864-file /1242-child-witness qualification.

- [Complete Go evolved occupied-combat chain](yt-maint/GO_EVOLVED_OCCUPIED_CHAIN.md):
  12 original-input recipes /36 six-file results, own-day handoffs and atomic
  late failure; retained child 864-file /1242-witness qualification remains distinct.

- [Evolved occupied-combat recipe/CLI v4](yt-maint/REPLAY_CLI.md#evolved-occupied-combat-three-day-profile-v4):
  12 clock-only recipes, compiled 36 six-file results, strict original/layout
  admission and existing atomic publication; sysop research usage updated.

- [Bounded Go survivor/gateway port economy](yt-maint/GO_SURVIVOR_PORTS.md):
  retained day309/310 port phases, portable fixtures and independent existing
  Python/native qualification; complete later Go world chains remain separate.
