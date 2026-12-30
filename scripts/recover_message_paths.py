"""Trace November message loops and slower scans on the pinned DOS host."""
import argparse
import gzip
import json
import shutil
import struct
from pathlib import Path
from tempfile import TemporaryDirectory

from recover_guest_paths import normalize
from recover_port_callbacks import FIXTURES, HOST, pack
from recover_november_costs import SCRIPTS, SHA, capture
from recover_port_resume import inventory

CLOCKS = [5613, 5739, 5859, 5979, 6099, 6225, 6345, 6465, 6573, 6693, 6819]


KEYS = ([f'14750-{count}-original' for count in range(2, 9)]
        + [f'14750-{count}-{text}' for count in (2, 5, 8) for text in ('blank', 'full')]
        + ['6000-2-original', '6000-5-blank', '6250-8-blank', '6500-5-full',
           '6750-8-full', '7000-3-original']
        + [f'{n}-2-loader' for n in (6450, 6475, 6525, 6465, 6490, 6510)])
DIGEST = '7e03a1bce668ba9c12374f52b7da68680010a1576fe86c2643b3dd5b857a0059'


def variant(key):
    if key not in KEYS:
        raise ValueError(key)
    rate, count, text = key.split('-')
    before = inventory('base')
    buf = bytearray(before['YTRMSG.DAT'])
    buf.extend(buf[:86]*(int(count)-2))
    if text not in ('original', 'loader'):
        for j in range(int(count)):
            buf[86*j+12:86*j+84] = (b' ' if text == 'blank' else bytes([65+j]))*72
    before['YTRMSG.DAT'] = bytes(buf)
    return int(rate), int(count), before


def observer(rate, count):
    io = (SCRIPTS/'observe_launch_io.js').read_text()
    ops = (SCRIPTS/'observe_guest_paths.js').read_text()
    start = ops.index(' const writes')
    end = ops.index(' Interceptor.attach', start)
    ops = ops[:start] + ops[end:]
    start = ops.index('  const port')
    end = ops.index('   row = rows', start)
    selected = list(range(349, 351+4*count))
    if rate == 6000 and count == 2:
        selected.extend(CLOCKS)
    ops = ops[:start] + '  row = null;\n  if (' + json.dumps(selected) + '.includes(i)) {\n' + ops[end:]
    ops = ops.replace('i===6879', 'clocks===2008')
    return io + '\nconst left=address(0x4349f0);\n' + ops


def acquire(host, module, key):
    rate, count, before = variant(key)
    files, log, _ = capture(host, None, rate, 60, 'clean', before=before)
    with TemporaryDirectory() as folder:
        js = Path(folder)/'obs.js'
        js.write_text(loader_observer() if key.endswith('-loader') else observer(rate, count))
        after, output, events = capture(host, module, rate, 60, 'frida', before=before, observer=js)
    if files != after or output != log:
        raise ValueError(('DOS mismatch', key))
    block = files['YTDATA.DAT'][3051*137:4051*137]
    return dict(events=events, files={k: SHA(v) for k, v in files.items()},
                ports=SHA(block), last=block[-137:].hex())


def loader_observer():
    nodes = (SCRIPTS/'observe_port_callbacks.js').read_text().split('if (CONFIG.observe)')[0]
    return ((SCRIPTS/'observe_port_transfer.js').read_text()
            + (SCRIPTS/'observe_loader_paths.js').read_text() + nodes + """
if (CONFIG.observe) Interceptor.attach(address(0xdb690), {onEnter() {
 const i = events.length-1;
 if ([1,2,25,97,102].includes(i)) events[i].push(nodes());
}});
""")


def loader(events):
    # Account for the binary64 tick subtraction before truncating the grant.
    head = events[25][5][0]
    if (events[1][5][0][0] == 0x209dc4 or events[2][5][0][0] != 0x209dc4
            or head[0] != 0x209dc4 or events[102][5][0][0] == 0x209dc4):
        raise ValueError('loader queue')
    tick, rate = events[25][1], events[25][4]
    deadline, = struct.unpack('<d', bytes.fromhex(head[2]))
    while deadline >= 1:
        deadline -= 1
        tick += 1
    paths = events[0][5]
    if [x[0] for x in paths] != list(range(25, 122)) or any(x[2] for x in paths):
        raise ValueError('loader paths')
    misses = [i for i, grants, _, _ in paths if i < 102
              for _, _, end, left in grants if end < 0 and left > 0]
    return dict(missed=misses, work=[[tick*rate+int(rate*deadline), events[97][5][0][0]]])


def clock_path(i, path):
    pcs, ops, _ = path
    sites = [j for j, op, *_ in ops if op == 13][:4]
    _, second, third, fourth = sites
    a, b = pcs[second:third], pcs[third:fourth]
    return [i, *sites, *(a.count(pc) for pc in (0x9b590, 0x9b5c3, 0x9b5f6, 0x9b764)),
            b.count(0x9b651)]


def controls(folder):
    base = json.loads(gzip.decompress((FIXTURES/'input_paths.json.gz').read_bytes()))
    rows, templates = {}, {}
    for key in KEYS:
        row = json.loads((folder/f'{key}.json').read_bytes())
        events = row.pop('events')
        rate, count, before = variant(key)
        start = 884 + 4*(count-2)
        if (set(row['files']) != set(before) or any(e[4] != rate for e in events)
                or [e[0] for e in events[start:]] != [42, 44, 66, 64, 66, 63]*999+[42, 44]):
            raise ValueError(('scan', key))
        row['positions'] = [(e[1]+1)*rate-e[2]-e[3] for e in events]
        rows[key] = row
        if key.endswith('-loader'):
            row.update(loader(events))
            continue
        paths = {int(i): p for i, p in events[0][5].items()}
        clocks = CLOCKS if key == '6000-2-original' else []
        calls = list(range(349, 351+4*count))
        if sorted(paths) != calls+clocks:
            raise ValueError(('instruction coverage', key))
        work = []
        for i in calls:
            pcs, repeats = normalize(*paths[i][:2])
            if templates.setdefault((count, i), (pcs, repeats)) != (pcs, repeats):
                raise ValueError(('different message path', key, i))
            work.append([i, len(pcs), sum(x-1 for x in repeats),
                         *(pcs.count(pc) for pc in (0x9b0d7, 0x9b164, 0x92121, 0x9b5f6, 0x9b60e))])
        row.update(work=work, writes=[clock_path(i, paths[i]) for i in clocks],
                   sites=[[e[5] for e in events[i:i+3]] for i in range(start, len(events), 6)])
        if rate == 14750:
            ref = base['n12' if count == 2 else f'r{count-2}']
            if any(row[k] != ref[k] for k in ('positions', 'sites', 'ports', 'last')):
                raise ValueError(('different input forecast', key))
            original = rows[f'14750-{count}-original']['files']
            changed = {k for k in original if original[k] != row['files'][k]}
            if changed != (set() if key.endswith('original') else {'YTRMSG.DAT'}):
                raise ValueError(('unexpected file differences', key))
    return rows


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    parser.add_argument('--case', choices=KEYS)
    args = parser.parse_args()
    if args.pack:
        if args.case:
            parser.error('--pack requires all cases')
        pack(controls(args.pack), args.output, DIGEST)
    else:
        host = shutil.which('dosbox-staging')
        if not host or SHA(Path(host).read_bytes()) != HOST:
            parser.error('expected pinned DOSBox Staging')
        args.output.mkdir(exist_ok=True)
        for key in KEYS:
            if args.case and key != args.case:
                continue
            row = acquire(host, args.frida_module.resolve(), key)
            with (args.output/f'{key}.json').open('x') as out:
                json.dump(row, out)
