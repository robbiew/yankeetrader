"""Observe foreground work from the last pursuit retry through the lottery."""
import argparse
import gzip
import json
import shutil
import tempfile
from pathlib import Path

from recover_november_costs import capture, HOST, SCRIPTS, SHA
from recover_pursuit_rollover import cases, DIGEST

from recover_pursuit_work import ROOT, project


def observe(folder, module):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    js = (js[:js.index('// Read the host cycle')] +
          (SCRIPTS/'observe_pursuit_work.js').read_text().replace('331', '338').replace('50000', '70000') +
          '\nconst terminal=false, observeDispatch=false;\n' +
          (SCRIPTS/'observe_candidate_paths.js').read_text().replace('!helpers || depth', 'helpers < 331 || depth') +
          js[js.index('function flush'):])
    folder.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'work.js'
        observer.write_text(js)
        for key, day, before, _ in cases():
            if key not in {f'mail{n}' for n in (0, 2, 50)}:
                continue
            args = dict(before=before, date='11/05/2026', clock='00:00:02')
            clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
            after, output, events = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
            if clean != after or logs != output:
                raise ValueError(key, 'observer changed DOS output')
            with (folder/f'{key}.json').open('x') as f:
                json.dump([events, {k: SHA(v) for k, v in after.items()}], f)
            print(key, flush=True)


def reduce_runs(folder):
    raw = gzip.decompress((ROOT/'testdata/pursuit_rollover.json.gz').read_bytes())
    if SHA(raw) != DIGEST:
        raise ValueError('changed reference controls')
    prior = json.loads(raw)
    reference = None
    for n in (0, 2, 50):
        key = f'mail{n}'
        events, after = json.loads((folder/f'{key}.json').read_text())
        if after != prior[key]['after']:
            raise ValueError(key, 'changed DOS output')
        first = 16617+6*n+19946
        for e in events[first:first+18144]:
            index = 11 + (e[0] in (63, 64))
            grants, = e[index:]
            del e[index:]
            spent = failed = before = 0
            for start, left, depth, end, final in grants:
                if depth or end < -1 or left != final:
                    raise ValueError('unexpected decoder exit')
                spent += min(start+left, start-end)
                if end < 0 and left:
                    failed += 1
                    if any(offset >= spent for offset, port in e[10]):
                        before += 1
            if spent != e[9]:
                raise ValueError('incomplete decoder observation')
            e[9] -= failed
            e[10] = [[offset-before if offset else 0, port] for offset, port in e[10]]
        for e in events[:first] + events[first+18144:]:
            del e[11 + (e[0] in (63, 64)):]
        path, _ = project(events, prior[key], n, through_lottery=True)
        work = path[first*12:(first+18144)*12]
        if reference is not None and reference != work:
            raise ValueError(key, 'foreground mismatch')
        reference = work
    return reference


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    parser.add_argument('--frida-module', type=Path)
    args = parser.parse_args()
    if args.frida_module:
        observe(args.folder, args.frida_module)
    payload = reduce_runs(args.folder)
    print(SHA(payload))
    with (args.folder/'award_leader.gz').open('xb') as out:
        out.write(gzip.compress(payload, mtime=0))
