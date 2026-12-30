"""Repeat deletion and cloak-expiry controls on November 6 and 7."""
import argparse
import gzip
import json
import shutil
import struct
from pathlib import Path

from recover_active_chain import HOST, SHA, encode, observe
from recover_mixed_radio import deletion_inputs

CASES = {'base': None, 'short': .01, 'long': .05}
COUNTS = {310: (44, 1), 311: (42, 9)}


def inputs(case):
    files = deletion_inputs()
    if CASES[case] is not None:
        world = bytearray(files['YTDATA.DAT'])
        at = 2*137 + 125  # R, the surviving third slot
        value, = struct.unpack('<f', struct.pack('<f', CASES[case]))
        world[at:at+4] = encode(value)
        files['YTDATA.DAT'] = bytes(world)
    return files


def acquire(host, case):
    files = inputs(case)
    rows = {}
    for day, counts in COUNTS.items():
        files, row = observe(host, files, f'11/0{day-304}/2026', '00:00:02',
                             2000000, [], counts)
        rows[str(day)] = row
    return gzip.compress(json.dumps(rows, sort_keys=True).encode(), mtime=0)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    parser.add_argument('--case', choices=CASES)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        parser.error('requires pinned DOSBox Staging and enabled assertions')
    args.folder.mkdir(exist_ok=True)
    for name in CASES:
        if args.case and args.case != name:
            continue
        data = acquire(host, name)
        with (args.folder/f'deletion_{name}.json.gz').open('xb') as out:
            out.write(data)
        print(name, SHA(data), flush=True)
