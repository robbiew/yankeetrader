"""Acquire independent clock prediction controls. No Go replay output is read."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA, observe, world, FIXTURES


def launch(host, seconds=range(1, 60)):
    starts = {}
    for second in seconds:
        hour, rem = divmod(second, 3600)
        minute, sec = divmod(rem, 60)
        clock = f'{hour:02}:{minute:02}:{sec:02}'
        after, row = observe(host, world(), '11/06/2026', clock, 2000000, [0x85])
        data = after['YTDATA.DAT']
        times = b''.join(data[(record-1)*137+101:(record-1)*137+105]
                         for record in range(3052, 4052))
        times += b''.join(data[(record-1)*137+89:(record-1)*137+93]
                          for record in (4052, 4115, 4150, 4151))
        starts[str(second)] = dict(start=row['traces']['85'], economy=SHA(times))
    return starts


# First establish the extra endpoints, then check interior rates. When
# the entire archive repeats, keep its SHA rather than another copy.
RATES = ((370200, 370000), (379800, 380000), (370100, 370000),
         (374625, None), (374750, 375000), (374875, None), (379900, 380000))


def compare(rate, reference, row, files):
    record = dict(files=files)
    if reference:
        raw = (FIXTURES / f'timing_{reference}.json.gz').read_bytes()
        if json.loads(gzip.decompress(raw))['310'] != row:
            raise ValueError((rate, 'different native archive'))
        record['archive'] = SHA(raw)
    return record


def rates(host):
    results = {}
    for rate, reference in RATES:
        sites = [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af] if reference else []
        counts = (46 if reference == 380000 else 45, 14) if reference else ()
        after, row = observe(host, world(), '11/06/2026', '00:00:03', rate, sites, counts)
        other, _ = observe(host, world(5100000), '11/06/2026', '00:00:03', rate, [])
        files = {str(pop): {name: SHA(data) for name, data in out.items()}
                 for pop, out in [(5000000, after), (5100000, other)]}
        results[str(rate)] = compare(rate, reference, row, files)
    return results


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--rates-only', action='store_true')
    args = parser.parse_args()
    output = args.output
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    output.mkdir()
    if not args.rates_only:
        (output / 'prediction_start.json').write_text(json.dumps(launch(host), indent=2, sort_keys=True)+'\n')
    (output / 'prediction_rates.json').write_text(json.dumps(rates(host), indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
