"""Measure one-SINGLE inventory steps and repeated empty-port I/O clipping."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import gzip
import json
from pathlib import Path
import shutil

from pack_port_irq import pack_cases
from recover_partial_ports import layout as partial_layout
from recover_port_irq import HOST, SHA, collect, world
from replay_qb_graph import F32, mbf

STEPS = {'below': -1, 'nearest': 0, 'above': 1}
CASES = [(n, k) for n in (10000, 11010, 14750) for k in STEPS]
CASES += [(n, 'empty') for n in (14600, 14700, 14800, 14900, 15000)]


def layout(name):
    if name == 'empty':
        return partial_layout(name)
    files = world()
    data = bytearray(files['YTDATA.DAT'])
    # First launch TIMER minute from #209. Later ticks can move the
    # threshold. Never use the new run's output to construct its input.
    minute = mbf.dec(bytes.fromhex('5cff338b'))
    for i in range(3051, 4051):
        start = i*137
        prior = mbf.dec(data[start+101:start+105])
        elapsed = F32(1+F32(F32(minute-prior)/1440))
        for off in (49, 53, 57):
            at = start+off
            rate = mbf.dec(data[at+12:at+16])
            target = mbf.enc(10*rate-F32(rate*elapsed))
            mantissa = int.from_bytes(target[:3], 'little')+STEPS[name]
            if not 0 <= mantissa < 1 << 23:
                raise ValueError('step crosses exponent boundary')
            data[at:at+4] = mantissa.to_bytes(3, 'little')+target[3:]
    files['YTDATA.DAT'] = bytes(data)
    return files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', type=Path)
    parser.add_argument('--jobs', type=int, choices=(1, 2), default=1)
    parser.add_argument('--pack', type=Path)
    args = parser.parse_args()
    if args.pack:
        data = pack_cases((n, k, args.pack) for n, k in CASES)
        with args.output.open('xb') as raw, gzip.GzipFile(filename='', fileobj=raw, mode='wb', mtime=0) as stream:
            stream.write(data)
        return
    host = shutil.which('dosbox-staging')
    if not args.frida_module or not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging and Frida module')
    args.output.mkdir()

    def run(case):
        n, name = case
        key = f'{n}-{name}'
        row = collect(host, args.frida_module.resolve(), n, name, before=layout(name), retain_ports=True)
        block = bytes.fromhex(row.pop('block'))
        if SHA(block) != row['scan']['ports']:
            raise ValueError(key)
        (args.output / (key+'.bin')).write_bytes(block)
        (args.output / (key+'.json.gz')).write_bytes(gzip.compress(json.dumps(row).encode(), mtime=0))
        print(key, flush=True)

    with ThreadPoolExecutor(args.jobs) as pool:
        list(pool.map(run, CASES))


if __name__ == '__main__':
    main()
