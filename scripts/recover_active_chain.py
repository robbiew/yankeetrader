"""Repeat the two active days and isolated stops in new disposable DOS drives."""
import argparse
import base64
from concurrent.futures import ThreadPoolExecutor
import gzip
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

from recover_maintenance_rng import patch, BINARIES, SHA, ROOT
from recover_maintenance_sequence import patch as ordinal_patch
from recover_maintenance_tax_hiring import encode, FILES

HOST = 'e549c5cbea4000c92efcca3a05195e2c86800a48e9e706875115797db5678f29'
ARCHIVE = ROOT / 'archive/analysis/dos-validation/evidence'
BASE = ROOT / 'research/yt-maint/tax-hiring-controls/one-group/child-1/observed-a'


def load(name):
    if name != 'active':
        files = {f.name: f.read_bytes() for f in ARCHIVE.iterdir() if f.name in FILES}
        kind = 'yt-xannor-ships' if name == 'strong-ship' else 'yt-maintenance-lottery'
        files['YTDATA.DAT'] = gzip.decompress(
            (ROOT / 'research' / kind / 'dos' / name / 'before.dat.gz').read_bytes())
        return files

    files = {f: gzip.decompress((BASE / f'before-{f}.gz').read_bytes()) for f in FILES}
    world = bytearray(files['YTDATA.DAT'])
    template = ROOT / 'research/yt-xannor-ships/dos/no-ship/before.dat.gz'
    player = bytearray(gzip.decompress(template.read_bytes())[137:274])
    values = {41: 308, 57: 7, 61: 10, 65: 10, 81: 100, 85: 2, 109: 26100, 125: .25}
    for offset in range(41, 137, 4):
        player[offset:offset+4] = encode(values.get(offset, 0))
    world[137:274] = player
    files['YTDATA.DAT'] = bytes(world)
    files['YTNAME.DAT'] = (ARCHIVE / 'YTNAME.DAT').read_bytes()
    return files


def pack(data):
    return {k: base64.b64encode(v).decode() for k, v in data.items()}


def observe(host, files, date, clock, cycles, sites, counts=(), ordinals=(), *, stops=None):
    def sample(probe):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder)
            for name, content in files.items():
                (path / name).write_bytes(content)
            for name in ('YTMAINT.EXE', 'BRUN30.EXE'):
                raw = (ROOT / 'archive/dos-original' / name).read_bytes()
                if SHA(raw) != BINARIES[name]:
                    raise ValueError(name)
                if probe and name == 'YTMAINT.EXE':
                    if callable(probe):
                        raw = probe(raw)
                    elif isinstance(probe, tuple):
                        raw = ordinal_patch(raw, *probe)
                    else:
                        raw = patch(raw, probe, 26)
                (path / name).write_bytes(raw)
            commands = [
                f'mount c "{path}"', 'c:', 'date '+date, 'time '+clock,
                'date > DOSDATE.LOG', 'time > DOSTIME.LOG', 'ytmaint > TRACE.BIN',
                'if errorlevel 1 echo PROGRAM_ERROR > ERROR.LOG',
                'if not errorlevel 1 echo PROGRAM_OK > OK.LOG',
                'echo PROGRAM_RETURNED > RETURN.LOG', 'date > ENDDATE.LOG',
                'time > ENDTIME.LOG', 'exit']
            args = [host, '--noprimaryconf', '--nolocalconf', '--set',
                    f'cpu_cycles={cycles}', '--set', 'nosound=true']
            subprocess.run(args + [v for c in commands for v in ('-c', c)],
                           env=dict(os.environ, SDL_VIDEODRIVER='dummy', SDL_AUDIODRIVER='dummy'),
                           stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=35, check=True)
            logs = {f: (path / f).read_bytes() for f in
                    ['TRACE.BIN', 'DOSDATE.LOG', 'DOSTIME.LOG', 'ENDTIME.LOG']}
            trace = logs['TRACE.BIN']
            if not ((path / 'OK.LOG').read_bytes().strip() == b'PROGRAM_OK' and (path / 'RETURN.LOG').read_bytes().strip() == b'PROGRAM_RETURNED'
                    and date.encode() in logs['DOSDATE.LOG'] and not (path / 'ERROR.LOG').read_bytes()):
                raise RuntimeError((date, probe))
            if not probe and not trace.endswith(b'Daily Maintenance Completed OK\r\n'):
                raise RuntimeError('incomplete control')
            if (isinstance(probe, int) or callable(probe)) and trace[-12:-8] != b'MSP1':
                raise RuntimeError('missing first hit')
            return ({} if probe else {f: (path / f).read_bytes() for f in FILES}), pack(logs)

    out, control = sample(None)
    repeat, second = sample(None)
    if out != repeat or control != second:
        raise RuntimeError('control did not repeat')
    probes = {f'{s:x}': s for s in sites}
    for site, n, source in ordinals:
        probes[f'{site:x}-{n}-{source}'] = (site, n, source)
    for site, count in zip([0x7900, 0x7946], counts):
        for n in range(1, count+1):
            for field, source in [('timer', 26), ('state', 0x234), ('caller', 'caller')]:
                probes[f'{site:x}-{n}-{field}'] = (site, n, source)
        probes[f'{site:x}-end'] = (site, count+1, 26)
    # Custom first-hit diagnostics run only on disposable binaries after
    # both unmodified controls have completed and agreed.
    for label, stop in (stops or {}).items():
        if label in probes or not callable(stop):
            raise ValueError(label)
        probes[label] = stop
    with ThreadPoolExecutor(4) as pool:
        traces = dict(zip(probes, pool.map(lambda probe: sample(probe)[1], probes.values())))
    for key, logs in traces.items():
        if key.endswith('-end') and base64.b64decode(logs['TRACE.BIN'])[-4:] != b'\x01\x00C!':
            raise RuntimeError('unexpected helper count')
    return out, dict(before=pack(files), after=pack(out), control=control, repeat=second, traces=traces)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('destination', type=Path)
    args = parser.parse_args()
    if args.destination.exists():
        raise FileExistsError(args.destination)
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST or not __debug__:
        raise RuntimeError('requires the measured DOSBox Staging host and enabled assertions')
    data = {}
    files = load('active')
    for i in range(2):
        files, data[str(309+i)] = observe(host, files, f'11/0{5+i}/2026', '00:00:02',
                                          2000000, [0x85, 0x8d, 0x25a0, 0x3c0e, 0x537e, 0x5386],
                                          [45, 3 if not i else 1])
    for name, sites in [('strong-ship', [0x3c0e, 0x5a25]), ('lottery-all-clock-0', [0x537e, 0x5513])]:
        _, data[name] = observe(host, load(name), '10/25/2026', '00:00:00', 200000, sites)
    with args.destination.open('xb') as fp:
        fp.write(gzip.compress(json.dumps(data, sort_keys=True).encode(), mtime=0))


if __name__ == '__main__':
    main()
