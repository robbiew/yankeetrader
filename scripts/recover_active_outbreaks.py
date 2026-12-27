"""Collect paired planet events with independent DOS gates and damage draws."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA, encode, observe, world

SITES = (0x1719, 0x173a, 0x1758, 0x17a1, 0x17b2, 0x18cc)
COUNTS = {2: (44, 14), 3: (45, 14), 4: (44, 14)}


def inputs(record):
    files = world()
    data = bytearray(files['YTDATA.DAT'])
    start = (record - 1)*137 + 77
    data[start:start+4] = encode(5000000)
    files['YTDATA.DAT'] = bytes(data)
    return files


def checks(host, record, second):
    events = 1 if (record, second) == (4115, 4) else 2
    order = [(0x16a9, i, 0x234) for i in range(1, 5)]
    order.extend((site, i, 0x234) for site in SITES for i in range(1, events+1))
    return observe(host, inputs(record), '11/06/2026', f'00:00:0{second}', 2000000, [], (), order)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    output = parser.parse_args().output
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('unexpected DOSBox build')
    output.mkdir(exist_ok=False)
    stops, hashes = {}, {}
    for record in (4052, 4115, 4151):
        for second, counts in COUNTS.items():
            key = f'{record}-{second}'
            files, row = checks(host, record, second)
            stops[key] = row['traces']
            if record != 4052 and key != '4115-2':
                hashes[key] = {name: SHA(data) for name, data in files.items()}
                continue
            _, full = observe(host, inputs(record), '11/06/2026', f'00:00:0{second}', 2000000,
                              [0x85, 0x8d, 0x3c0e, 0x537e, 0x5386, 0x46af], counts)
            for field in ('before', 'after', 'control', 'repeat'):
                if full[field] != row[field]:
                    raise ValueError((key, field))
            raw = json.dumps({'310': full}, sort_keys=True).encode()
            label = second if record == 4052 else key
            (output / f'outbreaks_{label}.json.gz').write_bytes(gzip.compress(raw, mtime=0))
    for name, data in [('checkpoints', stops), ('hashes', hashes)]:
        (output / f'outbreaks_{name}.json').write_text(json.dumps(data, indent=2, sort_keys=True)+'\n')


if __name__ == '__main__':
    main()
