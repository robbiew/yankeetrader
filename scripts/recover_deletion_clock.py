"""Compare clean DOS deletion runs with a read-only DOS clock observer."""
import argparse
import base64
import gzip
import json
import shutil
import struct
import tempfile
from pathlib import Path

from recover_active_chain import encode
from recover_november_costs import capture, HOST, SHA, SCRIPTS
from recover_port_callbacks import FIXTURES, pack

HOLDS = (25, 2000, 3500, 5000, 5100, 5200)
SOURCES = ('deletion_base', 'deletion_short', 'deletion_long', 'events_short',
           'events_long', 'purge_short', 'purge_long', 'events_pair',
           'events_jackpot', 'award_309', 'award_310')
DIGEST = '40191773ef95638b6025566d05c75f14f478b0596e6ea6e039325dece5893fb6'


def files(row):
    return {k: base64.b64decode(v) for k, v in row.items()}


def inputs():
    for name in SOURCES:
        with gzip.open(FIXTURES / f'{name}.json.gz') as f:
            for day, row in json.load(f).items():
                yield f'{name}-{day}', int(day), files(row['before']), files(row['after'])
                if name != 'events_jackpot' or day != '309':
                    continue
                for strength in HOLDS:
                    before = files(row['before'])
                    world = bytearray(before['YTDATA.DAT'])
                    world[198:202] = encode(strength)
                    if strength == 5000:
                        world[399:403] = encode(struct.unpack("<f", struct.pack("<f", .01))[0])
                    elif strength == 5100:
                        before['YTRMSG.DAT'] = b''
                    elif strength == 5200:
                        before['YTRMSG.DAT'] += before['YTRMSG.DAT'][:258]
                    before['YTDATA.DAT'] = bytes(world)
                    yield f'fleet-{strength}', 309, before, None


def observe(host, module, day, before, expected):
    args = dict(before=before, date=f'11/{day-304:02d}/2026', clock='00:00:02')
    clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
    if expected is not None and clean != expected:
        raise ValueError('prior DOS world differs')
    # Append SP to distinguish the two helper families from other TIME calls.
    js = (SCRIPTS / 'observe_november_cost.js').read_text()
    needle = 'add(0x46c).readU32()]'
    if js.count(needle) != 1:
        raise ValueError('clock observer changed')
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder)/'clock.js'
        path.write_text(js.replace(needle, 'add(0x46c).readU32(),registers.add(16).readU16()]'))
        after, output, events = capture(host, module, 2000000, 60, 'frida', observer=path, **args)
    if clean != after or logs != output:
        raise ValueError('observed DOS run changed files or logs')
    production = []
    samples = []
    for ah, pic, cycles, left, rate, tick, sp in events:
        if ah == 44 and sp == 37670 and not samples:
            production.append((pic+1)*rate-cycles-left)
        if ah != 44 or sp not in (37644, 37642):
            continue
        if rate != 2000000:
            raise ValueError('unexpected cycle rate')
        samples.append([1 if sp == 37644 else 2, (pic+1)*rate-cycles-left, tick])
    # The final score TIME uses the same stack depth as family two.
    if not samples or samples[-1][0] != 2:
        raise ValueError('missing score clock')
    # SP 37670 covers startup, 1000 ports and then occupied planets.
    if len(production) not in (1004, 1005):
        raise ValueError('unexpected economy scan')
    return dict(first_port=production[1], samples=samples[:-1], score=samples[-1],
                before={k: SHA(v) for k, v in before.items()},
                after={k: SHA(v) for k, v in after.items()})


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--frida-module', type=Path)
    mode.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        rows = {key: json.loads((args.pack/f'{key}.json').read_text()) for key, *_ in inputs()}
        pack(rows, args.output, DIGEST)
    else:
        host = shutil.which('dosbox-staging')
        if not host or SHA(Path(host).read_bytes()) != HOST:
            parser.error('requires pinned DOSBox Staging')
        args.output.mkdir(exist_ok=True)
        for key, day, before, expected in inputs():
            data = observe(host, args.frida_module.resolve(), day, before, expected)
            with (args.output / f'{key}.json').open('x') as f:
                json.dump(data, f)
            print(key, len(data['samples']), flush=True)
