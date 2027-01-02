"""Compare clean and observed award launches against the retained day-309 control."""
import argparse
import gzip
import json
import shutil
import struct
import tempfile
from pathlib import Path

from recover_pursuit_work import cases, capture, SHA, HOST, ROOT, DIGEST, SCRIPTS


def observe(module, boundary):
    rate, length = (10858, 36) if boundary else (2000000, 60)
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise ValueError('requires pinned DOSBox Staging')
    js = (SCRIPTS/'observe_november_cost.js').read_text()
    nodes = (SCRIPTS/'observe_port_callbacks.js').read_text().split('if (CONFIG.observe)')[0]
    probe = """
if (CONFIG.observe) Interceptor.attach(address(0xdb690), {
 onEnter() {
  if (events.length > 122) return;
  const func = registers.add(1).readU8();
  const row = [func, pic.readU32(), cycles.readS32(), address(0x4349f0).readS32(),
               address(0x4349f4).readS32(), registers.add(4).readU16()];
  if (events.length === 122) row.push(nodes());
  events.push(row);
  if (func === 63) this.read = row;
 },
 onLeave() { if (this.read) this.read.push(registers.readU16()); }
});
"""
    raw = gzip.decompress((ROOT/'testdata/pursuit_rollover.json.gz').read_bytes())
    if SHA(raw) != DIGEST:
        raise ValueError('changed observations')
    prior = json.loads(raw)['mail0']
    before = next(b for k, _, b, _ in cases() if k == 'mail0')
    args = {} if boundary else dict(before=before, date='11/05/2026', clock='00:00:02')
    with tempfile.TemporaryDirectory() as tmp:
        observer = Path(tmp)/'boot.js'
        observer.write_text(js[:js.index('// Read the host cycle')] + nodes + probe + js[js.index('function flush'):])
        clean, logs, _ = capture(host, None, rate, length, 'clean', **args)
        after, output, events = capture(host, module, rate, length, 'frida', observer=observer, **args)
    if clean != after or logs != output or (not boundary and {k: SHA(v) for k, v in after.items()} != prior['after']):
        raise ValueError('changed output')
    if len(events) != 123 or events[122][0] != 44 or any(e[4] != rate for e in events):
        raise ValueError('unexpected launch')
    result = dict(positions=[(e[1]+1)*rate-e[2]-e[3] for e in events],
                  reads=[e[5:] for e in events[23:25]])
    if boundary:
        return result
    handler, _, bits = events[122][6][0]
    if handler != 0x209dc4:
        raise ValueError('missing loader callback')
    delay, = struct.unpack('<d', bytes.fromhex(bits))
    ticks = events[122][1]
    while delay >= 1:
        delay -= 1
        ticks += 1
    result['deadline'] = ticks*rate+int(delay*rate)
    return result


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--frida-module', type=Path, required=True)
    parser.add_argument('--boundary', action='store_true', help='November 6 exact-tick loader control')
    args = parser.parse_args()
    print(json.dumps(observe(args.frida_module.resolve(), args.boundary)))
