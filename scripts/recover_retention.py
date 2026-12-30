"""Paired November radio compression and mount-length timing controls."""
import argparse
import gzip
import json
import shutil
from collections import Counter
from pathlib import Path
from tempfile import TemporaryDirectory

from recover_guest_paths import normalize
from recover_port_callbacks import FIXTURES, HOST, pack
from recover_input_paths import observer
from recover_november_costs import SHA, capture
from recover_port_resume import inventory


def variant(key):
    rate, length, name = key.split('-')
    before = inventory('base')
    mail = bytearray(before['YTRMSG.DAT'])
    if name == 'empty':
        mail.clear()
    elif name in ('one', 'read', 'second'):
        mail = mail[86:] if name == 'second' else mail[:86]
        if name == 'read':
            mail[:4] = bytes(4)
    elif name in ('firstread', 'lastread', 'bothread'):
        if name != 'lastread':
            mail[:4] = bytes(4)
        if name != 'firstread':
            mail[86:90] = bytes(4)
    elif name == 'swap':
        mail[4:12] = mail[8:12] + mail[4:8]
    elif name == 'tail':
        mail[84:86] = b'\x55\xaa'
        mail[170:] = b'\x01\x00'
    elif name == 'negative':
        mail[:4] = bytes.fromhex('00008081')
    elif name == 'residue':
        mail[:4] = bytes.fromhex('12345600')
    elif name == 'two':
        mail[:4] = mail[4:8]
    elif name == 'sender':
        mail[8:12] = mail[4:8]
    elif name == 'recipient':
        mail[4:8] = bytes.fromhex('00004082')
    elif name != 'base':
        raise ValueError(key)
    before['YTRMSG.DAT'] = bytes(mail)
    return int(rate), int(length), before


def acquire(host, module, key, *, mode=""):
    n, length, before = variant(key)
    return observe_files(host, module, key, n, length, before, mode)


def observe_files(host, module, key, n, length, before, mode=''):
    files, logs, _ = capture(host, None, n, length, 'clean', before=before)
    with TemporaryDirectory() as folder:
        path = Path(folder)/'observe.js'
        if mode == 'grants-':
            from recover_message_paths import loader_observer
            path.write_text(loader_observer().replace('i >= 25 && i < 122', 'i >= 690 && i < 700')
                            .replace('i === 122', 'i === 700'))
        elif mode == 'pc-':
            from recover_message_paths import observer as paths
            path.write_text(paths(n, 2))
        else:
            path.write_text(observer())
        after, output, events = capture(host, module, n, length, 'frida', before=before, observer=path)
    if files != after or logs != output:
        raise ValueError(('DOS disagreement', key))
    block = files['YTDATA.DAT'][3051*137:4051*137]
    return dict(events=events, files={k: SHA(v) for k, v in files.items()},
                mail=files['YTRMSG.DAT'].hex(), ports=SHA(block), last=block[-137:].hex())


PC = ['14750-60-'+k for k in ('empty', 'one', 'read', 'firstread', 'lastread', 'bothread')]
KEYS = PC + ['14750-60-'+k for k in ('second', 'swap', 'tail', 'two', 'sender', 'recipient',
                                    'negative', 'residue')] + [
    '6500-36-base', '6500-55-base', '6500-56-base', '6500-67-base',
    '6000-36-base', '6000-67-base', '14750-67-base']
DIGEST = '48606283e4062a29db38dd9e875ab7a99f7a762e51e2472e53fe9aa91bab3c1b'


def controls(folder):
    return radio_controls(folder, KEYS, variant)


def radio_controls(folder, keys, inputs):
    old = json.loads(gzip.decompress((FIXTURES/'launch_io.json.gz').read_bytes()))['headers']['884']
    rows = {}
    for key in keys:
        rate, _, before = inputs(key)
        row = json.loads((folder/f'{key}.json').read_bytes())
        events = row.pop('events')
        mail = before['YTRMSG.DAT']
        kept = sum(bool(b) for b in mail[3::86])
        removed = 8 - 2*(len(mail)//86 + kept)
        start = 884 - removed
        paths = events[0][5]
        headers = old[:-20] + [5]*(3*kept) + old[-14:-1] + [old[-1]+18*(2-kept)]
        if (set(row['files']) != set(before) or any(e[4] != rate for e in events)
                or SHA(bytes.fromhex(row['mail'])) != row['files']['YTRMSG.DAT']
                or events[start][7] != headers
                or [p[0] for p in paths] != list(range(122, start))
                or [e[0] for e in events[start:]] != [42, 44, 66, 64, 66, 63]*999+[42, 44]):
            raise ValueError(('launch', key))
        sites = []
        for i in range(start, len(events), 6):
            group = events[i:i+3]
            if any(e[6] != 0xfc56 for e in group):
                raise ValueError(('heap end', key, i))
            sites.append([e[5] for e in group])
        work = []
        for i, cost, _, _, _, ops in paths:
            if 349 <= i < 359-removed:
                refunds = [a[1] for j, a in enumerate(ops) if j and a[0] == 17 and ops[j-1][0] == 8]
                work.append([events[i][0], cost, *refunds])
        footprints = {}
        if key in PC:
            pc = json.loads((folder/f'pc-{key}.json').read_bytes())
            other = pc.pop('events')
            if pc != row or [e[:5] for e in other] != [e[:5] for e in events]:
                raise ValueError(('instruction observer', key))
            for i in range(349, 359-removed):
                pcs, reps = normalize(*other[0][5][str(i)][:2])
                if len(pcs)+sum(x-1 for x in reps) != work[i-349][1]:
                    raise ValueError(('decoder cost', key, i))
                footprints[i] = dict(function=events[i][0], repeats=reps,
                                     visits=sorted(Counter(Counter(pcs).values()).items()))
        if key == '6500-55-base':
            grants = json.loads((folder/f'grants-{key}.json').read_bytes())
            trace = grants.pop('events')
            if grants != row or [e[:5] for e in trace] != [e[:5] for e in events]:
                raise ValueError(('grant observer', key))
            row['cursor'] = trace[0][5]
        rows[key] = dict(row, input_mail=mail.hex(), sites=sites, work=work,
                         positions=[(e[1]+1)*rate-e[2]-e[3] for e in events])
        if key in KEYS:
            rows[key]['footprints'] = footprints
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
            modes = ['']
            if key in PC:
                modes.append('pc-')
            if key == '6500-55-base':
                modes.append('grants-')
            for mode in modes:
                name = mode+key+'.json'
                row = acquire(host, args.frida_module.resolve(), key, mode=mode)
                with (args.output/name).open('x') as out:
                    json.dump(row, out)
