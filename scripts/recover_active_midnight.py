"""Check the original midnight controls and retain only new RNG probes."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA, FIXTURES, observe, world

COUNTS = {100000: (43, 14), 80000: (45, 14), 50000: (43, 14)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    output = parser.parse_args().output
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    with gzip.open(FIXTURES / 'timing_midnight.json.gz') as f:
        source = json.load(f)
    output.mkdir()
    traces = {}
    for rate, counts in COUNTS.items():
        _, row = observe(host, world(), '11/06/2026', '23:59:59', rate,
                         [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af], counts)
        traces[str(rate)] = row['traces']
        if dict(row, traces={}) != source[str(rate)]:
            raise ValueError((rate, 'clean control mismatch'))
    (output / 'midnight_checkpoints.json').write_text(json.dumps(traces, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
