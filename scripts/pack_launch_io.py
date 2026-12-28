"""Pack launch captures without duplicating identical port heap observations."""
import argparse
import gzip
import json
from pathlib import Path

from recover_launch_io import CASES, EXTRA


def pack(native, sweep):
    rows = {}
    headers = None
    for rate, length in CASES + EXTRA:
        key = f'{rate}-{length}'
        events = json.loads(gzip.decompress((native / (key+'.json.gz')).read_bytes()))
        if len(events) != 6880:
            raise ValueError(key)
        snapshot = {str(i): e[7] for i, e in enumerate(events) if len(e) == 8 and e[7]}
        if headers is not None and headers != snapshot:
            raise ValueError((key, 'heap blocks changed'))
        headers = snapshot
        rows[key] = [e[:7] for e in events]
    for length in range(36, 61):
        key = f'14750-{length}'
        if key not in rows:
            rows[key] = json.loads((sweep / f'{length}.json').read_bytes())
            if len(rows[key]) != 123:
                raise ValueError(key)
    return json.dumps(dict(rows=rows, headers=headers), sort_keys=True, separators=(',', ':')).encode()


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('native', type=Path)
    parser.add_argument('sweep', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    data = pack(args.native, args.sweep)
    with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
        stream.write(data)
