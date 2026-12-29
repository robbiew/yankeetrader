"""Repeat pinned November launch and scanline controls in disposable worlds."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_port_callbacks import FIXTURES, HOST, SHA, acquire, compact, pack

CASES = {
    '15000-52-empty': 'boot', '14750-60-empty': 'boot', '13311-54-quarter': 'boot',
    '14237-45-empty': 'tail', '11010-60-empty': 'tail',
    '13177-43-empty': 'boot', '14444-61-empty': 'boot',
    '11750-40-quarter': 'port_callbacks', '14875-48-mixed': 'port_callbacks',
}
DIGEST = '7f1d4ee5907c7e347f2ca0ed8210d3787c09840be4308584ecce7c77ef9c5c44'


def reduce_trace(key, row, resume):
    mode = CASES[key]
    if mode == 'port_callbacks':
        return compact(key, row, resume, {}, mode)
    rate = int(key.split('-')[0])
    events = row['events']
    if len(events) != 6880 or len(row['files']) != 6 or any(e[4] != rate for e in events):
        raise ValueError(key)
    io = events[0][5]
    if not io or any(len(x) != 8 or x[1] not in (1, 2) for x in io):
        raise ValueError(('incomplete startup trace', key))
    positions = [(e[1]+1)*rate-e[2]-e[3] for e in events]
    if key in resume:
        old = resume[key]
        if row['files'] != old['files'] or positions != [
                (e[1]+1)*rate-e[2]-e[3] for e in old['events']]:
            raise ValueError(('changed baseline', key))
    return dict(positions=positions[:123], writes=io, files=row['files'])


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
        rows = {k: reduce_trace(k, json.loads((args.pack / f'{k}-{mode}.json').read_bytes()), resume)
                for k, mode in CASES.items()}
        pack(rows, args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir(exist_ok=True)
    for key, mode in CASES.items():
        if args.case and args.case != key:
            continue
        row = acquire(host, args.frida_module.resolve(), key, mode)
        reduce_trace(key, row, resume)
        with (args.output / f'{key}-{mode}.json').open('x') as out:
            json.dump(row, out)
        print(key, flush=True)


if __name__ == '__main__':
    main()
