"""Repeat the November TIMER arithmetic and setup refund controls."""
import argparse
import json
from pathlib import Path
import shutil

from recover_clock_paths import compact
from recover_port_callbacks import HOST, SHA, acquire, pack

TIMERS = (
    '10000-base', '10000-empty', '10000-mixed', '10225-base',
    '10995-base', '11010-eight', '11010-mixed', '11017-base',
    '12125-half', '12125-mixed', '12725-base', '13350-base',
    '14125-eight', '14125-half', '14500-base', '14750-mixed',
)
SETUP = ('10250-base', '11005-base', '11008-base', '11009-base', '14250-base')
DIGEST = 'a7ff045cc4fff40463779a58eff5e02ba3e272ef4b04c634a4a6b647ce370765'


def read_controls(folder):
    results = {}
    for key in TIMERS + SETUP:
        rate, layout = key.split('-')
        case = f'{rate}-60-{layout}'
        row = json.loads((folder / f'{case}.json').read_bytes())
        events = row['events']
        if len(events) != 6880 or any(e[4] != int(rate) for e in events):
            raise ValueError(('incomplete capture', key))
        # The originals store absolute positions. The Go test checks
        # their full sequence and all six hashes independently.
        positions = [(e[1]+1)*int(rate)-e[2]-e[3] for e in events]
        if key in SETUP:
            work = []
            for i in (275, 352, 356):
                call, cost, _, irq, _, ops = events[0][5][i-122]
                if call != i or irq:
                    raise ValueError(('unexpected setup path', key, i))
                work.append([i, cost, *(x for op, off, delta in ops if op == 17
                                        for x in (off, delta))])
        else:
            timer = json.loads((folder / f'{case}-timer.json').read_bytes())
            # Compare the two fresh passes before reducing decoder counts.
            work = compact(case, row, timer, timer)['work'][763::2]
        results[key] = dict(files=row['files'], positions=positions, work=work)
    return results


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    parser.add_argument('--case', choices=TIMERS+SETUP)
    args = parser.parse_args()
    if args.pack:
        if args.case:
            parser.error('--pack requires the full set')
        pack(read_controls(args.pack), args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging')
    args.output.mkdir(exist_ok=True)
    for key in TIMERS + SETUP:
        if args.case and args.case != key:
            continue
        case = key.replace('-', '-60-')
        modes = ('setup_ops',) if key in SETUP else ('date_ops', 'timer_ops')
        for mode in modes:
            suffix = '-timer' if mode == 'timer_ops' else ''
            row = acquire(host, args.frida_module.resolve(), case, mode)
            with (args.output / f'{case}{suffix}.json').open('x') as out:
                json.dump(row, out)
            print(case, mode, flush=True)


if __name__ == '__main__':
    main()
