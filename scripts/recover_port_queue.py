"""Isolate November MOUNT length and PIC queue allocation on the pinned host."""
import argparse
import gzip
import json
import math
import struct
from pathlib import Path
import shutil
import tempfile

from recover_november_costs import capture, HOST, SHA, SCRIPTS
from recover_port_resume import inventory, validate_trace
from recover_active_civil import FIXTURES

# Use the same rate, inventory and launch sequence as each prior resume case.
MOUNTS = [(10000, 58), (13311, 38), (13312, 37), (14600, 43),
          (14875, 49), (14950, 52), (15000, 53)]
EXTRA = [(10000, 66), (10000, 67), (13311, 36), (13311, 37), (13312, 36), (14625, 39), (14625, 40),
         (14600, 38), (14600, 39), (14600, 54), (14600, 55),
         (11750, 36), (11750, 65), (12999, 36), (13000, 36), (15000, 55)]
SPLITS = (14750, 13311, 13312, 10000)
# Pin the canonical observations independently of gzip implementation.
OBSERVED = 'e762cadfdeefe50a4c6198bb704b0e476d7e176697c5e5b9fed5358ccd6b0755'


def collect(host, module, rate, length, name, split, prior):
    before = inventory(name)
    files, logs, _ = capture(host, module, rate, length, 'clean', before=before)
    with tempfile.TemporaryDirectory() as scratch:
        observer = Path(scratch) / 'queue.js'
        if split:
            observer.write_bytes((SCRIPTS / 'observe_port_transfer.js').read_bytes()
                                 + (SCRIPTS / 'observe_port_queue.js').read_bytes())
        else:
            observer = SCRIPTS / 'observe_port_transfer.js'
        after, output, events = capture(host, module, rate, length, 'frida',
                                        before=before, observer=observer)
    if files != after or logs != output or len(events) != 6880:
        raise ValueError('paired DOS output or call count')
    hashes = {k: SHA(v) for k, v in files.items()}
    if any(e[4] != rate or e[0] != old[0] for e, old in zip(events, prior['events'])):
        raise ValueError('rate or DOS call order')
    if SHA(before['YTDATA.DAT']) != prior['before']:
        raise ValueError('inventory changed')
    if split:
        return extract(rate, events, hashes, prior)
    return dict(files=hashes, before=prior['before'],
                positions=[(e[1]+1)*rate-e[2]-e[3] for e in events])


def extract(rate, events, hashes, prior):
    if hashes != prior['files']:
        raise ValueError('changed files')
    rows = []
    for i, (e, old) in enumerate(zip(events, prior['events'])):
        if i >= 884 and (i-884) % 6 in (3, 5):
            if len(e) < 19 or any(not isinstance(v, str) or len(bytes.fromhex(v)) != 8
                                  for v in e[-2:]):
                raise ValueError(('missing queue heads', i))
            # The host can poll a spent budget repeatedly. Preserve
            # entry, debit and successful dispatch equality independently.
            if e[:10] != old[:10] or e[-9:-2] != old[-7:]:
                raise ValueError(('changed transfer', i))
            rows.append(e[-2:])
            del e[-2:]
        elif e != old:
            raise ValueError(('changed call', i))
    validate_trace(events, rate)
    return dict(heads=rows, files=hashes, before=prior['before'])


def validate_case(row, rate, split, prior):
    if row.get('before') != prior['before']:
        raise ValueError('unknown inventory')
    files = row.get('files')
    if (not isinstance(files, dict) or files.keys() != prior['files'].keys() or
            any(len(h) != 64 or bytes.fromhex(h).hex() != h for h in files.values())):
        raise ValueError('file digests')
    if not split:
        p = row.get('positions')
        if (not isinstance(p, list) or len(p) != 6880 or
                any(type(x) is not int for x in p) or
                not 0 < p[0] < p[-1] < rate*2000 or
                any(b <= a for a, b in zip(p, p[1:]))):
            raise ValueError('mount positions')
        return
    heads = row.get('heads')
    if files != prior['files'] or not isinstance(heads, list) or len(heads) != 1998:
        raise ValueError('queue control')
    for i, pair in enumerate(heads):
        if not isinstance(pair, list) or len(pair) != 2:
            raise ValueError(('head pair', i))
        for raw in pair:
            if (not isinstance(raw, str) or len(raw) != 16 or len(bytes.fromhex(raw)) != 8
                    or not math.isfinite(struct.unpack('<d', bytes.fromhex(raw))[0])):
                raise ValueError(('event time', i))


def pack(rows, path):
    data = json.dumps(rows, sort_keys=True, separators=(',', ':')).encode()
    if SHA(data) != OBSERVED:
        raise ValueError('observations differ from frozen controls')
    with path.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as out:
        out.write(data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    parser.add_argument('--rate', type=int)
    parser.add_argument('--split', action='store_true')
    parser.add_argument('--length', type=int)
    parser.add_argument('--pack', type=Path)
    args = parser.parse_args()
    runs = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))
    controls = {int(key[:5]): (int(key.split('-')[1]), key.split('-')[2], row)
                for key, row in runs.items()}
    cases = [(n, length, False) for n, first in MOUNTS for length in (first, first+1)]
    cases += [(n, length, False) for n, length in EXTRA]
    cases += [(n, controls[n][0], True) for n in SPLITS]
    rows = {}
    if not args.pack:
        if not any(split == args.split and args.rate in (None, n) and
                   args.length in (None, length) for n, length, split in cases):
            parser.error('no matching control')
        host = shutil.which('dosbox-staging')
        if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
            raise RuntimeError('expected pinned DOSBox Staging and Frida module')
        args.output.mkdir(exist_ok=True)
    for n, length, split in cases:
        _, name, prior = controls[n]
        key = f'{n}-{length}-{name}'
        if args.pack:
            rows[key] = json.loads((args.pack / (key+'.json')).read_bytes())
            validate_case(rows[key], n, split, prior)
        elif args.split == split and args.rate in (None, n) and args.length in (None, length):
            path = args.output / (key+'.json')
            if path.exists():
                raise FileExistsError(path)
            row = collect(host, args.frida_module.resolve(), n, length, name, split, prior)
            validate_case(row, n, split, prior)
            with path.open('x') as out:
                json.dump(row, out)
            print(key, flush=True)
    if args.pack:
        pack(rows, args.output)


if __name__ == '__main__':
    main()
