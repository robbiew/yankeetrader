# Maintenance and host acceptance

## Local production checks

Build from the reviewed source with its supported GoDoors checkout. The host
probe creates its own temporary QB world with daily wear enabled. It logs
in, quits, checks that the host can still use its socket, backdates the
disposable fixture, races two real maintenance processes and reconnects
from another node. It checks one deduction, one caller identity and the
original generation recipe. A separate copy checks login-triggered expiry,
private delivery and acknowledgement across reconnects. Never backdate a live world.

On Unix, run from the checkout with an unused build output path.

```sh
scratch=$(mktemp -d)
go build -race -buildvcs=false -o "$scratch/yt" ./cmd/yt
python3 scripts/check_door32_host.py "$scratch/yt"
go test -race -count=1 ./internal/store -run 'DailyCloak|MaintenanceProcessExit'
```

On Windows x64, run in PowerShell with an unused temporary directory.

```powershell
$work = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ([guid]::NewGuid()))
go build -buildvcs=false -o "$work\yt.exe" ./cmd/yt
python scripts/check_door32_host.py "$work\yt.exe"
go test -count=1 ./internal/store -run 'DailyCloak|MaintenanceProcessExit'
```

Check every exit code. Unix uses the accepted socket as standard input and
output. Windows supplies an inherited socket handle in Door32 line 2 with
standard input and output disconnected. The local CI change adds a Windows
runner for these checks. A cross-build cannot establish native behavior.

The store test exits a subprocess while it owns the world lock, once before
saving and once after replacement but before directory synchronization.
Reopening must recover the old or new maintenance date and energy together
as appropriate. Windows now requests write-through replacement in the same
directory. This test does not cut power, exercise the filesystem during a
rename or prove durable directory entries for season archives.

## Checks requiring a target host

Use an isolated test instance and disposable callers only after the operator
authorizes host testing. Keep launch settings, node number, OS, filesystem,
build hash, terminal type, UTC times and exit status with the results.
Keep personal drop files and private saves out of shared logs.

1. Launch from the BBS menu on two real nodes. Check each caller sees their
   own ship, ANSI or plain prompts and the configured remaining time.
2. Quit one session and verify the menu resumes on that same connection.
   Drop the other carrier mid-prompt. Confirm the child exits and reconnect
   the same account on another node without creating another ship.
3. Cross a UTC day with one scheduled maintenance process and one login.
   Verify the saved date, one turn reset and, if enabled, one five-point
   deduction. Check expiry mail is visible only to its recipient.
4. On a disposable Windows test volume, verify native locking and repeat the
   process-exit test. Separately test abrupt machine loss around replacement,
   reboot and validate the complete recovered save and archive before making
   a power-loss claim. Record storage and write-cache settings.

The local loopback and TCP/PTY campaigns simulate the BBS. A live host,
native Windows execution and machine-loss recovery remain unverified.

## Local launcher check on 2026-12-16

On macOS ARM64 the disposable loopback probe passed socket return,
reconnect, concurrent maintenance and login expiry. The local ViSiON/3
source at `59dd669d` also ran the real `executeNativeDoor` launcher with
a scripted menu session. It generated Door32 for Neo on node 3, started
the compiled game, quit at the prompt, cleaned up the drop file and kept
one ship through stdio, reconnect, PTY and Unix socket runs. A Go test overlay supplies
the harness in a temporary directory. It uses cached dependencies and
leaves the board configuration and the BBS checkout alone.

```sh
python3 scripts/check_vision_launcher.py /path/to/vision-3-bbs "$scratch/yt"
```

The original socket trial produced no game output. ViSiON/3 sets
`DOOR_SOCKET_FD=3` and passes one socketpair endpoint as descriptor 3.
Door32 contains handle 0 and the pinned GoDoors Unix transport reads and
writes standard streams. For a non-INI drop on macOS or Linux, Yankee Trader
now verifies that descriptor 3 is a connected Unix stream socket before
routing those streams through it. Stderr stays separate. An incorrect
descriptor or regular file fails startup. Leave the variable unset for
stdio and PTY sessions. Windows handle selection remains with GoDoors.

`go test ./cmd/yt -run TestDoorSocket` exercises a child process with
the inherited endpoint and a regular-file rejection case. The launcher
command above also passed socket mode with a race-enabled macOS game build.
Linux was cross-built only for this change.

The installed test board had no Yankee Trader door. No installed node was
reconfigured or launched. Real login, return to the caller's menu, carrier
drop, independent nodes and a live day boundary remain unverified.
The available Docker engine runs Linux. No local Windows runtime or Windows
VM launcher was available. Windows amd64 game and store tests cross-compiled
as PE32+ binaries, and Windows-targeted vet passed. Windows process exit,
locking, write-through replacement, console and inherited-socket handling
still require execution on Windows. Machine power loss was not tested.

### Recheck with the human planet replay changes

The macOS ARM64 race build passed the disposable Door32 host probe and
the scripted ViSiON/3 launcher in stdio, reconnect, PTY and socket modes.
The Windows amd64 build produced a PE32+ console executable and Windows
vet passed. This checkout used an offline module override for GoDoors
at `d040641937f3d153eefa9d46f23049c4cf91994e`.

Docker reported Linux. No Windows runtime or VM launcher was found, and
the test board still has no configured Yankee Trader door. Neither probe
logs into a live node. The live and Windows checks above remain open.

### Civil-war rule integration

The macOS ARM64 race build passed the temporary POSIX Door32 host check
including socket return, reconnect, concurrent maintenance and login expiry.
The scripted ViSiON/3 launcher passed stdio, reconnect, PTY and socket
modes. These are transport checks. The synthetic civil-war transaction is
covered separately by `TestCivilWarMaintenanceNativeRolls`. No live node
or real player data was used. The local test board has no Yankee Trader
door configured. Windows amd64 vet and cross-build passed with the offline
GoDoors revision above. No native Windows session, socket inheritance,
file replacement or power-loss behavior was verified.

### Mixed outbreaks and pursuit recheck

The macOS ARM64 recheck used a temporary offline module file pointing to
cached GoDoors `8312e92b3c11`. The sibling replacement was missing and the
CI revision `d040641937f3` was unavailable locally. The project module files
are unchanged. Full Go tests, vet, focused race tests, Windows amd64 vet
and cross-build passed with this override. The race build passed the POSIX
Door32 host check for reconnect, socket return, concurrent maintenance
and login expiry. The scripted ViSiON/3 launcher passed stdio, reconnect,
PTY and socket cases.

These checks exercise the playable transport. The new six-file replay
runs separately. Repeat with the pinned dependency for CI equivalence.
The test board still lacks a configured Yankee Trader door and this host
has no available Windows runtime. Live node sessions, native Windows
socket inheritance and crash recovery on the target filesystem remain open.
