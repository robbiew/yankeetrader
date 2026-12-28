"""Keep DOS call positions and nested IRQ boundaries, dropping repeated function IDs."""
import argparse
import gzip
import json
from pathlib import Path

from recover_active_civil import FIXTURES
from recover_port_irq import BOUNDARY, INFILL, ORDER, RATES


def pack(native, infill):
    cases = [(n, 'base') for n in (*BOUNDARY, *INFILL)] + [(n, name) for n in RATES for name in ORDER]
    return pack_cases((rate, name, infill if rate in INFILL else native) for rate, name in cases)


def pack_cases(cases):
    old = json.loads(gzip.decompress((FIXTURES / 'launch_io.json.gz').read_bytes()))
    functions = [e[0] for e in old['rows']['10000-60']]
    result = {}
    for rate, name, path in cases:
        key = f'{rate}-{name}'
        row = json.loads(gzip.decompress((path / (key+'.json.gz')).read_bytes()))
        calls, positions, markers = [], [], []
        for fn, pic, budget, left, speed in row.pop('events'):
            if rate != speed:
                raise ValueError(key)
            position = (pic+1)*rate-budget-left
            if 0 <= fn <= 255:
                calls.append(fn)
                positions.append(position)
            else:
                markers.append([len(calls), fn, position])
        if calls != functions:
            raise ValueError((key, 'unexpected DOS call order'))
        row.update(positions=positions, markers=markers)
        result[key] = row
    return json.dumps(result, sort_keys=True, separators=(',', ':')).encode()


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('native', type=Path)
    parser.add_argument('infill', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    data = pack(args.native, args.infill)
    with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
        stream.write(data)
