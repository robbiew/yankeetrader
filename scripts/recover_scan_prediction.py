"""Repeat high-speed launch probes and slow uninstrumented port scans."""
import argparse
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA, observe, world
from recover_active_prediction import launch

SECONDS = (60, 61, 119, 1234, 3599, 3600, 3601, 7200, 10800, 12345, 21600,
           28800, 32400, 35999, 43199, 43200, 43201, 45678, 54000, 61200,
           64800, 71999, 75600, 80000, 82800, 86339, 86340, 86397, 86398, 86399)
RATES = (10000, 15000, 10500, 11500, 12500, 13500, 14250, 14900)


def scan(after):
    ports = after['YTDATA.DAT'][3051*137:4051*137]
    changes = {}
    previous = None
    for i in range(1000):
        record = ports[i*137:(i+1)*137]
        stamp = (record[45:49] + record[101:105]).hex()
        if stamp != previous:
            changes[str(i+1)] = stamp
            previous = stamp
    return dict(ports=SHA(ports), changes=changes)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    output = parser.parse_args().output
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    output.mkdir()
    results = {}
    for rate in RATES:
        after, _ = observe(host, world(), '11/06/2026', '23:59:59', rate, [])
        results[str(rate)] = scan(after)
    for name, rows in [('scan', results), ('daytime', launch(host, SECONDS))]:
        (output / f'prediction_{name}.json').write_text(json.dumps(rows, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
