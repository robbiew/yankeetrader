"""Acquire paired November 6 clock traces on arm64 DOSBox Staging 0.83.1."""
import argparse
import gzip
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

from recover_active_chain import BINARIES, FILES, HOST, ROOT, SHA
from recover_active_civil import world
from recover_scan_prediction import scan

CASES = [(n, 60) for n in (10000, 14000, 14750, 15000, 10250, 13750)] + [(14750, 36)]
SCRIPTS = ROOT / 'scripts'


def capture(host, module, rate, length, mode, *, observer="observe_november_cost.js", before=None,
            date="11/06/2026", clock="23:59:59"):
    # The mount command executes before TIME, and can change the PIT phase.
    with tempfile.TemporaryDirectory(dir='/private/tmp', prefix='t'*(length-21)) as folder:
        if len(folder) != length:
            raise RuntimeError('unexpected DOS mount path length')
        path = Path(folder)
        for name, data in (world() if before is None else before).items():
            (path / name).write_bytes(data)
        for name in ('YTMAINT.EXE', 'BRUN30.EXE'):
            data = (ROOT / 'archive/dos-original' / name).read_bytes()
            if SHA(data) != BINARIES[name]:
                raise ValueError(name)
            (path / name).write_bytes(data)
        commands = [
            f'mount c "{path}"', 'c:', f'date {date}', f'time {clock}',
            'date > DOSDATE.LOG', 'time > DOSTIME.LOG', 'ytmaint > TRACE.BIN',
            'if errorlevel 1 echo PROGRAM_ERROR > ERROR.LOG',
            'if not errorlevel 1 echo PROGRAM_OK > OK.LOG',
            'echo PROGRAM_RETURNED > RETURN.LOG', 'date > ENDDATE.LOG',
            'time > ENDTIME.LOG', 'exit']
        argv = [host, '--noprimaryconf', '--nolocalconf', '--set',
                f'cpu_cycles={rate}', '--set', 'nosound=true']
        argv += [v for c in commands for v in ('-c', c)]
        events = None
        if mode == 'clean':
            subprocess.run(argv, env=dict(os.environ, SDL_VIDEODRIVER='dummy', SDL_AUDIODRIVER='dummy'),
                           timeout=40, check=True, capture_output=True)
        else:
            (path / 'launch.json').write_text(json.dumps(argv))
            if mode == 'frida':
                subprocess.run(['node', str(SCRIPTS / 'capture_maintenance_clock_neutral.mjs'),
                                str(module), folder, str(SCRIPTS / observer), 'observed'],
                               check=True, timeout=40, stdout=subprocess.DEVNULL)
                trace = json.loads((path / 'host-time.json').read_bytes())
                if trace['errors'] or trace['dropped'] or not trace['observe']:
                    raise ValueError('incomplete Frida trace')
                events = trace['events']
            elif mode == 'lldb':
                result = subprocess.run(['lldb', '-b', '-o', 'command script import observe_november_lldb.py',
                                         '-o', 'script observe_november_lldb.record(lldb.debugger)', host],
                                        env=dict(os.environ, YT_TRACE_DIR=folder), cwd=SCRIPTS,
                                        check=True, timeout=120, capture_output=True)
                if b'Traceback' in result.stdout + result.stderr:
                    raise RuntimeError((result.stdout + result.stderr)[-600:])
                events = json.loads((path / 'events.json').read_bytes())
            else:
                raise ValueError(mode)
        if ((path / 'ERROR.LOG').read_bytes() or (path / 'OK.LOG').read_bytes().strip() != b'PROGRAM_OK'
                or not (path / 'TRACE.BIN').read_bytes().endswith(b'Daily Maintenance Completed OK\r\n')):
            raise ValueError('incomplete maintenance')
        files = {name: (path / name).read_bytes() for name in FILES}
        logs = {name: (path / name).read_bytes() for name in
                ('TRACE.BIN', 'DOSDATE.LOG', 'DOSTIME.LOG', 'ENDTIME.LOG')}
        return files, logs, events


def acquire(host, module, rate, length):
    files, logs, _ = capture(host, module, rate, length, 'clean')
    reference = None
    for mode in ('clean', 'frida', 'lldb'):
        after, output, events = capture(host, module, rate, length, mode)
        if files != after or output != logs:
            raise ValueError((rate, length, mode, 'changed DOS output'))
        if mode == 'clean':
            continue
        # Omit host-dependent shell setup and everything after port 1000.
        if [e[0] for e in events[:2008]] != [43, 45, 42, 44, 44, 42, 44, 42] + [42, 44]*1000:
            raise ValueError('unexpected DOS call order')
        if reference is not None and reference != events[4:2008]:
            raise ValueError('observer disagreement')
        reference = events[4:2008]
    return dict(events=reference, files={k: SHA(v) for k, v in files.items()}, scan=scan(files))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--frida-module', required=True, type=Path)
    args = parser.parse_args()
    host = shutil.which('dosbox-staging')
    if not host or SHA(Path(host).read_bytes()) != HOST:
        raise RuntimeError('expected pinned DOSBox Staging')
    rows = {}
    for rate, length in CASES:
        print(rate, length, flush=True)
        rows[f'{rate}-{length}'] = acquire(host, args.frida_module.resolve(), rate, length)
    with args.output.open('xb') as out:
        with gzip.GzipFile(fileobj=out, filename='', mode='wb', compresslevel=9, mtime=0) as stream:
            stream.write(json.dumps(rows, sort_keys=True, separators=(',', ':')).encode())


if __name__ == '__main__':
    main()
