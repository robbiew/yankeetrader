"""Acquire independent November Base rate controls for ordinary port timing."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA
from recover_november_costs import CASES, capture
from recover_scan_prediction import scan


# Separate stress set around the only nine-slice first read on the grid.
EDGE = (10999, 11001, 11005, 11010, 11025, 11050)


def measure(host, module, rate, length):
    files, logs, _ = capture(host, module, rate, length, 'clean')
    after, output, events = capture(host, module, rate, length, 'frida', observer='observe_launch_io.js')
    if after != files or logs != output:
        raise ValueError((rate, length, 'observation changed DOS output'))
    if len(events) != 6880 or any(e[4] != rate for e in events):
        raise ValueError('unexpected event stream')
    positions = [(e[1]+1)*rate-e[2]-e[3] for e in events]
    return dict(positions=positions, functions=[e[0] for e in events],
                files={k: SHA(v) for k, v in files.items()}, scan=scan(files))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', required=True, type=Path)
    parser.add_argument('--jobs', type=int, choices=(1, 2, 3), default=1)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--validation', action='store_true')
    mode.add_argument('--edge', action='store_true')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    args.output.mkdir()
    cases = [(r, 60) for r in range(10000, 15001, 250) if (r, 60) not in CASES]
    if args.edge:
        cases = [(r, 60) for r in EDGE]
    elif args.validation:
        cases = [(r, 60) for r in range(10125, 15000, 250)]

    def collect(case):
        rate, length = case
        key = f'{rate}-{length}'
        row = measure(host, args.frida_module.resolve(), rate, length)
        (args.output / (key+'.json.gz')).write_bytes(gzip.compress(json.dumps(row).encode(), mtime=0))
        print(key, flush=True)

    with ThreadPoolExecutor(args.jobs) as pool:
        list(pool.map(collect, cases))


if __name__ == '__main__':
    main()
