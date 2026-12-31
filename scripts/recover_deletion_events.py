"""Repeat same-slot expiry and deletion during combat and lottery awards."""
import argparse
import gzip
import json
import shutil
from pathlib import Path

from recover_active_chain import HOST, SHA, encode, observe
from recover_active_extensions import combat
from recover_active_lifecycle import initial
from recover_deletion_chain import inputs as deletion


def inputs(case):
    if case not in COUNTS:
        raise ValueError(case)
    if case == 'lottery':
        files = initial('lottery')
        world = bytearray(files['YTDATA.DAT'])
        at = 50*137 + 41
        world[at:at+8] = encode(284) + encode(-1)
        files['YTDATA.DAT'] = bytes(world)
        return 298, files
    base = deletion('base')
    if case in ('short', 'long'):
        world = bytearray(base['YTDATA.DAT'])
        world[137+125:137+129] = deletion(case)['YTDATA.DAT'][399:403]
        base['YTDATA.DAT'] = bytes(world)
        return 310, base

    files = combat('pair') if case == 'pair' else initial(case)
    world = bytearray(files['YTDATA.DAT'])
    # Copy the inactive account into free slot 4, leaving Q and R live.
    slot = bytearray(base['YTDATA.DAT'][137:274])
    slot[0] = ord('S')
    slot[41:45] = encode(295)
    world[411:548] = slot
    files['YTDATA.DAT'] = bytes(world)
    mail = bytearray(base['YTRMSG.DAT'])
    for i in range(0, len(mail), 86):
        for offset in (i+4, i+8):
            if mail[offset:offset+4] == encode(2):
                mail[offset:offset+4] = encode(4)
    files['YTRMSG.DAT'] = bytes(mail)
    return 309, files


COUNTS = {
    'short': ((44, 1), (42, 9)),
    'long': ((44, 1), (42, 9)),
    'lottery': ((43, 19), (40, 19)),
    'pair': ((44, 3), (46, 0)),
    'jackpot': ((43, 3), (44, 19)),
}


def acquire(host, case):
    start, files = inputs(case)
    rows = {}
    for day, counts in enumerate(COUNTS[case], start):
        date = f'10/{day-273}/2026' if case == 'lottery' else f'11/0{day-304}/2026'
        clock, rate = ('00:00:00', 200000) if day == 298 else ('00:00:02', 2000000)
        files, row = observe(host, files, date, clock, rate, [], counts)
        rows[str(day)] = row
    return gzip.compress(json.dumps(rows, sort_keys=True).encode(), mtime=0)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    parser.add_argument('--case', choices=COUNTS)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        parser.error('requires pinned DOSBox Staging and enabled assertions')
    args.folder.mkdir(exist_ok=True)
    for name in COUNTS:
        if args.case and args.case != name:
            continue
        data = acquire(host, name)
        with (args.folder/f'events_{name}.json.gz').open('xb') as out:
            out.write(data)
        print(name, SHA(data), flush=True)
