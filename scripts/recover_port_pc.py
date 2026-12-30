"""Count foreground dispatches and BRUN30 free-block loop iterations."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_port_callbacks import FIXTURES, HOST, SHA, acquire, pack

KEY = '14750-60-empty'
DIGEST = '8a4c39a6d67f2e38917b1a2635d0afcad840e35ffbd5d82c680da1de9e97e31f'
# Guest linear addresses for the eight instructions at 9f47..9f55.
LOOP = [631095, 631097, 631100, 631102, 631103, 631105, 631107, 631109]


def compact(row):
    prior = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))[KEY]
    events = row['events']
    if (row['files'] != prior['files'] or len(events) != 6880
            or [e[:5] for e in events] != [e[:5] for e in prior['events']]):
        raise ValueError('changed DOS files or positions')
    work = []
    for key, path in sorted(events[0][5].items(), key=lambda item: int(item[0])):
        count = sum(path[j:j+8] == LOOP for j, pc in enumerate(path) if pc == LOOP[0])
        work.append([int(key), len(path), count])
    return {KEY: dict(files=row['files'], work=work)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        pack(compact(json.loads(args.pack.read_bytes())), args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging')
    row = acquire(host, args.frida_module.resolve(), KEY, 'port_pc')
    with args.output.open('x') as output:
        json.dump(row, output)


if __name__ == '__main__':
    main()
