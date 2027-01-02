"""Check award heap cursors and both travel seeks against the retained rollover sweep."""
import argparse
import gzip
import json
import shutil
import tempfile
from pathlib import Path

from recover_candidate_paths import overhead
from recover_pursuit_work import DIGEST, HOST, ROOT, SCRIPTS, SHA, WORK, capture, cases, project


def observe(module):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    raw = gzip.decompress((ROOT/'testdata/pursuit_rollover.json.gz').read_bytes())
    paths = gzip.decompress((ROOT/'pursuit_work.gz').read_bytes())
    if SHA(raw) != DIGEST or SHA(paths) != WORK:
        raise ValueError('changed reference evidence')
    prior = json.loads(raw)
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    services = (SCRIPTS/'observe_pursuit_work.js').read_text()
    # At the DOS entry the transfer result has not yet been appended.
    probe = """
Interceptor.attach(address(0xdb690), {onEnter() {
 const i = events.length - 1 - shift;
 if (!active || i < 7239 || i >= 13239 || (i-7239)%6 > 2) return;
 const ds = address(0x462838+6).readU16();
 events[i+shift].push(memoryGlobal.readPointer().add(ds*16+0xeca).readU16());
}});
"""
    # Past the final mobile TIME, retain decoder exits for the last
    # travel scan only. No change to the original service observer.
    decoder = (SCRIPTS/'observe_candidate_paths.js').read_text()
    decoder = decoder.replace('!helpers || depth', 'helpers !== 331 || depth')
    probe += '\nconst terminal=false, observeDispatch=false;\n' + decoder
    controls = {}
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'travel.js'
        for key, _, before, _ in cases():
            if key not in ('mail0', 'mail1', 'mail2', 'mail50'):
                continue
            n = int(key[4:])
            observer.write_text(js[:js.index('// Read the host cycle')] + services +
                                f'\nconst shift={6*n};\n' + probe + js[js.index('function flush'):])
            args = dict(before=before, date='11/05/2026', clock='00:00:02')
            clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
            after, output, events = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
            if clean != after or logs != output or {k: SHA(v) for k, v in after.items()} != prior[key]['after']:
                raise ValueError(key, 'changed output')
            cursors = []
            for i in range(7239+6*n, 13239+6*n, 6):
                if [e[0] for e in events[i:i+3]] != [42, 44, 66]:
                    raise ValueError('unexpected port loop', i)
                cursors.append([e.pop() for e in events[i:i+3]])
            stripped = [e[:11+(e[0] in (63, 64))] for e in events]
            work, _ = project(stripped, prior[key], n)
            if n in (0, 50) and work != (paths[:42146*12] if not n else paths[42146*12:]):
                raise ValueError('changed service work')
            routes = []
            mobile = events[16617+6*n:]
            for i, e in enumerate(mobile):
                if e[0] != 66 or e[8] != 37602:
                    continue
                if i < 4 or mobile[i-4][8] != 37602:
                    routes.append([])
                second = mobile[i+2]
                record, rem = divmod(65536*e[6]+e[7], 137)
                if rem or not 51 <= record <= 3050 or second[0] != 66 or second[6:8] != e[6:8]:
                    raise ValueError('travel seek mismatch')
                routes[-1].append(record-50)
            if len(routes) != 19 or sum(map(len, routes)) != 482:
                raise ValueError('incomplete routes')
            tail = []
            for e in mobile[19988:20088]:
                mask = overhead(e)
                if mask > 1:
                    raise ValueError('unexpected final travel overhead')
                tail.append(e[9]-mask)
            controls[key] = dict(cursors=cursors, routes=routes, tail=tail,
                                 cursorWork=events[16614+6*n][9])
    return controls


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--frida-module', required=True, type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    payload = json.dumps(observe(args.frida_module.resolve()), sort_keys=True, separators=(',', ':')).encode()
    print(SHA(payload))
    with args.output.open('xb') as f:
        f.write(gzip.compress(payload, mtime=0))
