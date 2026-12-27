"""Exercise a local build in a disposable world over a real loopback connection.

Windows passes only the accepted socket handle to the child (no stdio relay).
Unix passes the accepted connection as standard input and output. Neither
path is evidence of a real BBS launch or a machine power failure.
"""
import argparse
from contextlib import ExitStack
import datetime
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import time


def check(condition, message):
    if not condition:
        raise RuntimeError(message)


def session(binary, root, data, node, expiry=False):
    drop = root / f'node-{node}'
    drop.mkdir()
    with ExitStack() as stack:
        listener = stack.enter_context(socket.socket())
        listener.bind(('127.0.0.1', 0))
        listener.listen(1)
        listener.settimeout(10)
        client = stack.enter_context(socket.create_connection(listener.getsockname(), 10))
        server = stack.enter_context(listener.accept()[0])
        handle = server.fileno() if os.name == 'nt' else 0
        (drop/'DOOR32.SYS').write_bytes(
            f'2\r\n{handle}\r\n38400\r\nHost test\r\n42\r\nTester\r\nAtlas\r\n10\r\n10\r\n0\r\n{node}\r\n'.encode())
        opts = dict(stdin=server, stdout=server)
        if os.name == 'nt':
            info = subprocess.STARTUPINFO()
            info.lpAttributeList = {'handle_list': [handle]}
            server.set_inheritable(True)
            opts = dict(stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                        startupinfo=info, close_fds=True)
        try:
            child = subprocess.Popen([binary, '-data', data, '-compact', '-ascii',
                                      '-drop', drop, '-system', 'host-check'], **opts)
        finally:
            if os.name == 'nt':
                server.set_inheritable(False)
        try:
            deadline = time.monotonic() + 20
            pending = bytearray()
            for expect in (b' turns > ', b'Saved. Safe travels, Atlas.'):
                while expect not in pending:
                    client.settimeout(max(.01, deadline-time.monotonic()))
                    chunk = client.recv(4096)
                    check(chunk and len(pending) < 131072 and time.monotonic() < deadline,
                          f'missing response {expect!r}: {pending[-300:]!r}')
                    pending.extend(chunk)
                if expect == b' turns > ':
                    check(b'Welcome, Atlas.' in pending, 'unexpected identity')
                    check((b'Your cloaking energy ran out' in pending) == expiry,
                          'unexpected private expiry delivery')
                    pending.clear()
                    client.sendall(b'q\r')
            check(child.wait(timeout=10)==0, 'session did not exit cleanly')
            # A BBS still owns its copy after the door returns.
            server.sendall(b'HOST-RESUMED')
            while b'HOST-RESUMED' not in pending:
                chunk = client.recv(1024)
                check(chunk and len(pending)<131072, 'parent socket lost')
                pending.extend(chunk)
        finally:
            if child.poll() is None:
                child.kill()
                child.wait()


def exercise(binary):
    with tempfile.TemporaryDirectory(prefix='yt-host-') as temp:
        root = Path(temp)
        data = root/'data'
        path = data/'world.json'
        cmd = [binary, '-data', data]
        subprocess.run(cmd+['-init', '-daily-cloak-decay', '-generation-profile', 'qb36-v1',
                            '-qb-state', '0xc805', '-qb-date', '2027-01-01'], check=True, timeout=30)
        session(binary, root, data, 1)
        original = json.loads(path.read_bytes())
        player = original['Players']['1']
        check(player['Identity']=='door32:host-check:42', 'wrong login key')
        check(original.get('DailyCloakDecay'), 'missing maintenance setting')
        # Only the disposable offline fixture is backdated.
        original['LastMaintenance'] = (datetime.date.fromisoformat(original['LastMaintenance'])
                                       - datetime.timedelta(days=1)).isoformat()
        player['Cloak'] = .1
        path.write_text(json.dumps(original), encoding='utf-8')
        results = []
        with ExitStack() as stack:
            workers = [stack.enter_context(subprocess.Popen(cmd+['-maint'], stdout=subprocess.PIPE))
                       for _ in range(2)]
            try:
                for worker in workers:
                    result, _ = worker.communicate(timeout=45)
                    check(worker.returncode==0, 'maintenance failed')
                    results.append(result)
            finally:
                for worker in workers:
                    if worker.poll() is None:
                        worker.kill()
        check(sum(b'Ships affected: 1, expired: 0' in r for r in results)==1 and
              sum(b'already current' in r for r in results)==1, 'maintenance was not serialized')
        session(binary, root, data, 2)
        saved = json.loads(path.read_bytes())
        check(len(saved['Players'])==1 and saved['Players']['1']['Identity']==player['Identity']
              and saved['Players']['1']['Cloak']==.05, 'reconnect or daily energy mismatch')
        check(saved['QBRecipe']==original['QBRecipe'], 'generation recipe changed')
        # An independent copy exercises login as the first maintenance caller.
        other = root/'login-expiry'
        other.mkdir()
        player['Cloak'] = .05
        fixture = other/'world.json'
        fixture.write_text(json.dumps(original), encoding='utf-8')
        session(binary, root, other, 3, expiry=True)
        session(binary, root, other, 4)
        expired = json.loads(fixture.read_bytes())
        notices = [m for m in expired['Radio'] if m.get('System')=='cloak-expiry']
        check(len(notices)==1 and notices[0]['To']==1 and not notices[0]['Unread']
              and expired['Players']['1'].get('Cloak',0)==0, 'expiry did not persist')
        bad = subprocess.run(cmd+['-maint', '-daily-cloak-decay'], capture_output=True, timeout=10)
        check(bad.returncode and b'requires -init' in bad.stderr, 'policy changed after initialization')
        print('Passed Door32 reconnect, host socket return, concurrent maintenance and login expiry on', os.name)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('binary', type=Path)
    exercise(parser.parse_args().binary.resolve(strict=True))
