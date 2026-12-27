"""Repeat full DOS maintenance and independent helper stops on scratch drives."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, ROOT, SHA, encode, load, observe
from recover_active_extensions import combat


def initial(case):
    if case == 'dual':
        files = initial('overlap')
    elif case in ('pursuit', 'jackpot'):
        files = initial('revenge')
    elif case == 'lottery':
        return load('lottery-all-clock-0')
    else:
        files = combat('estate' if case == 'overlap' else 'pair')
    world = bytearray(files['YTDATA.DAT'])
    edits = {
        'pursuit': [(2, 57, 2321), (2, 61, 5000), (2, 125, 0)],
        'jackpot': [(2, 57, 712), (2, 61, 5000), (2, 125, 0)],
        'dual': [(3, 57, 712), (3, 61, 1), (3, 117, 1), (3056, 97, 3), (952, 81, 5), (952, 85, 3)],
        'survive': [(2, 57, 2321), (2, 61, 5000)],
        'overlap': [(2, 117, 2), (3055, 97, 2), (351, 81, 19), (351, 85, 2)],
        'revenge': [(72, 105, 2), (2, 57, 250), (2, 125, 1.5)],
        'delete': [(2, 41, 296)],
    }
    for record, offset, value in edits[case]:
        at = (record-1)*137 + offset
        world[at:at+4] = encode(value)
    files['YTDATA.DAT'] = bytes(world)
    return files


COUNTS = {
    'lottery': [(43, 19), (40, 19)],
    'survive': [(44, 3), (49, 2)],
    'overlap': [(49, 3), (48, 1)],
    'dual': [(50, 3)],
    'revenge': [(47, 3)],
    'pursuit': [(46, 3)],
    'jackpot': [(47, 3), (43, 18)],
    'delete': [(47, 3), (44, 1)],
}
# Six rate operands, ground, bank, then the instruction after the bank draw.
PRODUCTION = [0x5513, 0x551e, 0x5541, 0x554c, 0x5570, 0x557b, 0x55f5, 0x5622, 0x562a]


def acquire(host, case, check=False):
    files = initial(case)
    rows = {}
    if check:
        path = ROOT / f'internal/qbmaint/testdata/lifecycle_{case}.json.gz'
        retained = json.loads(gzip.decompress(path.read_bytes()))
    for i, counts in enumerate(COUNTS[case]):
        midnight = case == 'lottery' and not i
        day = (298 if case == 'lottery' else 309) + i
        date = f'10/{25+i}/2026' if case == 'lottery' else f'11/0{5+i}/2026'
        sites = [0x8d, 0x537e, 0x5386]
        if case != 'lottery':
            sites.append(0x3c0e)
            if not i and case != 'revenge':
                sites.append(0x5a25)
        if check:
            sites = [0x85, *PRODUCTION] if not i and case in ('lottery', 'jackpot') else []
            counts = ()
        files, obs = observe(host, files, date, '00:00:00' if midnight else '00:00:02',
                             200000 if midnight else 2000000, sites, counts)
        if check:
            for key in ('before', 'after', 'control', 'repeat'):
                if obs[key] != retained[str(day)][key]:
                    raise RuntimeError((case, day, key))
        print(case, day, flush=True)
        rows[str(day)] = obs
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
        # Rebuild from original inputs and compare both normal runs, independent
        # of the ordinal probes. Preserve separate award production checkpoints.
        result = {}
        for case in COUNTS:
            for obs in acquire(host, case, check=True).values():
                if obs['traces']:
                    result[case] = obs['traces']
        raw = json.dumps(result, sort_keys=True, indent=2).encode() + b'\n'
    else:
        rows = acquire(host, args.case)
        raw = gzip.compress(json.dumps(rows, sort_keys=True).encode(), mtime=0)
    with args.destination.open('xb') as f:
        f.write(raw)


if __name__ == '__main__':
    main()
