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
