"""Reacquire day-310 planet scan and midnight controls in disposable drives."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA, observe, world

RATES = (370000, 373000, 374500, 375000, 380000)


def archive(path, rows):
    path.write_bytes(gzip.compress(json.dumps(rows, sort_keys=True).encode(), mtime=0))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--controls-only', action='store_true')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    args.output.mkdir()
    hashes = {}
    for cycles in RATES:
        files, _ = observe(host, world(5100000), '11/06/2026', '00:00:03', cycles, [])
        hashes[cycles] = {name: SHA(data) for name, data in files.items()}
    (args.output / 'timing_population.json').write_text(json.dumps(hashes, sort_keys=True, indent=2)+'\n')
    midnight = {}
    for cycles in (100000, 80000, 50000):
        _, midnight[cycles] = observe(host, world(), '11/06/2026', '23:59:59', cycles, [])
    archive(args.output / 'timing_midnight.json.gz', midnight)
    if not args.controls_only:
        captures = {}
        for cycles in RATES:
            _, row = observe(host, world(), '11/06/2026', '00:00:03', cycles,
                             [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af],
                             (46 if cycles == 380000 else 45, 14))
            captures[cycles] = row
        if captures.pop(374500) != captures[375000]:
            raise ValueError('374500 and 375000 archives differ')
        for cycles, row in captures.items():
            archive(args.output / f'timing_{cycles}.json.gz', {'310': row})


if __name__ == '__main__':
    main()
