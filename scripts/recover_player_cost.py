"""Measure individual DOS player and ownership intervals at the November launch."""
import argparse
import json
import shutil
import struct
import tempfile
from pathlib import Path

from recover_deletion_clock import inputs, encode
from recover_november_costs import capture, HOST, SHA, SCRIPTS
from recover_port_callbacks import pack

DIGEST = '0b5e39aef5246d25683d39c01fcd6a8654301d07268c0ec90d6be1ae04d0c200'
EXTRA = (10, 20, 30, 40, 50, 21, 22, 23, 24, 25, 26, 27)


def cases():
    worlds = {}
    for key, day, before, expected in inputs():
        if expected is not None:
            worlds[key] = before
            yield key, day, before, expected
    award = worlds['award_309-309']
    mail = award['YTRMSG.DAT']
    for count in EXTRA:
        yield f'mail{count}', 309, {**award, 'YTRMSG.DAT': mail + mail[258:344]*count}, None

    base = worlds['events_jackpot-309']
    counts = {'sector': 1, 'both': 6, 'other': 6, 'mixed': 13}
    for key in ('planet', 'sector', 'both', 'other', 'killer', 'live', 'dead', 'exp', 'empty', 'mixed'):
        world = bytearray(base['YTDATA.DAT'])

        def put(record, offset, value):
            start = (record-1)*137 + offset
            world[start:start+4] = encode(value)

        if key in ('planet', 'both'):
            put(4052, 73, 4)
        for j in range(counts.get(key, 0)):
            put(152+j, 81, 75)
            put(152+j, 85, 3 if key == 'other' else 4)
        if key in ('killer', 'mixed'):
            put(3, 45, 4)
        if key == 'live':
            put(4, 45, 0)
        if key == 'dead':
            put(4, 41, 308)
        if key == 'exp':
            put(4, 125, struct.unpack('<f', struct.pack('<f', .05))[0])
        if key == 'empty':
            world[411:548] = world[548:685]
        yield key, 309, {**base, 'YTDATA.DAT': bytes(world)}, None


def extract(events, before, after):
    def pos(i):
        _, pic, cycles, left, rate, *_ = events[i]
        if rate != 2000000:
            raise ValueError('unexpected rate')
        return (pic+1)*rate-cycles-left

    timers = [i for i, e in enumerate(events) if e[0] == 44 and e[-1] == 37670]
    end = timers[1]
    reads = [i for i, e in enumerate(events[:end]) if e[0] == 63 and e[6] == 137]
    outer = [i for i in reads if events[i][-1] == 37652][-51:-1]
    if len(outer) != 50 or any(events[i-1][0] != 66 or events[i-1][7] != r*137
                               for r, i in enumerate(outer, 1)):
        raise ValueError('player seeks')
    cleanup = []
    slots = []
    for a, b in zip(outer, outer[1:] + [end]):
        slots.append(pos(b)-pos(a))
        nested = [i for i in reads if a < i < b and events[i][-1] == 37626]
        if not nested:
            continue
        if cleanup or len(nested) != 3152:
            raise ValueError('ownership scan')
        # Two player rereads surround 100 planets, then sectors and references.
        planet, reread, sector, last, refs = (nested[i] for i in (1, 101, 102, 3101, 3102))
        def writes(lo, hi):
            return sum(e[0] == 64 and e[6] == 137 for e in events[lo:hi])
        cleanup = [pos(reread)-pos(planet), pos(last)-pos(sector), pos(refs)-pos(last),
                   pos(b)-pos(refs), writes(planet, reread), writes(sector, refs), writes(refs, b)]
    samples = [[1 if e[-1] == 37644 else 2, pos(i), e[5]] for i, e in enumerate(events)
               if e[0] == 44 and e[-1] in (37644, 37642)]
    if not samples or samples[-1][0] != 2:
        raise ValueError('missing score read')
    return dict(start=pos(outer[0]), slots=slots, cleanup=cleanup, samples=samples[:-1],
                before={k: SHA(v) for k, v in before.items()}, after=after)


def acquire(folder, module, *, controls=cases, project=extract):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS / 'observe_november_cost.js').read_text()
    js = js.replace('if(ah<42||ah>45)return;', '').replace('>=3000', '>=90000')
    js = js.replace('0x46c).readU32()]', '0x46c).readU32(),registers.add(4).readU16(),'
                    'registers.add(8).readU16(),registers.add(16).readU16()]')
    folder.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'all.js'
        observer.write_text(js)
        for key, day, before, expected in controls():
            args = dict(before=before, date=f'11/{day-304:02d}/2026', clock='00:00:02')
            clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
            if expected is not None and clean != expected:
                raise ValueError(key, 'prior files changed')
            after, output, events = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
            if clean != after or logs != output:
                raise ValueError(key, 'observer changed DOS output')
            row = project(events, before, {k: SHA(v) for k, v in after.items()})
            with (folder/f'{key}.json').open('x') as f:
                json.dump(row, f)
            print(key, flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument('--frida-module', type=Path)
    group.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        rows = {k: json.loads((args.pack/f'{k}.json').read_text()) for k, *_ in cases()}
        pack(rows, args.output, DIGEST)
    else:
        acquire(args.output, args.frida_module.resolve())
