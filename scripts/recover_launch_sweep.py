"""Check all remaining ASCII directory lengths against the two retained phases."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import gzip
import json
from pathlib import Path
import shutil

from recover_launch_io import CASES, EXTRA, FIXTURES, HOST, SHA, acquire


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', required=True, type=Path)
    parser.add_argument('--jobs', type=int, choices=(1, 2, 3), default=1)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    existing = json.loads(gzip.decompress((FIXTURES / 'november_cycles.json.gz').read_bytes()))
    args.output.mkdir()

    def check(length):
        events = acquire(host, args.frida_module.resolve(), 14750, length, existing)
        # Retain the launch through the first application TIMER. acquire()
        # also compares all port clocks and six files with the phase archive.
        (args.output / f'{length}.json').write_text(json.dumps(events[:123])+'\n')
        print(length, flush=True)

    lengths = [n for n in range(36, 61) if (14750, n) not in CASES + EXTRA]
    with ThreadPoolExecutor(args.jobs) as pool:
        list(pool.map(check, lengths))


if __name__ == '__main__':
    main()
