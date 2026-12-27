"""Reproduce day 311 from each complete civil control and its population variant."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, SHA, observe
from recover_active_civil import FIXTURES, world

COUNTS = {2: (42, 1), 3: (47, 2), 4: (46, 15),
          100000: (45, 0), 200000: (44, 2), 400000: (42, 1)}
SCAN_COUNTS = {370000: (44, 5), 373000: (44, 5), 374500: (44, 5),
               375000: (44, 5), 380000: (46, 2)}
DAMAGE = [0x632e, 0x6351, 0x6383, 0x63ae]


def archive_key(key):
    # The 374500 predecessor repeats the complete 375000 observation.
    return 375000 if key == 374500 else key


def start(host, key, population, suite):
    second, cycles = (key, 2000000) if key < 5 else (3, key)
    files, row = observe(host, world(population), '11/06/2026',
                         f'00:00:{second:02}', cycles, [])
    if population == 5000000:
        with gzip.open(FIXTURES / f'{suite}_{archive_key(key)}.json.gz') as f:
            source = json.load(f)['310']
        for field in ('before', 'after', 'control', 'repeat'):
            if source[field] != row[field]:
                raise ValueError((key, field))
    else:
        hashes = json.loads((FIXTURES / f'{suite}_population.json').read_bytes())
        if hashes[str(key)] != {name: SHA(data) for name, data in files.items()}:
            raise ValueError((key, population))
    return files


def checkpoints(host, key, files, suite):
    sites = [] if key in (2, 3) else [0x1719, 0x173a, 0x1758, 0x17a1, 0x17b2, 0x18cc]
    order = [(0x16a9, i, 0x234) for i in range(1, 6 if key in (2, 3) else 5)]
    if key >= 100000:
        sites.extend(DAMAGE)
        order.extend((site, 65535, 0x234) for site in DAMAGE)
    _, row = observe(host, files, '11/07/2026', '00:00:02', 2000000, sites, (), order)
    with gzip.open(FIXTURES / f'{suite}_next_{archive_key(key)}.json.gz') as f:
        retained = json.load(f)['311']
    for field in ('before', 'after', 'control', 'repeat'):
        if row[field] != retained[field]:
            raise ValueError((key, field))
    return row['traces']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--timing', action='store_true', help='follow the five planet scan rates')
    args = parser.parse_args()
    output = args.output
    suite = 'timing' if args.timing else 'civil'
    cases = SCAN_COUNTS if args.timing else COUNTS
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    output.mkdir(exist_ok=False)
    stops, hashes = {}, {}
    for key, counts in cases.items():
        files = start(host, key, 5000000, suite)
        _, row = observe(host, files, '11/07/2026', '00:00:02', 2000000,
                         [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af], counts)
        raw = json.dumps({'311': row}, sort_keys=True).encode()
        path = output / f'{suite}_next_{archive_key(key)}.json.gz'
        if path.exists():
            if gzip.decompress(path.read_bytes()) != raw:
                raise ValueError((key, 'shared archive mismatch'))
        else:
            path.write_bytes(gzip.compress(raw, mtime=0))
        stops[str(key)] = checkpoints(host, key, files, suite)
        other = start(host, key, 5100000, suite)
        result, _ = observe(host, other, '11/07/2026', '00:00:02', 2000000, [])
        hashes[str(key)] = {name: SHA(data) for name, data in result.items()}
    for name, data in [('checkpoints', stops), ('population', hashes)]:
        (output / f'{suite}_next_{name}.json').write_text(json.dumps(data, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
