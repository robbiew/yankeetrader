"""Pack only the new November positions, checking call order against #206."""
import argparse
import gzip
import json
from pathlib import Path

from recover_active_civil import FIXTURES
from recover_ordinary_costs import CASES, EDGE


def pack(train, validation, edge):
    old = json.loads(gzip.decompress((FIXTURES / 'launch_io.json.gz').read_bytes()))
    functions = [e[0] for e in old['rows']['10000-60']]
    result = {}
    for rate in (*range(10000, 15001, 125), *EDGE):
        if (rate, 60) in CASES:
            continue
        source = edge if rate in EDGE else validation if rate % 250 else train
        data = json.loads(gzip.decompress((source / f'{rate}-60.json.gz').read_bytes()))
        if data.pop('functions') != functions or len(data['positions']) != len(functions):
            raise ValueError((rate, 'DOS call sequence'))
        result[rate] = data
    return json.dumps(result, sort_keys=True, separators=(',', ':')).encode()


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('train', type=Path)
    parser.add_argument('validation', type=Path)
    parser.add_argument('edge', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    data = pack(args.train, args.validation, args.edge)
    with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
        stream.write(data)
