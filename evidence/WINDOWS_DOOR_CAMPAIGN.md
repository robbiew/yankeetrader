# Native Windows Door32 campaign

Run on 2027-01-01 on Windows 11 x64 (NTFS) with Go 1.27 and GoDoors `d040641`.
Every caller is a real `yt.exe` process that inherits only its accepted TCP
socket through a type 2 `DOOR32.SYS`, as a Windows board starts it. All worlds
were disposable. Callers and BBS are simulated on one computer.

## Results

| Check | Result |
| --- | --- |
| Multi-caller victory campaign, seeds 145 and 146 | Pass: Atlas wins at 20 ports and old callers are rejected after the reset. Seed 146 had 10 sessions, 7 doors at once at peak, 190 commands and 1,053 save audits with no findings |
| Doors killed while playing, no other reader | Pass: 70 kills and 1,918 acknowledged moves, none lost |
| The same with another program reading the save | Pass after the fix below: 64 kills, 870 moves, 172 reads |
| The same with a 3,000-sector world | Pass after the fix below: 51 kills, 196 moves, 171 reads |

After each kill the check compares the player's last acknowledged move with the
save. It ends by logging in one more caller, which shows the lock was released.

## Problems found and fixed

- **A program reading `world.json` made saves fail.** Windows refuses to replace
  a file that a backup, indexer or virus scanner has open. The command was
  refused with `Access is denied` and the full path of the save, and a caller
  logging in was disconnected. No saved data was damaged. A save now retries for
  up to two seconds. A program that holds the file for longer still causes the
  error, with the previous save intact.
- **Killed doors left `.world-*` files behind for ever.** Eight remained after 70
  kills, each up to the size of the world. They were never loaded as saves. The
  next save now deletes them while it holds the store lock.

`TestSaveWaitsForReader` and `TestSaveRemovesAbandonedStagedFiles` fail without
these changes.

## Reproduce

```powershell
go build -o bin/yt.exe ./cmd/yt
python scripts/simulate_bbs_campaign.py --out $env:TEMP\yt-campaign --seed 146
python scripts/check_door_kills.py --out $env:TEMP\yt-kills
python scripts/check_door_kills.py --out $env:TEMP\yt-kills-full --sectors 3000
```

Each `--out` folder must not exist. The kill check uses random timing, so its
counts change from run to run.

## Not covered

Power loss, a production BBS, Telnet negotiation, network drives, other Windows
versions and file systems, and the race detector on Windows.
