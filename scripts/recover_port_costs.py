"""Recompute port cost calibration or repeat the independent DOS checks."""
import argparse
import base64
import gzip
import json
from pathlib import Path
import shutil
from statistics import median

from recover_active_civil import FIXTURES, HOST, SHA, observe, world
from recover_scan_prediction import scan

HELD_OUT = (10250, 11000, 12000, 13000, 13750, 14800,
            10100, 10950, 11925, 12775, 13625, 14475)
TRACES = (
    '29cd2d571a642ddaa5c7f9fd99b2bdc5de2b91079945555569e022bfd87c88ab',
    '66368b13246e68ab7cb90536c6e649b582e25f96ef33266ac6d6871ec04f7967',
    '9036bde4d050fed1df1183974d8fabbbb3db75046009d2f9ac9da2b84f920d92',
)


def profile():
    root = Path(__file__).resolve().parents[1] / 'research/yt-maint/clock-matrix-controls/rollover'
    for suffix, digest in zip('abc', TRACES):
        raw = (root / ('observed-' + suffix) / 'host-time.json.gz').read_bytes()
        if SHA(raw) != digest:
            raise ValueError('unexpected clock archive')
        events = json.loads(gzip.decompress(raw))['events'][6:2006]
        if len(events) != 2000 or [e['function'] for e in events] != [42, 44]*1000:
            raise ValueError('expected 1000 date/time reads')
        stamps = []
        for event in events:
            b = event['before']
            if b['cycle_max'] != 10000:
                raise ValueError('unexpected clock rate')
            stamps.append(b['pic']*10000 - b['cycle_left'] - b['cycles'])
        times = stamps[1::2]
        lead = median(t-d for t, d in zip(times, stamps[::2]))
        jumps = {i+2: b-a for i, (a, b) in enumerate(zip(times, times[1:])) if b-a > 25000}
        if lead != 3361 or jumps != {235: 49587, 470: 49745, 704: 49257, 938: 49354}:
            raise ValueError((lead, jumps))
    return tuple(jumps)


def fit():
    jumps = profile()
    samples = json.loads((FIXTURES / 'prediction_scan.json').read_bytes())
    archive = json.loads(gzip.decompress((FIXTURES / 'rollover.json.gz').read_bytes()))
    for key in ('14000', '14750'):
        samples[key] = scan({'YTDATA.DAT': base64.b64decode(archive[key]['after']['YTDATA.DAT'])})
    rows = []
    for rate, sample in samples.items():
        changes = sorted((int(i), stamp[8:]) for i, stamp in sample['changes'].items())
        ports = [i for j, (i, stamp) in enumerate(changes) if not j or stamp != changes[j-1][1]]
        # Place each tick halfway between the last old and first new read.
        for k, i in enumerate(ports[1:], 1):
            step = sum((i >= j) + (i > j) for j in jumps) * 34550 / 2
            rows.append([1, int(rate), i-1.5, max(0, i-513.5), max(0, i-ports[19]-.5),
                         k, 54.9254*k*int(rate)-step])
    # Six-parameter least squares, no third-party dependencies.
    matrix = [[sum(r[i]*r[j] for r in rows) for j in range(7)] for i in range(6)]
    for i in range(6):
        matrix[i] = [v/matrix[i][i] for v in matrix[i]]
        for j in range(6):
            if i != j:
                matrix[j] = [a-matrix[j][i]*b for a, b in zip(matrix[j], matrix[i])]
    return [round(row[-1], 3 if i == 1 else 0) for i, row in enumerate(matrix)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', nargs='?', type=Path, help='new file for repeated DOS scans')
    output = parser.parse_args().output
    coefficients = fit()
    print(coefficients)
    if coefficients != [256686, 10.912, 16272, -32, -190, 1100]:
        raise ValueError('calibration changed')
    if output is None:
        return
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    results = {}
    for rate in HELD_OUT:
        after, _ = observe(host, world(), '11/06/2026', '23:59:59', rate, [])
        results[str(rate)] = scan(after)
    with output.open('x') as stream:
        stream.write(json.dumps(results, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
