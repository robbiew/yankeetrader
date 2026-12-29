"""Repeat the November normal-core, string and IRQ0 observations."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_port_callbacks import FIXTURES, HOST, SHA, acquire, pack

MODES = {
    '11011-60-base': 'transfer_ops',
    '14750-60-empty': 'transfer_ops', '10000-37-half': 'transfer_ops',
    '12177-51-empty': 'transfer_paths', '14555-58-mixed': 'transfer_paths',
}
DIGEST = 'bd3445e4441689cce141838b3c703d081cd414467740c0d74ee841f486d4ab1c'


def compact(key, row, resume):
    events = row['events']
    rate = int(key.split('-')[0])
    if len(events) != 6880 or len(row['files']) != 6 or len(events[0]) != 6:
        raise ValueError(('incomplete paths', key))
    if key in resume:
        old = resume[key]
        if row['files'] != old['files'] or any(a[:5] != b[:5] for a, b in
                                                zip(events, old['events'], strict=True)):
            raise ValueError(('changed baseline', key))
    positions = [(e[1]+1)*rate-e[2]-e[3] for e in events]
    paths = events[0][5]
    if len(paths) != 3996:
        raise ValueError(('intervals', key))
    work = []
    for j, path in enumerate(paths):
        i, runs, interrupts = path[:3]
        if (i != 886+6*(j//4)+j%4 or not runs or events[i][4] != rate
                or events[i][0] != (66, 64, 66, 63)[j%4]):
            raise ValueError(('call', key, j))
        # Normal core post-decrements even at zero. Exclude this final
        # check, preserving work completed beyond the available grant.
        prefix = [0]
        for start, left, end, rest in runs:
            prefix.append(prefix[-1]+start+left-end-rest-int(end < 0))
        if interrupts and [r[0] for r in interrupts] != [8, 28, -1, -1]:
            raise ValueError(('IRQ nesting', key, i))
        irq = [(tick+1)*rate-c-l for _, tick, c, l in interrupts]
        spans = []
        if MODES[key] == 'transfer_ops':
            for op, index, start, before, cx, after in path[3]:
                if op == 21 and before != after:
                    if start != runs[index][0] or cx != 25 or before-after != 24:
                        raise ValueError(('string operation', key, i))
                    spans.append(prefix[index]+start-before)
        work.append(dict(cost=prefix[-1], irq=irq, spans=spans))
    if key == '11011-60-base':
        old = json.loads(gzip.decompress((FIXTURES / 'port_irq.json.gz').read_bytes()))['11011-base']
        if positions != old['positions'] or row['files'] != old['files']:
            raise ValueError('changed interrupt control')
        seek = paths[(1408-886)//6*4]
        if seek[0] != 1408 or seek[1][:2] != [[15, 2465, -1, 2465], [7, 2457, 6, 2457]]:
            raise ValueError('changed last seek instruction')
    return dict(files=row['files'], positions=positions, paths=work)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    choice = parser.add_mutually_exclusive_group()
    choice.add_argument('--case', choices=MODES)
    choice.add_argument('--pack', type=Path)
    args = parser.parse_args()
    resume = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))
    if args.pack:
        rows = {k: compact(k, json.loads((args.pack / f'{k}-{MODES[k]}.json').read_bytes()),
                           resume) for k in MODES}
        pack(rows, args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir(exist_ok=True)
    for key in MODES:
        if args.case and args.case != key:
            continue
        row = acquire(host, args.frida_module.resolve(), key, MODES[key])
        compact(key, row, resume)
        with (args.output / f'{key}-{MODES[key]}.json').open('x') as out:
            json.dump(row, out)
        print(key, flush=True)


if __name__ == '__main__':
    main()
