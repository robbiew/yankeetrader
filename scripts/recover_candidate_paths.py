"""Audit day-309 decoder exits and native candidate paths against retained DOS runs."""
import argparse
import gzip
import json
from pathlib import Path
import shutil
import tempfile

from recover_pursuit_work import CONTROLS, ROOT, SCRIPTS, HOST, SHA, capture, cases


def acquire(folder, module, dispatch, terminal=False):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    js = (js[:js.index('// Read the host cycle')] +
          (SCRIPTS/'observe_pursuit_work.js').read_text() +
          f'\nconst terminal = {json.dumps(terminal)};const observeDispatch = {json.dumps(dispatch)};\n' +
          (SCRIPTS/'observe_candidate_paths.js').read_text() + js[js.index('function flush'):])
    folder.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'candidate.js'
        observer.write_text(js)
        for key, _, before, _ in cases():
            if key not in {f'mail{n}' for n in ((0, 50) if terminal else (0,) if dispatch else CONTROLS)}:
                continue
            prefix = 'terminal-' if terminal else 'dispatch-' if dispatch else ''
            target = folder/f'{prefix}{key}.json'
            if target.exists():
                raise FileExistsError(target)
            args = dict(before=before, date='11/05/2026', clock='00:00:02')
            clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
            after, output, events = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
            if clean != after or logs != output:
                raise ValueError(key, 'observer changed DOS output')
            with target.open('x') as f:
                json.dump([events, {k: SHA(v) for k, v in after.items()}], f)
            print(target.name, flush=True)


def overhead(e):
    # A negative final decrement costs one cycle unless the whole
    # millisecond is exhausted. Bit 6 marks a restart before cursor I/O.
    grants, *interrupts = e[11 + (e[0] in (63, 64)):]
    cursor = e[10][-1][0] if e[10] and e[10][-1][1] == 981 else 0
    spent = failed = before = 0
    for start, left, depth, end, final_left in grants:
        if end < -1 or left != final_left:
            raise ValueError('unexpected decoder exit')
        spent += min(start+left, start-end)
        if end < 0 and left:
            failed += 1
            if spent <= cursor:
                before += 1
    if spent != e[9] or failed >= 64 or before > 1:
        raise ValueError('decoder accounting')
    if interrupts:
        if [x[:2] for x in interrupts] != [['irq', 8], ['irq', 28]] or not any(g[2] for g in grants):
            raise ValueError('unexpected IRQ nesting')
        if cursor and cursor < 1480:
            raise ValueError('IRQ after cursor')
    return failed | before << 6 | bool(interrupts) << 7


def reduce_runs(folder):
    from recover_pursuit_rollover import DIGEST
    from recover_pursuit_work import project, CHECKS, WORK
    raw = gzip.decompress((ROOT/'testdata/pursuit_rollover.json.gz').read_bytes())
    if SHA(raw) != DIGEST:
        raise ValueError('changed rollover observations')
    prior = json.loads(raw)
    paths, checks = bytearray(), bytearray()
    controls = {}
    for n in CONTROLS:
        key = f'mail{n}'
        events, after = json.loads((folder/f'{key}.json').read_text())
        if after != prior[key]['after']:
            raise ValueError(key, 'changed files')
        stripped = [e[:11+(e[0] in (63, 64))] for e in events]
        work, positions = project(stripped, prior[key], n)
        (paths if n in (0, 50) else checks).extend(work)
        checks.extend(bytes.fromhex(SHA(positions)))
        indices = [i for i, e in enumerate(events) if e[0] == 44 and e[8] in (37644, 37642)]
        mobile = events[indices[0]:indices[-1]+1]
        overheads = bytes(map(overhead, mobile))
        if sum(x >> 7 for x in overheads) != 1:
            raise ValueError('expected one IRQ0')
        candidates = []
        # A candidate follows a fallback TIME or a rejected draw.
        for prev, a in zip(indices, indices[1:-1]):
            if a-prev in (1, 3) and events[a+1][0] == 66:
                seek = events[a+1]
                record, rem = divmod(65536*seek[6]+seek[7], 137)
                if seek[0] != 66 or rem or not 51 <= record <= 3050:
                    raise ValueError('candidate record')
                candidates.append(record-50)
        controls[key] = dict(exits=overheads.hex(), candidates=candidates)
        if len(candidates) != 306:
            raise ValueError('candidate count', len(candidates))
        if n in (0, 50):
            samples = dispatch_rows(folder, key, events, after, 'terminal', 8)
            if n == 0:
                samples.extend(dispatch_rows(folder, key, events, after, 'dispatch', 36))
            controls[key]['dispatch'] = sorted(samples)
    if SHA(paths) != WORK or SHA(checks) != CHECKS:
        raise ValueError('service work or positions changed')
    return controls


def dispatch_rows(folder, key, base, expected, prefix, count):
    dispatch, after = json.loads((folder/f'{prefix}-{key}.json').read_text())
    if after != expected or len(dispatch) != len(base):
        raise ValueError('changed dispatch run')
    samples = []
    for i, e in enumerate(dispatch):
        if len(e) > 11 and isinstance(e[11], dict):
            site = e.pop(11)
            pc = site['pc']
            extra = sum(start-end for _, _, start, end in site['ops'])
            if len(pc)+extra != e[9]-(overhead(e) & 63):
                raise ValueError('dispatch and REP mismatch', i)
            samples.append([i, len(pc), extra, pc.count(0x4dea), pc.count(0x9b707)])
        if e != base[i]:
            raise ValueError('observer changed service', i)
    if len(samples) != count:
        raise ValueError('incomplete instruction samples')
    return samples


if __name__ == '__main__':
    from recover_port_callbacks import pack
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--frida-module', type=Path)
    mode.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        controls = reduce_runs(args.folder)
        pack(controls, args.pack/'candidate_paths.json.gz', '135321285c196b6997650e755ef567f308dde6284dd9a4133947a1b46487b3a1')
        exits = bytes.fromhex(controls['mail0']['exits'])
        with (args.pack/'mobile_exits.gz').open('xb') as f:
            f.write(gzip.compress(exits, mtime=0))
    else:
        acquire(args.folder, args.frida_module.resolve(), True, True)
        for mode in (True, False):
            acquire(args.folder, args.frida_module.resolve(), mode)
