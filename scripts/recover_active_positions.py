"""Compare the two leader position sources and probe group 20 after an earlier kill."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, SHA, observe, patch
from recover_active_leaders import FIXTURES, initial


def adjacent_cache(raw):
    # The retained REA window at 1260e contains ADD SI,18f4 at 262e.
    # Redirect only this lookup from Q's cached sector to R's next entry.
    # Stop before validation, never using this altered run for output files.
    pos = 512 + 0x262e
    if raw[pos:pos+4] != bytes.fromhex('81 c6 f4 18'):
        raise ValueError('unexpected cache addressing')
    shadow = raw[:pos+2] + b'\xf8' + raw[pos+3:]
    return patch(shadow, 0x2640, 0x7b84)


def capture(host, key, output, check):
    tie = key in ('tie2', 'tie6')
    inputs = host, initial('tie2' if tie else key), '11/06/2026', '00:00:0'+key[-1], 2000000
    path = ('positions_' if key == 'tie6' else 'leaders_') + key + '.json.gz'
    if key == 'tie6' and not check:
        _, row = observe(*inputs, [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af], (40, 0))
    else:
        with gzip.open(FIXTURES / path) as stream:
            row = json.load(stream)['310']

    cache = 0x18fc if tie else 0x1900
    stops = {}
    if tie:
        stops = {
            'live': lambda raw: patch(raw, 0x260e, 0x7b84),
            'cached': lambda raw: patch(raw, 0x260e, cache),
            'neighbor': lambda raw: patch(raw, 0x260e, cache+4),
            'selected': lambda raw: patch(raw, 0x2640, 0x7b84),
            'redirected': adjacent_cache,
        }
    order = [(site, 65535, 0x234) for site in (0x260e, 0x3cde, 0x5a25)]
    order.extend((0x5a25, 1, source) for source in (0x7b8c, cache, 0x234))
    if key != 'below4':
        order.extend((0x3cde, 1, source) for source in (0x7b88, 0x7b84, 0x7b8c, cache, 0x234))
    _, sample = observe(*inputs, [], (), order, stops=stops)
    for field in ('before', 'after', 'control', 'repeat'):
        if sample[field] != row[field]:
            raise ValueError((key, field))
    if key == 'tie6' and not check:
        raw = json.dumps({'310': row}, sort_keys=True).encode()
        (output / path).write_bytes(gzip.compress(raw, mtime=0))
    return sample['traces']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--check', action='store_true', help='reuse the retained second-6 helper log')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    args.output.mkdir(exist_ok=False)
    traces = {k: capture(host, k, args.output, args.check)
              for k in ('tie2', 'tie6', 'high3', 'high4', 'below4')}
    (args.output / 'positions_checkpoints.json').write_text(json.dumps(traces, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
