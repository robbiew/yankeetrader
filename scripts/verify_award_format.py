"""Check decimal loops and both live leader strikes against the original controls."""
import argparse
import gzip
import json
from pathlib import Path
import shutil
import tempfile

import recover_active_follow as follow
from recover_award_leader import DIGEST, HOST, ROOT, SCRIPTS, SHA, capture, cases, project


def formatting(host, module):
    raw = gzip.decompress((ROOT/'testdata/pursuit_rollover.json.gz').read_bytes())
    if SHA(raw) != DIGEST:
        raise ValueError('changed rollover controls')
    prior = json.loads(raw)['mail0']
    before = next(b for key, _, b, _ in cases() if key == 'mail0')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'format.js'
        observer.write_text(js[:js.index('// Read the host cycle')] +
                            (SCRIPTS/'observe_pursuit_work.js').read_text().replace('331', '338').replace('50000', '70000') +
                            (SCRIPTS/'observe_award_format.js').read_text() + js[js.index('function flush'):])
        args = dict(before=before, date='11/05/2026', clock='00:00:02')
        clean, logs, _ = capture(host, None, 2000000, 60, 'clean', **args)
        after, output, events = capture(host, module, 2000000, 60, 'frida', observer=observer, **args)
    if after != clean or logs != output or {k: SHA(v) for k, v in after.items()} != prior['after']:
        raise ValueError('changed files or log')
    counts = [e.pop(11) for e in events if len(e) > 11 and isinstance(e[11], list)]
    project(events, prior, 0, through_lottery=True)
    expected = [[3,14,1,0,0], [5,19,3,0,0], [3,23,3,0,0], [5,16,3,0,0],
                [3,22,3,0,0], [4,15,1,0,0], [4,23,2,0,0],
                [5,40,5,0,0], [0,0,4,2,0], [2,12,1,0,0], [0,0,4,4,1],
                [5,40,5,0,0], [0,0,3,2,0]]
    if counts != expected:
        raise ValueError('decimal counts', counts)
    print('13 decimal paths and 338 helper positions agree')


def leaders(host):
    raw = (ROOT/'testdata/follow_checkpoints.json').read_bytes()
    if SHA(raw) != '6f4f78bca8d63b797dc3a93172ebe292d2d17669fb2a8e2040b32621f8050631':
        raise ValueError('changed leader checkpoints')
    for key in ('hunt2321', 'hunt2559'):
        with gzip.open(follow.FIXTURES/f'follow_{key}.json.gz') as stream:
            original = json.load(stream)['310']
        _, result = follow.observe(host, follow.initial(key), '11/06/2026', '00:00:02',
                                   2000000, [0x5a25], (), [(0x5a25, 65535, 0x234)])
        for field in ('before', 'after', 'control', 'repeat'):
            if result[field] != original[field]:
                raise ValueError(key, field)
        if result['traces']['5a25'] != json.loads(raw)[key]['5a25']:
            raise ValueError(key, 'changed combat observation')
        print(key, 'files and fighter entry agree')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--frida-module', type=Path, required=True)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    formatting(host, args.frida_module)
    leaders(host)
