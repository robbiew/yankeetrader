"""Cross-check DOS_21Handler entry/exit charges against prior IRQ controls."""
import argparse
import gzip
import json
from pathlib import Path
import shutil

from recover_active_civil import HOST, SHA
from recover_november_costs import capture
from recover_partial_ports import layout


def measure(host, module, n):
    before = layout('empty')
    files, logs, _ = capture(host, module, n, 60, 'clean', before=before)
    after, output, events = capture(host, module, n, 60, 'frida', before=before,
                                    observer='observe_port_transfer.js')
    if files != after or logs != output:
        raise ValueError((n, 'output changed'))
    if len(events) != 6880 or any(e[4] != n for e in events):
        raise ValueError((n, 'DOS trace'))
    return dict(events=events, files={k: SHA(v) for k, v in files.items()})


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', required=True, type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    rows = {}
    for n in (14750, 14600, 14900):
        rows[n] = measure(host, args.frida_module.resolve(), n)
        print(n, flush=True)
    with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
        stream.write(json.dumps(rows, sort_keys=True, separators=(',', ':')).encode())
