"""Collect separate decoder and byte-I/O charges for the November launch."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_port_callbacks import FIXTURES, HOST, SHA, acquire, pack

CASES = ('14750-60-empty', '13311-54-quarter', '10000-37-half', '14625-55-quarter',
         '14875-48-mixed', '11750-40-quarter', '13312-54-quarter', '15000-52-empty')
DIGEST = '4a6c086ad5e28bab15856d36f6a43ade4e47e342a026f2d04782ff05fadac0fe'


def compact(key, row, ref):
    events = row['events']
    if len(events) != 6880 or row['files'] != ref['files'] or len(events[0]) != 6:
        raise ValueError(('changed DOS output', key))
    work = events[0][5]
    if len(work) != 6755:
        raise ValueError(('missing costs', key))
    for i, (actual, prior) in enumerate(zip(events, ref['events'], strict=True)):
        if actual[:5] != prior[:5]:
            raise ValueError(('changed DOS entry', key, i))
        if 122 <= i < 6877:
            fn, count, core, io = work[i-122]
            if fn != actual[0] or not 0 <= count <= 137 or core <= 0 or io < 0:
                raise ValueError(('invalid guest work', key, i))
    return dict(files=row['files'], work=work)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    choice = parser.add_mutually_exclusive_group()
    choice.add_argument('--case', choices=CASES)
    choice.add_argument('--pack', type=Path)
    args = parser.parse_args()
    resume = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))
    if args.pack:
        rows = {k: compact(k, json.loads((args.pack / f'{k}-guest_cost.json').read_bytes()),
                           resume[k]) for k in CASES}
        pack(rows, args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir(exist_ok=True)
    for key in CASES:
        if args.case and args.case != key:
            continue
        row = acquire(host, args.frida_module.resolve(), key, 'guest_cost')
        compact(key, row, resume[key])
        with (args.output / f'{key}-guest_cost.json').open('x') as out:
            json.dump(row, out)
        print(key, flush=True)


if __name__ == '__main__':
    main()
