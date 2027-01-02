"""Day-309 balance and sector 2999 controls, with the award world as the only input."""
import argparse
import json
from pathlib import Path
import shutil
import tempfile

from recover_pursuit_rollover import cases, encode
from recover_november_costs import capture, HOST, SHA, SCRIPTS

CASES = [(90, 0), (1000, 0), (200, 0), (900, 0), (100, 1), (100, 10), (100, 50), (100, 100)]


def control(balance, force):
    before = next(cases())[2]
    world = bytearray(before['YTDATA.DAT'])

    def put(record, offset, value):
        start = (record-1)*137+offset
        world[start:start+4] = encode(value)

    put(3053, 89, balance)
    if force:
        put(3050, 81, force)
        put(3050, 85, 44)
    before['YTDATA.DAT'] = bytes(world)
    return before


def summarize(before, after, events):
    helpers = [e for e in events if e[0] == 44 and e[8] in (37642, 37644)]
    # Keep the intervening mine helper. A later scoring call shares its stack.
    stop = max(i for i, e in enumerate(helpers) if e[8] == 37644)+1
    return dict(before={k: SHA(v) for k, v in before.items()}, after=after,
                tail=[[e[8], e[5]] for e in helpers[331:stop]])


def boards(host):
    # Independent score holdouts vary the original patrol, keeping the hire fixed.
    result = {}
    for strength in range(97338, 97344):
        before = control(1000, 0)
        world = bytearray(before['YTDATA.DAT'])
        start = (50+2368)*137+81
        if world[start:start+4] != encode(97337):
            raise ValueError('unexpected patrol')
        world[start:start+4] = encode(strength)
        before['YTDATA.DAT'] = bytes(world)
        args = dict(before=before, date='11/05/2026', clock='00:00:02')
        clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
        after, output, _ = capture(host, None, 2000000, 60, 'clean', **args)
        if clean != after or logs != output:
            raise ValueError(strength, 'unstable score control')
        result[str(strength)] = {name: SHA(data) for name, data in clean.items()}
    return result


def acquire(module, folder):
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    observer = folder/'services.js'
    observer.write_text(js[:js.index('// Read the host cycle')] +
                        (SCRIPTS/'observe_pursuit_work.js').read_text().replace('331', '400').replace('50000', '90000') +
                        js[js.index('function flush'):])
    traces = {}
    for balance, force in CASES:
        before = control(balance, force)
        args = dict(before=before, date='11/05/2026', clock='00:00:02')
        clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
        after, output, rows = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
        if clean != after or logs != output:
            raise ValueError(balance, force, 'changed output')
        traces[f'{balance}-{force}'] = summarize(before, {k: SHA(v) for k, v in after.items()}, rows)
    return dict(controls=traces, boards=boards(host))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--frida-module', type=Path, required=True)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as folder:
        raw = json.dumps(acquire(args.frida_module, Path(folder)), sort_keys=True).encode()+b'\n'
    with args.output.open('xb') as f:
        f.write(raw)
    print(SHA(raw))
