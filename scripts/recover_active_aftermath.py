"""Run isolated DOS controls for attacks, planet continuations and clock changes."""
import argparse
from base64 import b64decode
import gzip
import itertools
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, SHA, encode, observe
from recover_active_assault import FIXTURES, initial
from recover_mixed_encounters import prepare

RAIDS = {'raid5': (45, 3), 'raid97337': (46, 3), 'raid351': (47, 3), 'raid900': (47, 3)}
NEXT = {'s2': (42, 7), 'p2': (42, 7), 's501': (46, 14), 'c501': (46, 14), 'p501': (46, 14)}
LATE = {'lates2': (45, 7), 'lates501': (44, 14)}
COUNTS = {**RAIDS, **NEXT, **LATE, 'var0': (117, 3), 'var1': (46, 14)}
MIDDLE = (37, 2000, 4123)


def stock_world(values):
    files = initial('s501')
    world = bytearray(files['YTDATA.DAT'])
    for i, value in enumerate(values):
        if value:
            pos = 4114 * 137 + 57 + 4 * i
            world[pos:pos+4] = encode(value)
    files['YTDATA.DAT'] = bytes(world)
    return files


def stock_matrix(host):
    # Two fresh unmodified executions per day. No hash is an input to DOS.
    def control(values):
        files = stock_world(values)
        rows = []
        for date in ('11/05/2026', '11/06/2026'):
            files, _ = observe(host, files, date, '00:00:02', 2000000, [])
            rows.append({name: SHA(data) for name, data in files.items()})
        return dict(stock=values, days=rows)
    values = itertools.product(*[(0, middle, 4500) for middle in MIDDLE])
    from concurrent.futures import ThreadPoolExecutor
    with ThreadPoolExecutor(3) as pool:
        return list(pool.map(control, values))


def archive(case):
    prefix = 'lifecycle_' if case in RAIDS else 'aftermath_'
    return json.loads(gzip.decompress((FIXTURES / f'{prefix}{case}.json.gz').read_bytes()))


def inputs(case):
    if case in RAIDS:
        files = prepare('fallen')
        world = bytearray(files['YTDATA.DAT'])
        force = int(case[4:])
        for sector in [*range(1001, 1052), 2364]:
            pos = (50 + sector) * 137 + 81
            defenders = 350 if sector == 2364 and force in (351, 900) else 100
            world[pos:pos+8] = encode(defenders) + encode(3)
        pos = (50 + 2368) * 137 + 81
        world[pos:pos+4] = encode(force)
        files['YTDATA.DAT'] = bytes(world)
        return files
    if case == 'var0':
        return stock_world(MIDDLE)
    if case == 'var1':
        parent = archive('var0')
    else:
        name = case.removeprefix('late')
        parent = json.loads(gzip.decompress((FIXTURES / f'lifecycle_{name}.json.gz').read_bytes()))
    return {name: b64decode(data) for name, data in parent['309']['after'].items()}


def acquire(host, case, check):
    first = case in RAIDS or case == 'var0'
    late = case in LATE
    day = '309' if first else '310'
    sites = [0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af]
    if first:
        sites.extend([0x5a25, 0x61b2])
    if case in RAIDS:
        sites.extend([0x4fbf, 0x50b4])
    if late:
        sites.insert(0, 0x85)
    ordinals = ()
    if check:
        sites = []
        if late:
            plague = case == 'lates501'
            sites = [0x1719, 0x173a, 0x1758, 0x17a1, 0x17b2] if plague else [0x61b2]
            ordinals = [(0x16a9, i, 0x234) for i in range(1, 5 if plague else 4)]
    _, row = observe(host, inputs(case), '11/05/2026' if first else '11/06/2026',
                     '00:00:03' if late else '00:00:02', 2000000, sites,
                     () if check else COUNTS[case], ordinals)
    return {day: row}


def capture(host, case):
    if case != 'check':
        rows = acquire(host, case, False)
        return gzip.compress(json.dumps(rows, sort_keys=True).encode(), mtime=0)
    traces = {}
    for name in COUNTS:
        rows = acquire(host, name, True)
        retained = archive(name)
        if retained.keys() != rows.keys():
            raise ValueError(name)
        for day, row in rows.items():
            for key in ('before', 'after', 'control', 'repeat'):
                if row[key] != retained[day][key]:
                    raise ValueError((name, day, key))
            if name in LATE:
                traces[name.removeprefix('late')] = row['traces']
    return json.dumps(traces, sort_keys=True, indent=2).encode() + b'\n'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('case', choices=[*COUNTS, 'check', 'stocks'])
    parser.add_argument('destination', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        raise RuntimeError('requires measured host and enabled assertions')
    if args.destination.exists():
        raise FileExistsError(args.destination)
    if args.case == 'stocks':
        raw = json.dumps(stock_matrix(host), sort_keys=True, indent=2).encode() + b'\n'
    else:
        raw = capture(host, args.case)
    with args.destination.open('xb') as f:
        f.write(raw)


if __name__ == '__main__':
    main()
