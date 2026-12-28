"""Pair clean November Base scans with IRQ observations after changing stocks only."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import gzip
from itertools import chain
import json
from pathlib import Path
import shutil

from recover_port_irq import HOST, SHA, collect, world
from pack_port_irq import pack_cases

LAYOUTS = ('empty', 'half', 'eight', 'mixed')
TRAIN = (10000, 11010, 14750)
CHECK = (12125, 14125)
FULL = range(10225, 15000, 625)


def layout(name):
    files = world()
    if name == 'base':
        return files
    if name not in LAYOUTS:
        raise ValueError(name)
    data = bytearray(files['YTDATA.DAT'])
    for i in range(1000):
        start = (3051+i)*137
        for j in range(3):
            stock = start+49+4*j
            mode = LAYOUTS[(i+j) % 4] if name == 'mixed' else name
            if mode == 'empty':
                data[stock:stock+4] = bytes(4)
            elif mode == 'half':
                data[stock+3] -= 1
            elif mode == 'eight':
                data[stock:stock+4] = data[stock+12:stock+16]
                data[stock+3] += 3
            # Fourth mixed position keeps its original full inventory.
    files['YTDATA.DAT'] = bytes(data)
    return files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    parser.add_argument('--jobs', type=int, choices=(1, 2, 3), default=1)
    group = parser.add_mutually_exclusive_group()
    group.add_argument('--check', action='store_true')
    group.add_argument('--full', action='store_true')
    parser.add_argument('--pack', type=Path, nargs=3, metavar=('TRAIN', 'CHECK', 'FULL'))
    args = parser.parse_args()
    if args.pack:
        cases = ((n, name, path) for rates, path in zip((TRAIN, CHECK), args.pack[:2])
                 for n in rates for name in LAYOUTS)
        data = pack_cases(chain(cases, ((n, 'base', args.pack[2]) for n in FULL)))
        with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
            stream.write(data)
        return
    host = shutil.which('dosbox-staging')
    if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir()

    def run(case):
        n, name = case
        key = f'{n}-{name}'
        row = collect(host, args.frida_module.resolve(), n, name, before=layout(name), retain_ports=True)
        block = bytes.fromhex(row.pop('block'))
        if SHA(block) != row['scan']['ports']:
            raise ValueError(key)
        (args.output / (key+'.bin')).write_bytes(block)
        (args.output / (key+'.json.gz')).write_bytes(gzip.compress(json.dumps(row).encode(), mtime=0))
        print(key, flush=True)

    cases = [(n, name) for n in (CHECK if args.check else TRAIN) for name in LAYOUTS]
    if args.full:
        cases = [(n, 'base') for n in FULL]
    with ThreadPoolExecutor(args.jobs) as pool:
        list(pool.map(run, cases))


if __name__ == '__main__':
    main()
