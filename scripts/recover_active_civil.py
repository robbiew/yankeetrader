"""Repeat the Mercenary Base civil-war controls in isolated DOS directories."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_aftermath import FIXTURES, inputs
from recover_active_chain import HOST, SHA, encode, observe
from recover_active_lifecycle import PRODUCTION

COUNTS = {2: (45, 14), 3: (51, 14), 4: (42, 14)}


SLOW = {100000: (44, 14), 200000: (44, 14), 400000: (43, 14)}
PORTS = {
    100000: [1, 263, 264, 265, 266, 598, 599, 600, 601, 933, 934, 935, 936, 1000],
    200000: [1, 540, 541, 542, 543, 544, 1000],
    400000: [1, 1000],
}


def world(ground=5000000):
    files = inputs('s501')
    data = bytearray(files['YTDATA.DAT'])
    pos = 4149 * 137 + 77
    data[pos:pos+4] = encode(ground)
    files['YTDATA.DAT'] = bytes(data)
    return files


def capture(host, second, check=False, cycles=2000000):
    sites = [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af]
    ordinals = []
    if check:
        sites = [0x1719, 0x173a, 0x1758, 0x17a1, 0x17b2, 0x18cc]
        if cycles == 2000000 and second in (2, 3):
            sites.extend(PRODUCTION)
        ordinals = [(0x16a9, i, 0x234) for i in range(1, 5)]
        ordinals.extend((0x934, i, 26) for i in PORTS.get(cycles, ()))
    key = second if cycles == 2000000 else cycles
    counts = COUNTS[second] if cycles == 2000000 else SLOW[cycles]
    _, row = observe(host, world(), '11/06/2026', f'00:00:{second:02}', cycles,
                     sites, () if check else counts, ordinals)
    if check:
        with gzip.open(FIXTURES / f'civil_{key}.json.gz') as f:
            original = json.load(f)['310']
        for field in ('before', 'after', 'control', 'repeat'):
            if row[field] != original[field]:
                raise ValueError((second, field))
        return row['traces']
    return gzip.compress(json.dumps({'310': row}, sort_keys=True).encode(), mtime=0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    args.output.mkdir(exist_ok=False)
    stops, slow, other = {}, {}, {}
    for key in [*COUNTS, *SLOW]:
        second, cycles = (key, 2000000) if key in COUNTS else (3, key)
        raw = capture(host, second, cycles=cycles)
        (args.output / f'civil_{key}.json.gz').write_bytes(raw)
        group = stops if key in COUNTS else slow
        group[str(key)] = capture(host, second, True, cycles)
        files, _ = observe(host, world(5100000), '11/06/2026', f'00:00:{second:02}', cycles, [])
        other[str(key)] = {name: SHA(data) for name, data in files.items()}
    for name, data in [('civil_checkpoints', stops), ('civil_slow_checkpoints', slow),
                       ('civil_population', other)]:
        (args.output / f'{name}.json').write_text(json.dumps(data, sort_keys=True, indent=2)+'\n')


if __name__ == '__main__':
    main()
