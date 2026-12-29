"""Portable repacking and corruption controls for both timing archives."""
import gzip
import json
from pathlib import Path
import tempfile
import unittest

from recover_port_callbacks import FIXTURES, HELD_DIGEST, OBSERVED, pack


class CallbackControls(unittest.TestCase):
    def test_frozen_cases(self):
        for name, digest, key in [('callbacks', OBSERVED, '14750-60-empty'),
                                  ('callbacks_held', HELD_DIGEST, '14625-55-quarter')]:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as folder:
                raw = gzip.decompress((FIXTURES / (name+'.json.gz')).read_bytes())
                rows = json.loads(raw)
                path = Path(folder) / 'packed.gz'
                pack(rows, path, digest)
                self.assertEqual(gzip.decompress(path.read_bytes()), raw)
                rows[key]['entries'][0]['done'] += 1
                bad = path.with_suffix('.changed')
                with self.assertRaises(ValueError):
                    pack(rows, bad, digest)
                self.assertFalse(bad.exists())


if __name__ == '__main__':
    unittest.main()
