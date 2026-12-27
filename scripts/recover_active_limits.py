"""Reacquire day 312 and single-variable leader controls on fresh DOS copies."""
import argparse
from base64 import b64decode
import gzip
import json
from pathlib import Path
import shutil
import struct

from recover_active_civil import FIXTURES, HOST, SHA, encode, observe
from recover_active_outbreaks import SITES

DAY312 = {'cp': (42, 6), 'pc': (42, 3), 'pair2': (43, 17),
          'pair3': (45, 1), 'pair4': (44, 11)}
# Adjacent IEEE float32 bit patterns converted to MBF below.
EDGE = {'visible': 1063602799, 'hidden': 1063602800}
HIT = ('s2500000', 's2500001', 'v66', 'v89', 'visible')
MISS = ('s2499999', 'v90', 'v100', 'v150', 'hidden')
COUNTS = {**DAY312, **dict.fromkeys(HIT, (42, 0)), **dict.fromkeys(MISS, (43, 0)),
          'g18': (45, 3), 'g19': (44, 1)}


def initial(case):
    continuation = case in DAY312
    source = case + 'n' if continuation else 'hunt2321'
    with gzip.open(FIXTURES / f'follow_{source}.json.gz') as stream:
        row = json.load(stream)['311' if continuation else '310']
    if continuation:
        return {name: b64decode(data) for name, data in row['after'].items()}
    files = {name: b64decode(data) for name, data in row['before'].items()}
    world = bytearray(files['YTDATA.DAT'])

    def put(record, offset, value):
        start = (record - 1) * 137 + offset
        world[start:start+4] = encode(value)

    if case in EDGE:
        put(3, 125, struct.unpack('<f', struct.pack('<I', EDGE[case]))[0])
    elif case.startswith('s'):
        put(3, 109, int(case[1:]))
    elif case.startswith('v'):
        put(3, 125, struct.unpack('<f', struct.pack('<f', int(case[1:])/100))[0])
    elif case in ('g18', 'g19'):
        for record, sector in [(71, 2315), (70, 170)][:20-int(case[1:])]:
            put(record, 105, 0)
            put(51+sector, 81, 0)
            put(51+sector, 85, 0)
    else:
        raise ValueError(case)
    files['YTDATA.DAT'] = bytes(world)
    return files


def checks(case):
    sites, order = [], []
    if case in DAY312:
        planets = 5 if case == 'cp' else 4
        order.extend((0x16a9, i, 0x234) for i in range(1, planets+1))
        for site in SITES:
            if case.startswith('pair'):
                order.append((site, 1, 0x234))
            order.append((site, 65535, 0x234))
    else:
        sites.append(0x25a0)
        if case not in MISS:
            sites.extend((0x260e, 0x5a25))
        order.extend((site, 65535, 0x234) for site in (0x260e, 0x5a25))
    return sites, order


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--check', action='store_true', help='repeat controls and independent stops only')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    args.output.mkdir(exist_ok=False)
    traces = {}
    for case, counts in COUNTS.items():
        day, date = ('312', '11/08/2026') if case in DAY312 else ('310', '11/06/2026')
        path = f'limits_{case}.json.gz'
        prefix = host, initial(case), date, '00:00:02', 2000000
        sites, order = checks(case)
        _, probe = observe(*prefix, sites, (), order)
        if args.check:
            with gzip.open(FIXTURES / path) as stream:
                row = json.load(stream)[day]
        else:
            _, row = observe(*prefix, [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af], counts)
        for field in ('before', 'after', 'control', 'repeat'):
            if probe[field] != row[field]:
                raise ValueError((case, field))
        traces[case] = probe['traces']
        if not args.check:
            raw = json.dumps({day: row}, sort_keys=True).encode()
            (args.output / path).write_bytes(gzip.compress(raw, mtime=0))
    (args.output / 'limits_checkpoints.json').write_text(json.dumps(traces, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
