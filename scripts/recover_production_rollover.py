"""Repeat November 6 scan rollovers and check the final calendar return."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import FIXTURES, HOST, SHA, observe, world
from recover_active_midnight import COUNTS as LATE_COUNTS

COUNTS = {14000: (45, 14), 14750: (44, 14), 16100: (44, 14)}
SITES = [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    output = parser.parse_args().output
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    output.mkdir()
    with gzip.open(FIXTURES / 'timing_midnight.json.gz') as stream:
        late = json.load(stream)
    runs, markers = {}, {}
    for rate in (*LATE_COUNTS, *COUNTS):
        key = str(rate)
        # 5785 is the original return from the final calendar call at 5780.
        _, control = observe(host, world(), '11/06/2026', '23:59:59', rate, [0x5785])
        markers[key] = control['traces']
        if rate in COUNTS:
            _, run = observe(host, world(), '11/06/2026', '23:59:59', rate, SITES, COUNTS[rate])
            runs[key] = run
        else:
            run = late[key]
        if dict(control, traces={}) != dict(run, traces={}):
            raise ValueError((key, 'mismatched clean controls'))
    (output / 'rollover.json.gz').write_bytes(gzip.compress(json.dumps(runs, sort_keys=True).encode(), mtime=0))
    (output / 'watermark_checkpoints.json').write_text(json.dumps(markers, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
