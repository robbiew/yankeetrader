"""Compare loader edges, IRQ0 intervals and permuted Base port cargo against DOS."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA, encode, world
from recover_november_costs import capture
from recover_scan_prediction import scan

ORDER = {'base': (0, 1, 2), 'rotate': (1, 2, 0), 'reverse': (2, 1, 0)}
RATES = (10000, 11010, 14750)
BOUNDARY = (10990, 10998, 11011, 11012, 11013, 11014, 11015, 11016, 11017,
            11018, 11019, 11020, 11021, 11022, 11023, 11024)


# Independent infill. Skip rates already captured in ordinary_costs and
# the earlier six-rate launch grid.
INFILL = (*range(10991, 10998), 11002, 11003, 11004, *range(11006, 11010))


def layout(name):
    files = world()
    order = ORDER[name]
    if name == 'base':
        return files
    old = files['YTDATA.DAT']
    out = bytearray(old)
    for i in range(3051, 4051):
        start = i*137
        for offset in (49, 61, 73):
            for j, source in enumerate(order):
                a, b = start+offset+4*j, start+offset+4*source
                out[a:a+4] = old[b:b+4]
        at = start+41
        prior = next(c for c in (1, 2, 3) if old[at:at+4] == encode(c))
        out[at:at+4] = encode(3-order.index(3-prior))
    files['YTDATA.DAT'] = bytes(out)
    return files


def collect(host, module, rate, name, *, before=None, retain_ports=False):
    if before is None:
        before = layout(name)
    clean, logs, _ = capture(host, module, rate, 60, 'clean', before=before)
    after, output, events = capture(host, module, rate, 60, 'frida',
                                    observer='observe_port_irq.js', before=before)
    if clean != after or logs != output or any(e[4] != rate for e in events):
        raise ValueError((rate, name, 'paired control mismatch'))
    result = dict(events=events, before=SHA(before['YTDATA.DAT']),
                files={k: SHA(v) for k, v in clean.items()}, scan=scan(clean))
    if retain_ports:
        result['block'] = clean['YTDATA.DAT'][3051*137:4051*137].hex()
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', required=True, type=Path)
    parser.add_argument('--jobs', type=int, choices=(1, 2, 3), default=1)
    parser.add_argument('--infill', action='store_true')
    parser.add_argument('--infill-rate', type=int, choices=INFILL,
                        help='retry a single infill pair in a fresh directory')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    args.output.mkdir()
    cases = [(n, 'base') for n in BOUNDARY] + [(n, name) for n in RATES for name in ORDER]

    if args.infill:
        cases = [(n, 'base') for n in INFILL]

    if args.infill_rate is not None:
        cases = [(args.infill_rate, 'base')]

    def run(case):
        key = f'{case[0]}-{case[1]}'
        row = collect(host, args.frida_module.resolve(), *case)
        (args.output / (key+'.json.gz')).write_bytes(gzip.compress(json.dumps(row).encode(), mtime=0))
        print(key, flush=True)

    with ThreadPoolExecutor(args.jobs) as pool:
        list(pool.map(run, cases))


if __name__ == '__main__':
    main()
