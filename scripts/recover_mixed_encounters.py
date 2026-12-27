"""Repeat mixed human and planet maintenance controls in disposable DOS drives."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, ROOT, SHA, encode, observe
from recover_active_lifecycle import initial

# Parent, edits (DOS record, field byte, value), measured helper counts.
CASES = {
    'fallen': ('revenge', [(2, 125, 0)], (45, 3)),
    # Sector 2559 was the first post-death candidate in the fallen control.
    'second5000': ('fallen', [(3, 57, 2559), (3, 61, 5000), (3, 125, 0)], (46, 3)),
    'second1': ('fallen', [(3, 57, 2559), (3, 61, 1), (3, 125, 0)], (139, 3)),
    'guard1': ('fallen', [(301, 81, 1), (301, 85, 3)], (45, 3)),
    'mix100': ('survive', [(352, 81, 100), (352, 85, 3)], (46, 3)),
    'mix5': ('survive', [(352, 81, 5), (352, 85, 3)], (45, 4)),
    'desert': ('overlap', [(3, 57, 712), (3, 61, 1), (3, 117, 1),
                           (3056, 97, 3), (352, 81, 5), (352, 85, 3)], (48, 3)),
    'base5': ('fallen', [(1485, 81, 5), (1485, 85, 3)], (46, 3)),
    'hold100': ('desert', [(351, 81, 100)], (48, 3)),
    'base200': ('fallen', [(1485, 81, 200), (1485, 85, 3)], (45, 3)),
    'guard5': ('fallen', [(301, 81, 5), (301, 85, 3)], (167, 3)),
    'guard100': ('fallen', [(301, 81, 100), (301, 85, 3)], (300, 3)),
}


def prepare(case):
    parent, edits, _ = CASES[case]
    files = prepare(parent) if parent in CASES else initial(parent)
    world = bytearray(files['YTDATA.DAT'])
    for record, offset, value in edits:
        at = (record - 1) * 137 + offset
        world[at:at+4] = encode(value)
    files['YTDATA.DAT'] = bytes(world)
    return files


FOLLOWING = {'fallen': (44, 17), 'base200': (44, 17),
             'mix100': (47, 8), 'hold100': (46, 4)}


def run(host, case, check):
    sites = [0x8d, 0x3c0e, 0x537e, 0x5386]
    if case not in ('desert', 'hold100'):
        sites.append(0x5a25)
    ordinals = ()
    if check:
        # Independent first hits for candidate scanning, ground, desertion.
        sites = [0x3348, 0x46af]
        if case != 'second5000':
            sites.append(0x61b2)
        if case in ('second1', 'second5000'):
            # Observe the next cached player and the first round against R.
            # Q's encounter takes two rounds in both controls.
            ordinals = [(0x3348, 2, 0x234), (0x5a25, 3, 0x234)]
    files, first = observe(host, prepare(case), '11/05/2026', '00:00:02', 2000000,
                           sites, () if check else CASES[case][2], ordinals)
    rows = {'309': first}
    if case in FOLLOWING:
        _, rows['310'] = observe(host, files, '11/06/2026', '00:00:02', 2000000,
                                 [] if check else [0x8d, 0x537e, 0x5386, 0x3c0e],
                                 () if check else FOLLOWING[case])
    if check:
        path = ROOT / f'internal/qbmaint/testdata/lifecycle_{case}.json.gz'
        retained = json.loads(gzip.decompress(path.read_bytes()))
        if rows.keys() != retained.keys():
            raise RuntimeError((case, 'day count'))
        for day, row in rows.items():
            for key in ('before', 'after', 'control', 'repeat'):
                if row[key] != retained[day][key]:
                    raise RuntimeError((case, day, key))
        return first['traces']
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('case', choices=[*CASES, 'check'])
    parser.add_argument('destination', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        raise RuntimeError('requires measured host and enabled assertions')
    if args.destination.exists():
        raise FileExistsError(args.destination)
    if args.case == 'check':
        data = {case: run(host, case, True) for case in CASES}
        raw = json.dumps(data, sort_keys=True, indent=2).encode() + b'\n'
    else:
        data = run(host, args.case, False)
        raw = gzip.compress(json.dumps(data, sort_keys=True).encode(), mtime=0)
    with args.destination.open('xb') as f:
        f.write(raw)


if __name__ == '__main__':
    main()
