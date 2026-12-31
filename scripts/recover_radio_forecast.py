"""Holdout DOS launches for the November read/unread mask forecast."""
import argparse
import json
import shutil
from pathlib import Path

from recover_mixed_radio import acquire, variant
from recover_port_callbacks import HOST, pack
from recover_november_costs import SHA
from recover_retention import radio_controls

KEYS = ['14750-60-' + mask for mask in (
    '001', '1100', '00100', '110011', '0101010', '11100001', '00000000', '00000001')]
DIGEST = '7d23f1daf525781fe74c8fbeaa993c88fc520ccd493249d3a57128cd583bbfc8'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--frida-module', type=Path)
    mode.add_argument('--pack', type=Path)
    parser.add_argument('--case', choices=KEYS)
    args = parser.parse_args()
    if args.pack:
        if args.case:
            parser.error('--pack requires all cases')
        pack(radio_controls(args.pack, KEYS, variant), args.output, DIGEST)
    else:
        host = shutil.which('dosbox-staging')
        if not host or SHA(Path(host).read_bytes()) != HOST:
            parser.error('requires pinned DOSBox Staging')
        args.output.mkdir(exist_ok=True)
        for key in KEYS:
            if args.case and key != args.case:
                continue
            row = acquire(host, args.frida_module.resolve(), key)
            with (args.output / f'{key}.json').open('x') as out:
                json.dump(row, out)
