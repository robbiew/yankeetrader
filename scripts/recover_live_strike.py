"""Recheck both exposed leader worlds with and without instruction probes."""
import argparse
from base64 import b64decode
import gzip
import json
from pathlib import Path
import shutil
import tempfile

import recover_active_follow as follow
from recover_november_costs import capture, HOST, SHA, SCRIPTS


def position(row):
    return (row[1]+1)*row[4]-row[2]-row[3]


def acquire(host, module, key, tmp):
    with gzip.open(follow.FIXTURES/f'follow_{key}.json.gz') as f:
        source = json.load(f)['310']
    before = follow.initial(key)
    if before != {k: b64decode(v) for k, v in source['before'].items()}:
        raise ValueError(key, 'changed input')
    args = dict(before=before, date='11/06/2026', clock='00:00:02')
    clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
    if clean != {k: b64decode(v) for k, v in source['after'].items()}:
        raise ValueError(key, 'changed output')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    services = (SCRIPTS/'observe_pursuit_work.js').read_text().replace('50000', '90000')
    for probe in ('', (SCRIPTS/'observe_live_strike.js').read_text()):
        observer = tmp/'observer.js'
        observer.write_text(js[:js.index('// Read the host cycle')] + services + probe +
                            js[js.index('function flush'):])
        files, output, rows = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
        if clean != files or logs != output:
            raise ValueError(key, 'observer changed output')
        if not probe:
            reference = rows
    hits = []
    for i, row in enumerate(rows):
        if row[0] == 63 and len(row) == 13:
            samples = row.pop(11)
            if samples:
                hits.append((i, samples))
    if rows != reference or len(hits) != 1:
        raise ValueError(key, 'changed services or ambiguous strike')
    index, samples = hits[0]
    start = index-2
    while start >= 4 and rows[start][8] == 37614:
        start -= 4
    if rows[start][0] != 64 or rows[start][8] != 37640 or rows[index+1][0] != 25:
        raise ValueError(key, 'route extent')
    return dict(services=[position(e) for e in rows[start:index+2]], samples=samples)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--frida-module', type=Path, required=True)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    with tempfile.TemporaryDirectory() as folder:
        traces = {key: acquire(host, args.frida_module, key, Path(folder))
                  for key in ('hunt2321', 'hunt2559')}
    raw = json.dumps(traces, sort_keys=True).encode()+b'\n'
    with args.output.open('xb') as f:
        f.write(raw)
    print(SHA(raw))
