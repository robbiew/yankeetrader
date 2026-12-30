"""Reduce paired November instruction traces without importing interval costs."""
import argparse
from collections import Counter
import gzip
import json
from pathlib import Path
import shutil

from recover_port_callbacks import FIXTURES, HOST, SHA, acquire, pack

KEYS = ('14750-60-empty', '13311-54-quarter')
DIGEST = '2bdbd74e7c4266ec691854bef758214150ac89f89a8c0bc2124c42c04f9a49b0'


def normalize(pcs, ops):
    # Merge restarts of the same REP instruction. CX supplies the iteration
    # count. A zero-length REP refunds the dispatch, unlike a plain MOVS.
    path, repeats = pcs.copy(), {}
    start = None
    for j, _, cx, entry, exit_, remaining in ops:
        count = cx - remaining
        if count == 0 and entry == exit_:
            continue
        if not 1 <= j <= len(pcs) or count < 0 or count != 1 + entry - exit_:
            raise ValueError('string charge')
        if j > 1 and pcs[j-1] == pcs[j-2]:
            if start is None or pcs[start] != pcs[j-1]:
                raise ValueError('unpaired restart')
            path[j-1] = None
            repeats[start] += count
        else:
            start = j-1
            repeats[start] = count
    return [pc for pc in path if pc is not None], list(repeats.values())


def check_loader(rate, i, pcs, ops, budgets):
    if len(budgets) != len(pcs):
        raise ValueError('missing decoder counters')
    r, w = rate//1024, rate//1365
    expected = {97: [(0xa521, -1), (0xa548, 1), (0xa5f1, -1)],
                102: [(0x90776, -1)],
                120: [(0xf1320, 4*w)]*8 + [(0xf1320, 35*w+r), (0x93126, r),
                                           (0x9312c, w), (0x93158, w), (0x9315c, w)],
                121: []}
    strings = {j: x-y for j, _, _, x, y, _ in ops}
    deltas = []
    for j, ((x, left, t), (y, rest, u)) in enumerate(zip(budgets, budgets[1:])):
        extra = (u-t)*rate+x+left-y-rest-1-strings.get(j+1, 0)
        if extra:
            deltas.append((pcs[j], extra))
    if deltas != expected[i]:
        raise ValueError(('loader dispatch', i, deltas))


def allocations(pcs):
    # Entry 9eb2 through the return at 9edd, including slow calls.
    base = 590320
    out = []
    for j, pc in enumerate(pcs):
        if pc == base + 0x9eb2:
            end = pcs.index(base + 0x9edd, j)
            out.append(end-j+1)
    return out


def compact(folder):
    prior = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))
    rows, reference = {}, {}
    for key in KEYS:
        row = json.loads((folder / (key+'.json')).read_bytes())
        events, old = row['events'], prior[key]
        if (row['files'] != old['files'] or len(events) != 6880
                or [e[:5] for e in events] != [e[:5] for e in old['events']]):
            raise ValueError(('changed DOS output', key))
        work, paths, writes = [], {}, []
        for call, (pcs, ops, budgets) in events[0][5].items():
            i = int(call)
            if i in (97, 102, 120, 121):
                check_loader(events[i][4], i, pcs, ops, budgets)
            if i < 884:
                path, reps = normalize(pcs, ops)
                if reference.setdefault(i, (path, reps)) != (path, reps):
                    raise ValueError(('changed startup instructions', key, i))
                visits = Counter(Counter(path).values())
                paths[call] = dict(function=events[i][0], visits=sorted(visits.items()), repeats=reps)
            elif (i-884) % 6 == 3:
                sites = [j for j, op, cx, *_ in ops if op == 21 and cx == 25]
                if len(sites) != 3:
                    raise ValueError(('write copies', key, i))
                prefix, suffix = pcs[:sites[0]], pcs[sites[2]:]
                align = [sum(0x9b5c3 <= pc <= 0x9b5fa for pc in part)
                         for part in (prefix, suffix)]
                # A restarted move adds a dispatch and drops a repeat.
                charged = [site + sum(x-y for j, _, _, x, y, _ in ops if j < site)
                           for site in sites]
                path, repeats = normalize(pcs, ops)
                writes.append([i, *charged, len(suffix), *align, len(path),
                               sum(count-1 for count in repeats)])
            else:
                work.append([i, *allocations(pcs)])
        rows[key] = dict(footprints=paths, writes=writes, work=work, files=row['files'])
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        pack(compact(args.pack), args.output, DIGEST)
        return
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        parser.error('expected pinned DOSBox Staging')
    args.output.mkdir(exist_ok=True)
    for key in KEYS:
        row = acquire(host, args.frida_module.resolve(), key, 'guest_paths')
        with (args.output / (key+'.json')).open('x') as output:
            json.dump(row, output)


if __name__ == '__main__':
    main()
