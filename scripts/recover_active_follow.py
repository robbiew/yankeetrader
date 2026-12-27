"""Repeat mixed outbreaks, next-day occupations and exposed leader controls."""
import argparse
from base64 import b64decode
import gzip
import json
from pathlib import Path
import shutil

from recover_active_aftermath import inputs
from recover_active_civil import FIXTURES, HOST, SHA, encode, observe, world
from recover_active_outbreaks import SITES

COUNTS = {
    'pc': (44, 14), 'pcn': (45, 11), 'cp': (43, 14), 'cpn': (47, 15),
    'pair2n': (47, 18), 'pair3n': (43, 0), 'pair4n': (43, 2),
    'top2321': (19, 6), 'top854': (31, 11),
    'hunt2321': (42, 0), 'hunt2559': (42, 0), 'hunt7': (41, 0),
}


def initial(case):
    if case.startswith('pair'):
        with gzip.open(FIXTURES / f'outbreaks_{case[4]}.json.gz') as stream:
            return {n: b64decode(v) for n, v in json.load(stream)['310']['after'].items()}
    leader = case.startswith(('top', 'hunt'))
    files = inputs('m2364' if leader else 's501') if case != 'cp' else world()
    data = bytearray(files['YTDATA.DAT'])

    def put(record, offset, number):
        start = (record-1)*137 + offset
        data[start:start+4] = encode(number)

    if case == 'cp':
        for offset in (45, 49, 53):
            put(4151, offset, 330000)
    elif case == 'pc':
        put(4151, 77, 5000000)
    elif leader:
        put(3, 57, int(case[4:] if case.startswith('hunt') else case[3:]))
        if case.startswith('hunt'):
            # Retain the existing sectors 849, 250 and 712 exactly once.
            put(54, 105, 712)
            for record in range(55, 72):
                sector = record + 100 if record < 71 else 2315
                put(record, 105, sector)
                put(51+sector, 81, 12 if record < 71 else 500)
                put(51+sector, 85, -1)
    else:
        raise ValueError(case)
    files['YTDATA.DAT'] = bytes(data)
    return files


def capture(host, case, files, stops):
    leader = case.startswith(('top', 'hunt'))
    date = '11/07/2026' if case.endswith('n') else '11/06/2026'
    second = {'pc': 3, 'cp': 4}.get(case, 2)
    sites = [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af]
    order = []
    if stops:
        sites = [0x25a0, 0x260e] if leader else []
        order = [(0x16a9, i, 0x234) for i in range(1, 4 if leader else 5)]
        for site in SITES:
            count = 0 if leader or case == 'pcn' else 2
            if case == 'cpn' or (case in ('cp', 'pc') and site == 0x18cc):
                count = 1
            order.extend((site, i, 0x234) for i in [*range(1, count+1), 65535])
    return observe(host, files, date, f'00:00:0{second}', 2000000,
                   sites, () if stops else COUNTS[case], order)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--check', action='store_true', help='repeat all clean runs and event probes only')
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    args.output.mkdir(exist_ok=False)
    traces = {}
    continuations = {}
    for case in COUNTS:
        files = continuations[case] if case in continuations else initial(case)
        day = '311' if case.endswith('n') else '310'
        path = f'follow_{case}.json.gz'
        if args.check:
            with gzip.open(FIXTURES / path) as stream:
                row = json.load(stream)[day]
        else:
            _, row = capture(host, case, files, False)
        files, sample = capture(host, case, files, True)
        if case in ('pc', 'cp'):
            continuations[case+'n'] = files
        for field in ('before', 'after', 'control', 'repeat'):
            if sample[field] != row[field]:
                raise ValueError((case, field))
        if case in ('top854', 'hunt2321', 'hunt2559'):
            # Independent arrival and fighter-loop count on a fresh copy.
            _, combat = observe(host, initial(case), '11/06/2026', '00:00:02',
                                2000000, [0x5a25], (), [(0x5a25, 65535, 0x234)])
            for field in ('before', 'after', 'control', 'repeat'):
                if combat[field] != row[field]:
                    raise ValueError((case, field))
            sample['traces'].update(combat['traces'])
        traces[case] = sample['traces']
        if not args.check:
            raw = json.dumps({day: row}, sort_keys=True).encode()
            (args.output / path).write_bytes(gzip.compress(raw, mtime=0))
    (args.output / 'follow_checkpoints.json').write_text(json.dumps(traces, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
