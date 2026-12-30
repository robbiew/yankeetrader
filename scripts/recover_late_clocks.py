"""Repeat the slower November clock controls and verify the final port."""
import argparse
import json
from pathlib import Path
import shutil

from recover_clock_paths import compact
from recover_november_costs import capture
from recover_port_callbacks import HOST, SHA, acquire, pack
from recover_port_resume import inventory

KEYS = ('8000-60-base', '8500-60-empty', '9000-60-base', '9500-60-mixed')
DIGEST = '96d4c4704b2410ee4660a4bbc2865e02df037d2f75500bd04f62763cc9ee4787'


def clean_block(host, key):
    rate, length, name = key.split('-')
    files, _, _ = capture(host, None, int(rate), int(length), 'clean', before=inventory(name))
    ports = files['YTDATA.DAT'][3051*137:4051*137]
    return dict(files={k: SHA(v) for k, v in files.items()},
                ports=SHA(ports), last=ports[-137:].hex())


def read_controls(folder, keys=KEYS, *, orders=None):
    rows = {}
    for key in keys:
        rate = int(key.split('-')[0])
        date, timer, block = [json.loads((folder / f'{key}{suffix}.json').read_bytes())
                              for suffix in ('', '-timer', '-block')]
        # Both passes must match each other and the independent clean files.
        events = date['events']
        if (len(block['files']) != 6 or block['files'] != date['files']
                or any(e[4] != rate for e in events)
                or [e[0] for e in events[884:]] != [42, 44, 66, 64, 66, 63]*999 + [42, 44]):
            raise ValueError(('changed scan', key))
        # The final read supplies the last 137-byte record. Check its
        # return in both passes before discarding host register details.
        for trace in (date, timer):
            read = trace['events'][6877]
            debit = 548 + min(rate//1024, read[2])
            if read[5:] != [137, read[1], read[2]-debit, read[3], debit]:
                raise ValueError(('last read', key))
        order = orders.get(key) if orders else None
        work = compact(key, date, timer, timer, irq_order=order)['work']
        positions = [(e[1]+1)*rate-e[2]-e[3] for e in events]
        sites = []
        for i, _, _, irq, _, ops in timer['events'][0][5][765::2]:
            if irq or positions[i]*1193182//(65536000*rate) <= 30:
                continue
            prefix = [(op, off) for op, off, _ in ops if op in (13, 25)][:5]
            if [op for op, _ in prefix] != [13, 13, 13, 13, 25]:
                raise ValueError(('clock prefix', key, i))
            sites.append([i, *(off for _, off in prefix)])
        rows[key] = dict(block, positions=positions, sites=sites,
                         work=work[763::2], final_date=work[-1])
    return rows


def run(description, keys, digest, reader, extra=(), *, per_case=None):
    parser = argparse.ArgumentParser(description=description)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    parser.add_argument('--case', choices=keys)
    args = parser.parse_args()
    if args.pack:
        if args.case:
            parser.error('--pack requires all cases')
        pack(reader(args.pack), args.output, digest)
        return
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging')
    args.output.mkdir(exist_ok=True)
    for key in keys:
        if args.case and args.case != key:
            continue
        specific = per_case.get(key, ()) if per_case else ()
        for mode, suffix in [('date_ops', ''), ('timer_ops', '-timer'), *extra, *specific, ('clean', '-block')]:
            row = (clean_block(host, key) if mode == 'clean'
                   else acquire(host, args.frida_module.resolve(), key, mode))
            with (args.output / f'{key}{suffix}.json').open('x') as out:
                json.dump(row, out)
            print(key, mode, flush=True)


if __name__ == '__main__':
    run(__doc__, KEYS, DIGEST, read_controls)
