"""Run a local ViSiON/3 menu integration test without configuring a board."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile


def check(source, binary):
    source = source.resolve(strict=True)
    binary = binary.resolve(strict=True)
    menu = source / 'internal/menu'
    if not (menu / 'doorcov_helpers_test.go').is_file():
        raise RuntimeError('ViSiON/3 source with doorcov test helpers required')
    target = menu / 'yankeetrader_local_test.go'
    if target.exists():
        raise FileExistsError(target)
    harness = Path(__file__).with_name('vision_launcher_test.go.txt').resolve(strict=True)
    env = dict(os.environ, GOPROXY='off', GOTOOLCHAIN='local', GOWORK='off',
               GOFLAGS='', YT_TEST_BINARY=str(binary))
    with tempfile.TemporaryDirectory(prefix='yt-vision-') as temp:
        overlay = Path(temp) / 'overlay.json'
        overlay.write_text(json.dumps({'Replace': {str(target): str(harness)}}))
        subprocess.run(['go', 'test', '-mod=readonly', '-overlay='+str(overlay),
                        '-count=1', '-run', '^TestYankeeTraderLocal$', '-v',
                        './internal/menu'], cwd=source, env=env, check=True, timeout=180)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source', type=Path)
    parser.add_argument('binary', type=Path)
    args = parser.parse_args()
    check(args.source, args.binary)
