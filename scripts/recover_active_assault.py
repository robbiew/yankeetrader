"""Reproduce the occupied planet and reinforcement controls on disposable drives."""
import argparse
from base64 import b64decode
import gzip
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, ROOT, SHA, encode, observe
from recover_active_lifecycle import PRODUCTION
from recover_mixed_encounters import prepare

COUNTS = {'s501': [(117, 3)], 'c501': [(117, 3)], 's2': [(383, 3)],
          'p501': [(117, 3)], 'p2': [(383, 3)],
          'm2364': [(44, 3), (32, 11)]}
FIXTURES = ROOT / 'internal/qbmaint/testdata'


def initial(case):
    files = prepare('fallen')
    world = bytearray(files['YTDATA.DAT'])

    def put(record, offset, value):
        start = (record - 1) * 137 + offset
        world[start:start + 4] = encode(value)

    if case == 'm2364':
        put(2415, 81, 100)
        put(2415, 85, 3)
    else:
        # Reuse only the physical planet record from the prior lottery control.
        # Its name, reserved fields and zero mantissas are significant.
        raw = (FIXTURES / 'lifecycle_jackpot.json.gz').read_bytes()
        if SHA(raw) != 'b7c9540a813f2c61f0837683622afe961dc1e63e2b8c2da619dbc8243152d358':
            raise ValueError('lottery fixture changed')
        source = b64decode(json.loads(gzip.decompress(raw))['309']['after']['YTDATA.DAT'])
        start = 4114 * 137
        world[start:start + 137] = source[start:start + 137]
        put(2610, 93, 64)
        put(4115, 41, 309 if case.startswith('p') else 308)
        put(4115, 89, 0.03283333405852318)
        put(4115, 77, 1)
        if not case.startswith('p'):
            put(4115, 117, 0)
        for offset in (45, 49, 53):
            put(4115, offset, int(case[1:]))
            if case == 'c501':
                put(4115, offset + 12, 4500)
    files['YTDATA.DAT'] = bytes(world)
    return files


def acquire(host, case, check):
    files = initial(case)
    rows = {}
    for i, counts in enumerate(COUNTS[case]):
        day = str(309 + i)
        sites = [0x8d, 0x3c0e, 0x537e, 0x5386]
        sites.extend(PRODUCTION if i else [0x5a25, 0x46af, 0x61b2])
        ordinals = ()
        if check:
            if case == 'm2364':
                sites = [0x25a0, 0x260e] if i else [0x4fbf]
            else:
                sites = [0x632e, 0x6351, 0x6383, 0x63ae]
                ordinals = [(site, 65535, 0x234) for site in sites]
        files, rows[day] = observe(host, files, f'11/0{5+i}/2026', '00:00:02',
                                   2000000, sites, () if check else counts, ordinals)
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('case', choices=[*COUNTS, 'check'])
    parser.add_argument('destination', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        raise RuntimeError('requires measured host and enabled assertions')
    if args.destination.exists():
        raise FileExistsError(args.destination)
    if args.case == 'check':
        traces = {}
        controls = {}
        for case in COUNTS:
            rows = acquire(host, case, True)
            path = FIXTURES / f'lifecycle_{case}.json.gz'
            retained = json.loads(gzip.decompress(path.read_bytes()))
            controls[case] = retained['309']
            if rows.keys() != retained.keys():
                raise ValueError(case)
            for day, row in rows.items():
                for key in ('before', 'after', 'control', 'repeat'):
                    if row[key] != retained[day][key]:
                        raise ValueError((case, day, key))
                traces[case + day] = row['traces']
        # The production and stock variations should isolate one planet.
        # Compare independently acquired traces, never share probe outputs.
        for left, right in [('s501', 'c501'), ('s501', 'p501'), ('s2', 'p2')]:
            a, b = controls[left], controls[right]
            if a['traces'] != b['traces']:
                raise ValueError((left, right, 'different helper chronology'))
            for phase in ('before', 'after'):
                for filename, content in a[phase].items():
                    x, y = b64decode(content), b64decode(b[phase][filename])
                    if filename == 'YTDATA.DAT':
                        start = 4114 * 137
                        if x[start:start+137] == y[start:start+137]:
                            raise ValueError((left, right, 'identical planet'))
                        x, y = x[:start] + x[start+137:], y[:start] + y[start+137:]
                    if x != y:
                        raise ValueError((left, right, phase, filename))
        raw = json.dumps(traces, sort_keys=True, indent=2).encode() + b'\n'
    else:
        rows = acquire(host, args.case, False)
        raw = gzip.compress(json.dumps(rows, sort_keys=True).encode(), mtime=0)
    with args.destination.open('xb') as f:
        f.write(raw)


if __name__ == '__main__':
    main()
