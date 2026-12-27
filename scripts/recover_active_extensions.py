"""Acquire independent combat, award growth and TIMER boundary controls."""
import argparse
import base64
import gzip
import json
from pathlib import Path
import shutil

from recover_active_chain import HOST, ROOT, SHA, encode, load, observe


def combat(case):
    files = load('active')
    w = bytearray(files['YTDATA.DAT'])

    def put(r, o, v):
        a = (r-1)*137+o
        w[a:a+4] = encode(v)

    for o, v in [(57, 712), (61, 1), (89, 1), (117, 1)]:
        put(2, o, v)
    for o, v in [(73, 5), (77, 2), (109, 2)]:
        put(52, o, v)
    put(3054, 97, 2)
    if case == 'estate':
        put(1251, 81, 37)
        put(1251, 85, 2)
    if case != 'solo':
        w[274:411] = w[137:274]
        w[274] = ord('R')
        for o, v in [(57, 7), (61, 18), (117, 0), (109, 0)]:
            put(3, o, v)
        put(52, 117, 3)
    files['YTDATA.DAT'] = bytes(w)
    return files


def teams():
    files = load('active')
    world = bytearray(files['YTDATA.DAT'])

    def put(r, offset, value):
        at = (r-1)*137 + offset
        world[at:at+4] = encode(value)

    for r, name in [(52, b'Orion'), (53, b'Lyra')]:
        start = (r-1)*137
        world[start:start+41] = name.ljust(41)
        for o, v in [(73, len(name)), (77, r-50), (109, r-50), (117, 4 if r == 53 else 0)]:
            put(r, o, v)
    for r in range(2, 5):
        world[(r-1)*137:r*137] = world[137:274]
        world[(r-1)*137] = ord('Q') + r-2
        put(r, 89, 1 if r == 2 else 2)
        put(r, 61, 10+8*(r-2))
        if r != 2:
            put(r, 109, 0)
    files['YTDATA.DAT'] = bytes(world)
    return files


def checkpoints(host):
    """Match full unmodified controls before retaining supplemental guest traces."""
    fixture = ROOT / 'internal/qbmaint/testdata/active_extensions.json.gz'
    controls = json.loads(gzip.decompress(fixture.read_bytes()))
    result = {}
    for key in ('195700', '200000', 'growth'):
        growth = key == 'growth'
        expected = controls[key]
        files = {k: base64.b64decode(v) for k, v in expected['before'].items()}
        stops = ([(0x16a9, n, 0x234) for n in (3, 4)] if growth else
                 [(0x7900, n, 26) for n in (2, 3, 4)] + [(0x7946, 1, 26)])
        _, obs = observe(host, files, '10/26/2026' if growth else '10/25/2026',
                         '00:00:02' if growth else '00:00:00',
                         2000000 if growth else int(key), [], ordinals=stops)
        if any(obs[f] != expected[f] for f in ('before', 'after', 'control', 'repeat')):
            raise RuntimeError(f'control changed for {key}')
        result[key] = obs['traces']
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('destination', type=Path)
    group = parser.add_mutually_exclusive_group()
    group.add_argument('--checkpoints', action='store_true', help='capture independent award and timer stops')
    group.add_argument('--teams', action='store_true', help='capture the two-team rankings chain')
    group.add_argument('--estate', action='store_true', help='capture the separate deployed-force chain')
    args = parser.parse_args()
    if args.destination.exists():
        raise FileExistsError(args.destination)
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        raise RuntimeError('requires measured host and enabled assertions')
    if args.checkpoints:
        samples = checkpoints(host)
        with args.destination.open('x') as fp:
            json.dump(samples, fp, sort_keys=True, indent=2)
            fp.write('\n')
        return
    data = {}
    cases = ['estate'] if args.estate else ['pair', 'solo']
    for case in (['teams'] if args.teams else cases):
        files = teams() if args.teams else combat(case)
        schedule = [(46, 3), (48, 2)] if args.estate else [(47, 3), (44, 1)]
        if args.teams:
            schedule = [(45, 3), (45, 1)]
        for i, counts in enumerate(schedule):
            sites = [0x8d, 0x25a0, 0x3c0e, 0x537e, 0x5386]
            if i and case == "solo":
                sites.remove(0x25a0)  # No living ship on the second morning.
            if not i and not args.teams:
                sites.append(0x5a25)
            key = case+str(309+i)
            files, data[key] = observe(host, files, f'11/0{5+i}/2026', '00:00:02',
                                       2000000, sites, counts)
            print(key, flush=True)
    if not args.estate and not args.teams:
        original = json.loads(gzip.decompress(
            (ROOT / 'internal/qbmaint/testdata/active_native.json.gz').read_bytes()))
        lottery = original['lottery-all-clock-0']
        parent = {k: base64.b64decode(v) for k, v in lottery['after'].items()}
        _, data['growth'] = observe(host, parent, '10/26/2026', '00:00:02', 2000000,
                                    [0x8d, 0x7900])
        for cycles in (195500, 195700, 196000, 200000):
            _, data[str(cycles)] = observe(host, load('lottery-all-clock-0'), '10/25/2026',
                                           '00:00:00', cycles, [])
    with args.destination.open('xb') as f:
        f.write(gzip.compress(json.dumps(data, sort_keys=True).encode(), mtime=0))


if __name__ == '__main__':
    main()
