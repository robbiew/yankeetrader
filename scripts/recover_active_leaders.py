"""Reacquire tied and alternate leaders and the two additional launch clocks."""
import argparse
from base64 import b64decode
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import FIXTURES, HOST, SHA, encode, observe

# First-family helper counts. No second-family helper is reached.
COUNTS = {
    'tie2': 40, 'swap2': 40, 'same2': 40, 'q2': 40, 'slot2': 40,
    'slotTie2': 42, 'tieHidden2': 43, 'tieOther2': 40,
    'high3': 43, 'high4': 42, 'cloak3': 41, 'cloak4': 42,
    'below3': 41, 'below4': 43, 'at3': 43, 'at4': 42,
}


def initial(case):
    if case not in COUNTS:
        raise ValueError(case)
    with gzip.open(FIXTURES / 'follow_hunt2321.json.gz') as stream:
        files = {n: b64decode(v) for n, v in json.load(stream)['310']['before'].items()}
    data = bytearray(files['YTDATA.DAT'])

    def put(record, offset, value):
        pos = (record-1)*137 + offset
        data[pos:pos+4] = encode(value)

    variant = case[:-1]
    if variant in ('tie', 'swap', 'same', 'q', 'tieHidden', 'tieOther'):
        # Reactivate Q. Match R's fighter count and raw starting cloak.
        put(2, 45, 0)
        put(2, 57, 2321 if variant in ('swap', 'same') else 2559)
        put(2, 61, 18)
        put(2, 109, 9770601 if variant == 'q' else 9770600)
        data[137+125:137+129] = data[274+125:274+129]
        if variant == 'swap':
            put(3, 57, 2559)
        if variant in ('tieHidden', 'tieOther'):
            put(2 if variant == 'tieHidden' else 3, 125, 1)
    elif variant in ('slot', 'slotTie'):
        # Diagnostic clone includes R's team field. No roster edits.
        data[411:548] = data[274:411]
        data[411] = ord('S')
        put(4, 57, 2559)
        put(4, 109, 9770601 if variant == 'slot' else 9770600)
    elif variant == 'cloak':
        put(3, 125, .875)
    elif variant in ('at', 'below'):
        put(3, 109, 2500000 if variant == 'at' else 2499999)
    files['YTDATA.DAT'] = bytes(data)
    return files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--check', action='store_true', help='repeat clean runs and leader probes only')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    args.output.mkdir(exist_ok=False)
    traces = {}
    for case, count in COUNTS.items():
        path = f'leaders_{case}.json.gz'
        inputs = host, initial(case), '11/06/2026', '00:00:0'+case[-1], 2000000
        sites = [0x25a0]
        if case not in ('below3', 'below4', 'tieHidden2', 'cloak3'):
            sites.append(0x260e)
        if case not in ('below3', 'tieHidden2', 'cloak3'):
            sites.append(0x5a25)
        counters = [(site, 65535, 0x234) for site in (0x260e, 0x5a25)]
        _, probe = observe(*inputs, sites, (), counters)
        if args.check:
            with gzip.open(FIXTURES / path) as stream:
                row = json.load(stream)['310']
        else:
            _, row = observe(*inputs, [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af], (count, 0))
        for field in ('before', 'after', 'control', 'repeat'):
            if probe[field] != row[field]:
                raise ValueError((case, field))
        traces[case] = probe['traces']
        if not args.check:
            raw = json.dumps({'310': row}, sort_keys=True).encode()
            (args.output / path).write_bytes(gzip.compress(raw, mtime=0))
    (args.output / 'leaders_checkpoints.json').write_text(json.dumps(traces, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
