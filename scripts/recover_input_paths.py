"""Pair clean and observed November launches after changing one input file."""
import argparse
import gzip
import json
import shutil
from pathlib import Path
from tempfile import TemporaryDirectory

from recover_november_costs import SCRIPTS, SHA, capture
from recover_port_callbacks import FIXTURES, HOST, pack
from recover_port_resume import inventory

KEYS = ('n12', 't200', 'r1', 'r2', 'r3', 'r4', 'r5', 'r6')
DIGEST = '177022dce5e5106f72730c47838657b619b8b0f66f655277c1c7f9f5198967b8'


def variant(key):
    files = inventory('base')
    if key == 'n12':
        files['YTNAME.DAT'] = b'A'*12 + b',Dummy,Dummy,Dummy\r\n\x1a'
    elif key == 't200':
        files['YTNEWS.DAT'] = files['YTNEWS.DAT'][:-1] + b'X'*200 + b'\r\n\x1a'
    elif key in KEYS:
        files['YTRMSG.DAT'] += files['YTRMSG.DAT'][:86]*int(key[1:])
    else:
        raise ValueError(key)
    return files


def observer():
    # Stop at the ninth clock call instead of relying on absolute indices.
    launch = (SCRIPTS/'observe_launch_io.js').read_text()
    ops = (SCRIPTS/'observe_setup_ops.js').read_text()
    for old, new in [
            ('i >= 122 && (i < 884 || (i <= 6878 && (i-884)%6 < 2))', 'i >= 122 && clocks < 9'),
            ('i === 6879', 'clocks === 9'), (' || row[0]>=884', '')]:
        if ops.count(old) != 1:
            raise ValueError('setup observer changed')
        ops = ops.replace(old, new)
    return launch + '\nconst left=address(0x4349f0);\n' + ops


def acquire(host, module, key):
    before = variant(key)
    files, log, _ = capture(host, None, 14750, 60, 'clean', before=before)
    with TemporaryDirectory() as temp:
        js = Path(temp)/'obs.js'
        js.write_text(observer())
        observed, other, events = capture(host, module, 14750, 60, 'frida', before=before, observer=js)
    if observed != files or other != log:
        raise ValueError(('changed DOS output', key))
    ports = files['YTDATA.DAT'][3051*137:4051*137]
    return dict(events=events, files={k: SHA(v) for k, v in files.items()},
                ports=SHA(ports), last=ports[-137:].hex())


def read_controls(folder):
    old = json.loads(gzip.decompress((FIXTURES/'launch_io.json.gz').read_bytes()))['headers']['884']
    rows = {}
    for key in KEYS:
        row = json.loads((folder/f'{key}.json').read_bytes())
        events = row.pop('events')
        added = int(key[1:]) if key.startswith('r') else 0
        start = 884 + 4*added
        paths = events[0][5]
        headers = old[:-14] + [5]*(3*added) + old[-14:-1] + [old[-1]-18*added]
        if (set(row['files']) != set(variant(key)) or any(e[4] != 14750 for e in events)
                or events[start][7] != headers
                or [p[0] for p in paths] != list(range(122, start)) or any(p[3] for p in paths)
                or [e[0] for e in events[start:]] != [42, 44, 66, 64, 66, 63]*999 + [42, 44]):
            raise ValueError(('unexpected launch', key))
        sites = []
        for i in range(start, len(events), 6):
            group = events[i:i+3]
            if any(e[6] != 0xfc56 for e in group):
                raise ValueError(('heap end', key, i))
            sites.append([e[5] for e in group])
        rows[key] = dict(row, sites=sites, positions=[(e[1]+1)*14750-e[2]-e[3] for e in events],
                         work=[[events[i][0], cost] for i, cost, *_ in paths])
    return rows


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        pack(read_controls(args.pack), args.output, DIGEST)
    else:
        host = shutil.which('dosbox-staging')
        if not host or SHA(Path(host).read_bytes()) != HOST:
            parser.error('expected pinned DOSBox Staging')
        args.output.mkdir(exist_ok=True)
        for key in KEYS:
            result = acquire(host, args.frida_module.resolve(), key)
            with (args.output/f'{key}.json').open('x') as out:
                json.dump(result, out)
