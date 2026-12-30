"""Repeat the nine November threshold scans with paired decoder observers."""
import argparse
import json
from pathlib import Path
import shutil

from recover_clock_paths import compact
from recover_port_callbacks import HOST, SHA, acquire, pack
from recover_port_threshold import CASES, STEPS, layout

KEYS = tuple(f'{n}-60-{name}' for n, name in CASES if name in STEPS)
DIGEST = '6d5fab1a769d4a991e6c2533d66475887a62cc2e7093d529bcaf55242428a995'


def read_controls(folder):
    rows = {}
    overruns = []
    for key in KEYS:
        rate, _, name = key.split('-')
        date, timer = [json.loads((folder / f'{key}{suffix}.json').read_bytes())
                       for suffix in ('', '-timer')]
        # Compare both complete event streams and normalize IRQ service
        # and missed refunds before retaining the TIMER paths.
        work = compact(key, date, timer, timer, widths=True)['work'][763::2]
        events = timer['events']
        if len(work) != 999 or any(e[4] != int(rate) for e in events):
            raise ValueError(('incomplete threshold capture', key))
        positions = [(e[1]+1)*int(rate)-e[2]-e[3] for e in events]
        # For two charged iterations the decoder can end at -2 or -3
        # including its failed final check. Verify both grant boundaries.
        for _, _, _, _, exits, ops in events[0][5][763::2]:
            ends = {off+width for op, off, width in ops if op == 25 and width == 2}
            overruns.extend(end for spent, end, _ in exits if spent in ends)
        sites = []
        # Skip first-port initialization and interrupted paths here only.
        # Their complete normalized work remains in the comparison above.
        for i, _, _, irq, _, ops in events[0][5][765::2]:
            if irq:
                continue
            prefix = [(op, off) for op, off, _ in ops if op in (13, 25)][:5]
            if [op for op, _ in prefix] != [13, 13, 13, 13, 25]:
                raise ValueError(('clock prefix', key, i))
            sites.append([i, *(off for _, off in prefix)])
        rows[f'{rate}-{name}'] = dict(positions=positions, files=date['files'],
                                      work=work, sites=sites)
    if sorted(overruns) != [-3, -3, -2, -2, -2]:
        raise ValueError(("changed comparison overruns", overruns))
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    parser.add_argument('--case', choices=KEYS)
    args = parser.parse_args()
    if args.pack:
        if args.case:
            parser.error('--pack requires all nine cases')
        pack(read_controls(args.pack), args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging')
    args.output.mkdir(exist_ok=True)
    for key in KEYS:
        if args.case and args.case != key:
            continue
        for mode, suffix in [('date_ops', ''), ('timer_ops', '-timer')]:
            row = acquire(host, args.frida_module.resolve(), key, mode, layout=layout)
            with (args.output / f'{key}{suffix}.json').open('x') as out:
                json.dump(row, out)
            print(key, mode, flush=True)


if __name__ == '__main__':
    main()
