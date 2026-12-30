"""Repeat the November setup, DATE and TIMER decoder controls."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_port_callbacks import FIXTURES, HOST, SHA, acquire, pack

REFERENCE = '14750-60-empty'
DIGEST = '89fee8b270584961a10ebdc4700abfce01ec8552a158f2603ea1a7a2074c22a1'


def compact(key, row, old, timer, cursor=None, *, widths=False, irq_order=None):
    events = row['events']
    rate = int(key.split('-')[0])
    if (len(events) != 6880 or len(events[0]) != 6 or row['files'] != old['files']
            or any(a[:5] != b[:5] for a, b in zip(events, old['events'], strict=True))):
        raise ValueError(('changed baseline', key))
    if (timer['files'] != row['files'] or len(timer['events'][0]) != 6
            or any(a[:5] != b[:5] for a, b in zip(events, timer['events'], strict=True))):
        raise ValueError(('changed TIMER baseline', key))
    writes = []
    if cursor is not None:
        other = cursor['events']
        if (cursor['files'] != row['files'] or len(other[0]) != 6
                or any(a[:5] != b[:5] for a, b in zip(events, other, strict=True))):
            raise ValueError('changed cursor baseline')
        writes = other[0][5]
        if len(writes) != 1020 or any(len(w) != 6 or w[1] != 980+j%2
                                      for j, w in enumerate(writes)):
            raise ValueError('cursor writes')
    work = []
    calls = [i for i in range(122, 6879) if i < 884 or (i-884)%6 < 2]
    for want, path, repeat in zip(calls, events[0][5], timer['events'][0][5], strict=True):
        i, cost, checks, irq, overruns, copies = path
        if repeat[:5] != path[:5] or i != want or checks < 0 or events[i][4] != rate:
            raise ValueError(('call', key, i))
        # Remove nested service before supplying a foreground path to Go.
        # A decoder exit within the handler adds a failed check to elapsed
        # time but not to the normal-core work recorded by the observer.
        entry = service = 0
        if irq:
            if [v[0] for v in irq] != [8, 28, -1, -1]:
                raise ValueError(('IRQ nesting', key, i))
            _, tick, grant, left = irq[0]
            _, end, remaining, rest = irq[-1]
            service = (end-tick)*rate+grant+left-remaining-rest-int(rest != left)
            if not 15 <= service <= 15+rate//1365:
                raise ValueError(('IRQ service', key, i, service))
            entry = (tick-events[i][1])*rate+events[i][2]+events[i][3]-grant-left
        # Align operation offsets to foreground work. The elapsed IRQ
        # entry includes between zero and checks failed decrements.
        # Reject offsets where both orderings would be possible.
        def foreground(offset):
            if service and entry-checks+service <= offset < entry:
                # A separate observer can count the failed decrements
                # preceding this interrupt, fixing its foreground offset.
                if irq_order and i in irq_order:
                    failed, *at = irq_order[i]
                    if at != irq[0][1:] or not 0 <= failed <= checks:
                        raise ValueError(('changed IRQ boundary', key, i))
                    if offset < entry-failed:
                        return offset
                    if offset >= entry-failed+service:
                        return offset-service
                raise ValueError(('ambiguous boundary', key, i))
            return offset-service if offset >= entry else offset

        is_timer = i >= 885 and (i-885) % 6 == 0
        limit = 3 if widths and is_timer else 1
        if any(op != 25 or not 1 <= extra <= limit for op, _, extra in copies):
            raise ValueError(('copy', key, i))
        if not is_timer:
            work.append([cost-service, *(foreground(x[1]) for x in copies)])
            continue
        ops = repeat[5]
        if [x for x in ops if x[0] == 25 and x[2]] != copies:
            raise ValueError(('changed TIMER copies', key, i))
        refunds, spans = [], []
        lost = 0
        for j, (op, offset, delta) in enumerate(ops):
            if op == 17 and j and ops[j-1][0] == 8:
                if delta not in (-1, 0):
                    raise ValueError(('refund', key, i))
                refunds.append(foreground(offset)-lost)
                lost += int(delta == 0)
            elif op == 25 and delta:
                spans.append(foreground(offset)-lost)
                if widths:
                    spans.append(delta)
        work.append([cost-service-lost, *refunds, *spans])
    return dict(files=row['files'], work=work, writes=writes)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    resume = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))
    cases = json.loads(gzip.decompress((FIXTURES / 'guest_cost.json.gz').read_bytes()))
    choice = parser.add_mutually_exclusive_group()
    choice.add_argument('--case', choices=cases)
    choice.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        cursor = json.loads((args.pack / 'cursor.json').read_bytes())
        rows = {k: compact(k, json.loads((args.pack / f'{k}.json').read_bytes()),
                           resume[k], json.loads((args.pack / f'{k}-timer.json').read_bytes()),
                           cursor if k == REFERENCE else None) for k in cases}
        pack(rows, args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir(exist_ok=True)
    for key in cases:
        if args.case and args.case != key:
            continue
        for mode, filename in [('date_ops', f'{key}.json'),
                               ('timer_ops', f'{key}-timer.json'), ('setup_io', 'cursor.json')]:
            if mode == 'setup_io' and key != REFERENCE:
                continue
            row = acquire(host, args.frida_module.resolve(), key, mode)
            with (args.output / filename).open('x') as out:
                json.dump(row, out)
            print(filename, flush=True)


if __name__ == '__main__':
    main()
