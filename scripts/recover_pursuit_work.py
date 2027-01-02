"""Capture service work separately from the reference positions for day 309."""
import argparse
import gzip
import json
import shutil
import struct
import tempfile
from pathlib import Path

from recover_november_costs import capture, HOST, SCRIPTS, SHA
from recover_pursuit_rollover import cases, DIGEST

CONTROLS = (0, 50, 10, 24, 39, 11, 37, 43)
ROOT = SCRIPTS.parent / 'internal/qbmaint'
WORK = '28ce89cd0173573231dfabba97a4841c26d693b371fc588acab88a2731ebe0f1'
CHECKS = '2e94b9a598c6b6b977092668cdcc56d6a3d724ac106b6058a9ed7854cfb520a4'


def project(events, prior, count, *, through_lottery=False):
    if len(events) != (61262 if through_lottery else 42146)+6*count:
        raise ValueError('unexpected DOS service count')
    work, positions, samples = bytearray(), bytearray(), []
    for e in events:
        ah, pic, cycles, left, rate, tick, requested, _, sp, core, ports, *result = e
        if rate != 2000000 or core <= 0:
            raise ValueError('invalid core or rate')
        at = (pic+1)*rate-cycles-left
        positions.extend(struct.pack('<I', at))
        if ah == 44 and sp in (37644, 37642):
            samples.append([1 if sp == 37644 else 2, at, tick])
        size = 0
        if ah in (63, 64):
            size, = result
            if size > requested:
                raise ValueError('transfer error')
        if ah == 63:
            if ports[:1] != [[0, 33]]:
                raise ValueError('missing disk read')
            ports = ports[1:]
        cursor = 0
        if ports:
            cursor = ports[0][0]
            if not 0 < cursor < core or ports != [[cursor, p] for p in (980, 981)*2]:
                raise ValueError('unexpected external I/O')
        work.extend(struct.pack('<BBHII', ah, size, sp, core, cursor))
    if samples != prior['samples'][:338 if through_lottery else 331]:
        raise ValueError('changed mobile samples')
    return bytes(work), bytes(positions)


def observe(folder, module):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    js = (js[:js.index('// Read the host cycle')] +
          (SCRIPTS/'observe_pursuit_work.js').read_text() + js[js.index('function flush'):])
    folder.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'work.js'
        observer.write_text(js)
        for key, day, before, _ in cases():
            if key not in {f'mail{n}' for n in CONTROLS}:
                continue
            args = dict(before=before, date='11/05/2026', clock='00:00:02')
            clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
            after, output, events = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
            if clean != after or logs != output:
                raise ValueError(key, 'observer changed DOS output')
            with (folder/f'{key}.json').open('x') as f:
                json.dump([events, {k: SHA(v) for k, v in after.items()}], f)
            print(key, flush=True)


def reduce_runs(folder):
    raw = gzip.decompress((ROOT/'testdata/pursuit_rollover.json.gz').read_bytes())
    if SHA(raw) != DIGEST:
        raise ValueError('changed rollover controls')
    prior = json.loads(raw)
    paths, checks = bytearray(), bytearray()
    for n in CONTROLS:
        key = f'mail{n}'
        events, after = json.loads((folder/f'{key}.json').read_text())
        if after != prior[key]['after']:
            raise ValueError(key, 'changed files')
        work, positions = project(events, prior[key], n)
        (paths if n in (0, 50) else checks).extend(work)
        checks.extend(bytes.fromhex(SHA(positions)))
    return bytes(paths), bytes(checks)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--frida-module', type=Path)
    mode.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        paths, checks = reduce_runs(args.folder)
        for data, name, digest in ((paths, 'pursuit_work', WORK), (checks, 'pursuit_checks', CHECKS)):
            if SHA(data) != digest:
                raise ValueError(name, SHA(data))
            with (args.pack/f'{name}.gz').open('xb') as f:
                f.write(gzip.compress(data, mtime=0))
    else:
        observe(args.folder, args.frida_module.resolve())
