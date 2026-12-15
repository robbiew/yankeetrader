# Bounded Go survivor/gateway port economy

`ReplaySurvivorPorts` now models only the retained midnight full-stock handoffs
308→309 and 309→310. `ReplayGatewayPorts` adds the actual neutral Gateway Cache
record and its unique sector-3000 physical link guard. Both return an owned
137,000-byte port block and draw-free statistics, without updating other phases.

The implementation shares the established port arithmetic internally while
keeping `ReplayEvolvedPorts` restricted to days306–308 and rates up to40,000.
The later admission requires all1000 calendars and monotone raw SINGLE
TIMER-minute values in [0,1), consecutive record dates, zero treasuries/asking
prices, coefficients of integral magnitude1–100, full stocks within the existing
rounding tolerance and rates1000–70,000. Source clocks and prior raw zero residues
are preserved. Wider stock sums, SINGLE products, nearest-even stock/rate writes,
the rounded running maximum and coefficient signs reuse the qualified rules.
No RNG seed, endpoint, target, correction or plague branch is accepted.
Errors return no block and zero statistics without mutating inputs.

## Reused evidence and portable tests

`scripts/export_survivor_port_fixture.py` runs the existing independent survivor
and gateway provenance audits, then intercepts their Python port calls during
original-input five-day synthesis. These are modeled pre-phase worlds, not
captured child handoffs. Each complete Python chain is predicted before native
targets open. Its existing full six-file comparisons and RNG witness audits must
still pass before an exporter result can be published.

The portable fixture retains **60 port phases**:24 survivor phases (four profiles,
two children, three observed schedules) and36 gateway phases (six cases, two
children, three schedules). Their complete blocks are qualified by **360 native
block comparisons** within the existing360 six-file comparisons /2160 files.
The independent parent/child research qualification remains distinct from Go:
the survivor children retain1182 RNG witnesses and gateway children1962. The Go
port writer draws no RNG; those counts qualify the surrounding Python chains,
not a new complete Go five-day implementation. No native bytes/hashes changed.

Go tests verify every block hash/statistic, preservation of unassigned fields,
owned output, unchanged inputs, strict earlier-profile refusal, and port-only
day309→310 continuation from the preceding Go block. Other phase bytes still
come from modeled fixtures; this is not full Go child-world composition.
Synthetic upper-rate and malformed-clock/date/geometry/stock/money/coefficient
controls are labeled separately from native observations. Late refusal and
gateway name/owner/kind/missing/duplicate-link failures are atomic.
Exporter tests reject changed inventory, source hashes, clock/output oracles,
qualification and decompressed input bytes; gzip container differences are
allowed. Instrumented reads establish prediction-before-target ordering and a
changed native target fails instead of being rehashed or ignored.

```sh
python3 scripts/export_survivor_port_fixture.py --check
python3 scripts/test_export_survivor_port_fixture.py
go test -race ./internal/qbmaint -run 'Test(Survivor|GatewayPort|Evolved)'
```

## Next boundary

Gateway planet economy (including slot3, zero starting rates and evolved stock),
home/cache/mobile continuation, missing gateway Mercenary outcomes, post-phase
lottery and public reports must be admitted before four/five-day Go compositions
or new CLI recipes. Reuse the existing Python replay and captures. Earlier Go
profiles, research CLI v1–v4, modern playable maintenance, save35, DOS save
interoperability and release packages are unchanged.
