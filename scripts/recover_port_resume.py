"""Follow DOS port I/O through PIC_RunQueue and TIMER_AddTick."""
import argparse
import gzip
import json
from pathlib import Path
import shutil
import tempfile

from recover_november_costs import capture, HOST, SHA, SCRIPTS
from recover_partial_ports import layout


def measure(host, module, rate, length, name):
    before = inventory(name)
    files, logs, _ = capture(host, module, rate, length, 'clean', before=before)
    with tempfile.TemporaryDirectory() as scratch:
        observer = Path(scratch) / 'resume.js'
        observer.write_bytes((SCRIPTS / 'observe_port_transfer.js').read_bytes()
                             + (SCRIPTS / 'observe_port_resume.js').read_bytes())
        after, output, events = capture(host, module, rate, length, 'frida',
                                        before=before, observer=observer)
    if files != after or logs != output or len(events) != 6880 or any(e[4] != rate for e in events):
        raise ValueError((rate, length, name))
    return dict(events=events, files={k: SHA(v) for k, v in files.items()},
                before=SHA(before['YTDATA.DAT']))


CASES = [(14750, 60, 'empty'), (14600, 60, 'empty'),
         (14950, 64, 'empty'), (14625, 55, 'quarter'),
         (11750, 40, 'quarter'), (14875, 48, 'mixed'),
         (10000, 37, 'half'), (12999, 65, 'quarter'),
         (13000, 58, 'quarter'), (15000, 52, 'empty'),
         (13311, 54, 'quarter'), (13312, 54, 'quarter')]


def inventory(name):
    if name != 'quarter':
        return layout(name)
    files = layout('half')
    data = bytearray(files['YTDATA.DAT'])
    for i in range(3051, 4051):
        for off in (52, 56, 60):
            data[i*137+off] -= 1
    files['YTDATA.DAT'] = bytes(data)
    return files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    parser.add_argument('--case', type=int, choices=range(len(CASES)))
    parser.add_argument('--pack', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    if args.pack:
        rows = {}
        for n, length, name in CASES:
            key = f'{n}-{length}-{name}'
            row = json.loads((args.pack / (key+'.json')).read_bytes())
            # Independent clean launch to authenticate the retained block.
            before = inventory(name)
            files, _, _ = capture(host, None, n, length, 'clean', before=before)
            if (row['before'] != SHA(before['YTDATA.DAT']) or
                    row['files'] != {k: SHA(v) for k, v in files.items()}):
                raise ValueError(key)
            row['ports'] = SHA(files['YTDATA.DAT'][3051*137:4051*137])
            rows[key] = row
        with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as out:
            out.write(json.dumps(rows, sort_keys=True, separators=(',', ':')).encode())
        return
    if not args.frida_module:
        raise RuntimeError('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir(exist_ok=True)
    for i, (n, length, name) in enumerate(CASES):
        if args.case is not None and i != args.case:
            continue
        key = f'{n}-{length}-{name}'
        row = measure(host, args.frida_module.resolve(), n, length, name)
        with (args.output / (key+'.json')).open('x') as out:
            json.dump(row, out)
        print(key, flush=True)


if __name__ == '__main__':
    main()
