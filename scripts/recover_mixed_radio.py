"""Check mixed radio retention against paired November DOS launches."""
import argparse
import base64
import gzip
import json
import shutil
from pathlib import Path

from recover_port_callbacks import FIXTURES, HOST, pack
from recover_active_chain import encode, observe
from recover_november_costs import SHA
from recover_port_resume import inventory
from recover_retention import observe_files, radio_controls

PATTERNS = ('10101', '01010', '10001', '00000', '01100101')
KEYS = ['14750-60-'+k for k in PATTERNS] + [
    f'6500-{length}-{k}' for length in (55, 56) for k in ('11111', '10101', '01010', '01100101')]


def deletion_inputs():
    raw = (FIXTURES/'lifecycle_delete.json.gz').read_bytes()
    if SHA(raw) != '639a25cbf15768063e3f15573eff8eff17f2adf845eeedbf38be381e27a3a058':
        raise ValueError('changed deletion control')
    before = {k: base64.b64decode(v) for k, v in json.loads(gzip.decompress(raw))['310']['before'].items()}
    source = before['YTRMSG.DAT'][:86]
    rows = []
    for i, (flag, to, sender) in enumerate([(1,2,3), (1,3,2), (0,2,2), (1,3,3), (1,2,2)]):
        row = bytearray(source)
        for j, v in enumerate((flag, to, sender)):
            row[4*j:4*j+4] = encode(v)
        row[12] = 65+i
        rows.append(row)
    before['YTRMSG.DAT'] = b''.join(rows)
    return before


def variant(key):
    rate, length, pattern = key.split('-')
    before = inventory('base')
    msg = before['YTRMSG.DAT']
    rows = []
    for i, flag in enumerate(pattern):
        row = bytearray(msg[86:] if i == 1 else msg[:86])
        if flag == '0':
            row[:4] = bytes(4)
        rows.append(row)
    before['YTRMSG.DAT'] = b''.join(rows)
    return int(rate), int(length), before


def acquire(host, module, key):
    return observe_files(host, module, key, *variant(key))


def deletion(host):
    before = deletion_inputs()
    files, _ = observe(host, before, '11/06/2026', '00:00:02', 2000000, [])
    following, _ = observe(host, files, '11/07/2026', '00:00:02', 2000000, [])
    return dict(following=following['YTRMSG.DAT'].hex(), input_mail=before['YTRMSG.DAT'].hex(),
                mail=files['YTRMSG.DAT'].hex(), files={k: SHA(v) for k, v in files.items()})


DIGEST = 'd6eaa6378abbd9239b4e95f55ba4caf554dacc9b93decb99c17809de4da8cf40'


def controls(folder):
    rows = radio_controls(folder, KEYS, variant)
    row = json.loads((folder/'deletion.json').read_bytes())
    before = deletion_inputs()
    if (row['input_mail'] != before['YTRMSG.DAT'].hex() or set(row['files']) != set(before)
            or SHA(bytes.fromhex(row['mail'])) != row['files']['YTRMSG.DAT']):
        raise ValueError('deletion control')
    rows['deletion'] = row
    return rows


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    choice = parser.add_mutually_exclusive_group(required=True)
    choice.add_argument('--frida-module', type=Path)
    choice.add_argument('--pack', type=Path)
    parser.add_argument('--case', choices=KEYS+['deletion'])
    args = parser.parse_args()
    if args.pack:
        if args.case:
            parser.error('--pack requires all cases')
        pack(controls(args.pack), args.output, DIGEST)
    else:
        host = shutil.which('dosbox-staging')
        if not host or SHA(Path(host).read_bytes()) != HOST:
            parser.error('expected pinned DOSBox Staging')
        args.output.mkdir(exist_ok=True)
        for key in KEYS+['deletion']:
            if args.case and key != args.case:
                continue
            row = deletion(host) if key == 'deletion' else acquire(host, args.frida_module.resolve(), key)
            with (args.output/f'{key}.json').open('x') as out:
                json.dump(row, out)
