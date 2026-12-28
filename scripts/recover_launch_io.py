"""Compare DOS loader and port heap events with November clock controls."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import FIXTURES, HOST, SHA
from recover_november_costs import CASES, capture

# The two measured layouts bracket the loader alignment change.
EXTRA = [(14750, 43), (14750, 44), (14750, 52)]


def acquire(host, module, rate, length, existing):
    files, logs, _ = capture(host, module, rate, length, 'clean')
    hashes = {k: SHA(v) for k, v in files.items()}
    reference = existing[f'{rate}-{36 if length <= 43 else 60}']
    if hashes != reference['files']:
        raise ValueError((rate, length, 'six-file mismatch'))
    after, output, events = capture(host, module, rate, length, 'frida', observer='observe_launch_io.js')
    if after != files or logs != output:
        raise ValueError((rate, length, 'observation changed DOS output'))
    clocks = [e[:5] for e in events if 42 <= e[0] <= 45]
    if clocks[4:] != [e[:5] for e in reference['events']]:
        raise ValueError((rate, length, 'clock disagreement'))
    if len(events) != 6880 or any(e[4] != rate for e in events):
        raise ValueError('unexpected event stream')
    return events


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', required=True, type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    existing = json.loads(gzip.decompress((FIXTURES / 'november_cycles.json.gz').read_bytes()))
    args.output.mkdir()
    for rate, length in EXTRA + CASES:
        key = f'{rate}-{length}'
        print(key, flush=True)
        events = acquire(host, args.frida_module.resolve(), rate, length, existing)
        with (args.output / (key+'.json.gz')).open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
            stream.write(json.dumps(events, separators=(',', ':')).encode())


if __name__ == '__main__':
    main()
