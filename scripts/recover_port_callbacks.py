"""Repeat the November startup and queue-entry observations on the pinned host."""
import argparse
import gzip
import json
from pathlib import Path
import shutil
import tempfile

from recover_active_civil import FIXTURES
from recover_november_costs import capture, HOST, SHA, SCRIPTS
from recover_port_resume import inventory
from recover_port_queue import collect as collect_heads

CALLBACKS = ('14750-60-empty', '13311-54-quarter', '13312-54-quarter', '10000-37-half')
HELD = ('15000-52-empty', '14625-55-quarter')
MOUNTS = tuple(f'15000-{length}-empty' for length in range(51, 57)) + ('14875-49-mixed',)
HELD_DIGEST = '1881989d3764dc8270be793e445cd53d768cfdf84c1a7353296a53867935283c'
OBSERVED = '6a83f096b210550a1c3d70576535699ac507fe79de1954e2a06162d7cfeeb2bb'


def acquire(host, module, key, mode, *, layout=inventory):
    rate, length, name = key.split('-')
    before = layout(name)
    args = host, module, int(rate), int(length)
    files, logs, _ = capture(*args, 'clean', before=before)
    with tempfile.TemporaryDirectory() as scratch:
        observer = Path(scratch) / 'observer.js'
        observer.write_bytes((SCRIPTS / 'observe_port_transfer.js').read_bytes()
                             + (SCRIPTS / ('observe_'+mode+'.js')).read_bytes())
        after, output, events = capture(*args, 'frida', before=before, observer=observer)
    if files != after or logs != output or len(events) != 6880:
        raise ValueError(('changed DOS output or call count', key))
    return dict(events=events, files={k: SHA(v) for k, v in files.items()})


def compact(key, row, resume, queue, mode):
    rate = int(key.split('-')[0])
    events = row['events']
    old = next(v for k, v in resume.items() if k.startswith(str(rate)+'-'))
    if len(events) != 6880 or len(row['files']) != 6:
        raise ValueError(key)
    ref = resume.get(key, queue.get(key))
    if ref and row['files'] != ref['files']:
        raise ValueError(('changed files', key))
    positions, entries = [], []
    for i, (e, prev) in enumerate(zip(events, old['events'])):
        if e[4] != rate or e[0] != prev[0]:
            raise ValueError(('call order', key, i))
        positions.append((e[1]+1)*rate-e[2]-e[3])
        if mode == "port_callbacks":
            if i >= 884 and (i-884) % 6 in (3, 5):
                if len(e) != 15 or e[:10] != prev[:10] or not e[10]:
                    raise ValueError(('transfer', key, i))
                entries.append(dict(nodes=[dict(handler=h, arg=a, time=t) for h, a, t in e[10]],
                                    done=e[11], lines=e[12], interval=e[13], frame=e[14]))
            elif e != prev:
                raise ValueError(('call', key, i))
    if ref and 'positions' in ref and positions != ref['positions']:
        raise ValueError(('changed positions', key))
    if key in resume and positions != [(e[1]+1)*rate-e[2]-e[3] for e in old['events']]:
        raise ValueError(('changed baseline', key))
    if mode == "port_callbacks":
        return dict(entries=entries, files=row['files'])
    # Host queue polls can repeat. Keep every I/O call and its counters.
    writes = [x for x in events[8][5:] if x[0] in (1, 2)]
    if len(writes) != 216 or any(len(x) != 8 or x[0] != 1 for x in writes):
        raise ValueError(('startup writes', key))
    return dict(writes=writes, positions=positions, files=row['files'])


def pack(rows, path, expected=OBSERVED):
    data = json.dumps(rows, sort_keys=True, separators=(',', ':')).encode()
    if SHA(data) != expected:
        raise ValueError(('different observations', SHA(data)))
    with path.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as out:
        out.write(data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument('--case', choices=CALLBACKS+HELD+MOUNTS)
    parser.add_argument('--held', action='store_true', help='use the independent deadline checks')
    selection.add_argument('--pack', type=Path)
    args = parser.parse_args()
    resume, queue = [json.loads(gzip.decompress((FIXTURES / (k+'.json.gz')).read_bytes()))
                     for k in ('resume', 'queue')]
    if not args.pack:
        host = shutil.which('dosbox-staging')
        if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
            raise RuntimeError('expected pinned DOSBox Staging and Frida module')
        args.output.mkdir(exist_ok=True)
    rows = {}
    cases = HELD if args.held else CALLBACKS+MOUNTS
    if args.case and args.case not in cases:
        parser.error('case outside the selected set')
    for key in cases:
        if not args.pack and args.case not in (None, key):
            continue
        mode = 'port_callbacks' if args.held or key in CALLBACKS else 'mount_io'
        if args.held:
            name = key+'-heads.json'
            if args.pack:
                heads = json.loads((args.pack / name).read_bytes())
            else:
                rate, length, stock = key.split('-')
                heads = collect_heads(host, args.frida_module.resolve(), int(rate), int(length),
                                      stock, True, resume[key])
        name = key+'-'+mode+'.json'
        if args.pack:
            rows[key] = compact(key, json.loads((args.pack / name).read_bytes()), resume, queue, mode)
            if args.held:
                if heads['files'] != rows[key]['files'] or heads['before'] != resume[key]['before']:
                    raise ValueError(('changed held output', key))
                rows[key]['heads'] = heads['heads']
        else:
            row = acquire(host, args.frida_module.resolve(), key, mode)
            compact(key, row, resume, queue, mode)
            with (args.output / name).open('x') as out:
                json.dump(row, out)
            if args.held:
                with (args.output / (key+'-heads.json')).open('x') as out:
                    json.dump(heads, out)
            print(key, flush=True)
    if args.pack:
        pack(rows, args.output, HELD_DIGEST if args.held else OBSERVED)


if __name__ == '__main__':
    main()
