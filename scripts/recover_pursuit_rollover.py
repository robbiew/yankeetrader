"""Capture the final combat report burst and check the following pursuit clocks."""
import argparse
import json
from pathlib import Path

from recover_deletion_clock import encode, inputs
from recover_player_cost import acquire, extract
from recover_port_callbacks import pack

DIGEST = '0c7c7992c3de365351c61dcff3ed26008776e91a0aac1fb3c78b0bd4f65adc83'


def cases():
    base = next(b for key, _, b, _ in inputs() if key == 'award_309-309')
    mail = base['YTRMSG.DAT']
    for count in range(51):
        yield f'mail{count}', 309, {**base, 'YTRMSG.DAT': mail + mail[258:344]*count}, None

    # Same charge, different sender and body. These do not enter the fit.
    message = bytearray(mail[258:344])
    message[8:12] = encode(2)
    message[12:84] = b'Independent rollover control'.ljust(72)
    for count in (23, 24, 25, 26, 27, 40):
        yield f'text{count}', 309, {**base, 'YTRMSG.DAT': mail + bytes(message)*count}, None


def calibration(rows):
    """Simplify the pre-retry write curve to one character of entry error."""
    def entry(n):
        return rows[f'mail{n}']['burst'][0][0]

    def split(lo, hi):
        if hi == lo+1:
            return [lo]
        step = (entry(hi)-entry(lo))/(hi-lo)
        error, mid = max((abs(entry(i)-entry(lo)-step*(i-lo)), i)
                         for i in range(lo+1, hi))
        if error <= 6054:
            return [lo]
        return split(lo, mid) + split(mid, hi)

    # Each extra retained
    # D adds a read, retained write and unrelated radio cleanup read.
    return [((2849+1316+2940)*i, entry(i)) for i in split(0, 50)+[50]]


def project(events, before, after):
    row = extract(events, before, after)
    reports = [i for i, e in enumerate(events) if i and e[0] == 64 and e[6] == 1
               and e[-1] == 37598 and events[i-1][0] == 62]
    if len(reports) != 7:
        raise ValueError('unexpected ship report count')
    start = reports[-1]
    burst = events[start:start+43]
    if any(e[0] != 64 or e[6] != 1 or e[-1] != 37598 for e in burst):
        raise ValueError('unexpected final console writes')
    if events[start+54][0] != 64 or events[start+54][6] != 86:
        raise ValueError('missing final message write')

    def position(e):
        _, pic, cycles, left, rate, *_ = e
        if rate != 2000000:
            raise ValueError('unexpected rate')
        return (pic+1)*rate-cycles-left

    return dict(before=row['before'], after=after, samples=row['samples'],
                burst=[[position(e), e[2]] for e in burst],
                message=position(events[start+54]))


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
        print(calibration(rows))
    else:
        acquire(args.output, args.frida_module.resolve(), controls=cases, project=project)
