"""Retain foreground work from a third hunt and only position hashes from the strikes."""
import argparse
import gzip
import json
from pathlib import Path
import shutil
import struct
import tempfile

import recover_active_follow as follow
from recover_november_costs import capture, HOST, SHA, SCRIPTS
from recover_live_strike import position


def prefix(rows):
    helpers = [i for i, e in enumerate(rows) if e[0] == 44 and e[8] in (37642, 37644)]
    last = helpers[38]
    end = next(i for i in range(last, len(rows)) if rows[i][0] == 66 and rows[i][8] == 37602)-1
    if end != 22176 or rows[end][0] != 64 or rows[end][8] != 37640:
        raise ValueError('unexpected route boundary', end)
    return rows[:end]


def foreground(rows):
    work = bytearray()
    for ah, _, _, _, rate, _, requested, _, sp, core, ports, *result in rows:
        if rate != 2000000 or core <= 0:
            raise ValueError('core or rate')
        size = 0
        if ah in (63, 64):
            size, = result
            if size > requested:
                raise ValueError('transfer error')
        if ah == 63:
            if ports[:1] != [[0, 33]]:
                raise ValueError('missing disk read')
            ports = ports[1:]
        cursor = ports[0][0] if ports else 0
        if ports and (not 0 < cursor < core or ports != [[cursor, p] for p in (980, 981)*2]):
            raise ValueError('unexpected cursor I/O')
        work.extend(struct.pack('<BBHII', ah, size, sp, core, cursor))
    return bytes(work)


def acquire(module, folder):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    observer = folder/'services.js'
    observer.write_text(js[:js.index('// Read the host cycle')] +
                        (SCRIPTS/'observe_pursuit_work.js').read_text().replace('50000', '90000') +
                        js[js.index('function flush'):])
    for key in ('hunt2322', 'hunt2321', 'hunt2559'):
        args = dict(before=follow.initial(key), date='11/06/2026', clock='00:00:02')
        clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
        after, output, rows = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
        if clean != after or logs != output:
            raise ValueError(key, 'changed output')
        path = prefix(rows)
        if key == 'hunt2322':
            yield foreground(path)
        else:
            yield bytes.fromhex(SHA(b''.join(struct.pack('<I', position(e)) for e in path)))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--frida-module', type=Path, required=True)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as folder:
        raw = b''.join(acquire(args.frida_module, Path(folder)))
    with args.output.open('xb') as f:
        f.write(gzip.compress(raw, mtime=0))
    print(SHA(raw))
