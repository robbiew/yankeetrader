"""Repeat the deferred purge and combined deletion, combat and award controls."""
import argparse
import base64
import gzip
import json
import shutil
from pathlib import Path

from recover_active_chain import HOST, ROOT, SHA, encode, observe
from recover_deletion_events import inputs

PRIOR = {
    'short': '9e38da8559917c98c05b44c39e7e23e89fb48d402ac5f40817544c1ca85982be',
    'long': 'dfac36dfdfe48421d7c106681a5235653b42d1966476ed0365abc7445e98915b',
}


def prior(case):
    raw = (ROOT / f'internal/qbmaint/testdata/events_{case}.json.gz').read_bytes()
    if SHA(raw) != PRIOR[case]:
        raise ValueError('changed deferred deletion capture')
    files = json.loads(gzip.decompress(raw))['311']['after']
    return {k: base64.b64decode(v) for k, v in files.items()}


def combined():
    _, files = inputs('jackpot')
    world = bytearray(files['YTDATA.DAT'])
    world[137+61:137+65] = encode(1000)
    # Give slot 44 a copy of R's starting record with a distinct name.
    at = 43*137
    world[at:at+137] = world[274:411]
    world[at] = ord('T')
    files['YTDATA.DAT'] = bytes(world)
    return files


def acquire(host, folder, name, files, day, counts):
    after, row = observe(host, files, f'11/{day-304:02d}/2026', '00:00:02', 2000000, [], counts)
    data = gzip.compress(json.dumps({str(day): row}, sort_keys=True).encode(), mtime=0)
    with (folder / f'{name}.json.gz').open('xb') as out:
        out.write(data)
    print(name, SHA(data), flush=True)
    return after


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        parser.error('requires pinned DOSBox Staging and enabled assertions')
    args.folder.mkdir(exist_ok=True)
    for case in PRIOR:
        acquire(host, args.folder, 'purge_'+case, prior(case), 312, (46, 12))
    next_day = acquire(host, args.folder, 'award_309', combined(), 309, (335, 3))
    acquire(host, args.folder, 'award_310', next_day, 310, (45, 11))
