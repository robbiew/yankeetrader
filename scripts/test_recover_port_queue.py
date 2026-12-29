"""Verify the frozen queue and launch observations without DOSBox."""
import gzip
import json
from pathlib import Path
import tempfile
import unittest

from recover_port_queue import FIXTURES, pack, validate_case


class QueueTests(unittest.TestCase):
    def test_repack(self):
        raw = gzip.decompress((FIXTURES / 'queue.json.gz').read_bytes())
        rows = json.loads(raw)
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / 'repacked.gz'
            pack(rows, path)
            self.assertEqual(gzip.decompress(path.read_bytes()), raw)
            rows['10000-58-half']['positions'][8] += 1
            with self.assertRaises(ValueError):
                pack(rows, path.with_suffix('.changed'))

    def test_missing_or_invalid_event(self):
        rows = json.loads(gzip.decompress((FIXTURES / 'queue.json.gz').read_bytes()))
        prior = json.loads(gzip.decompress((FIXTURES / 'resume.json.gz').read_bytes()))
        key = '14750-60-empty'
        row = rows[key]
        validate_case(row, 14750, True, prior[key])
        row['heads'][0][0] = '000000000000f87f'
        with self.assertRaises(ValueError):
            validate_case(row, 14750, True, prior[key])
        row['heads'] = []
        with self.assertRaises(ValueError):
            validate_case(row, 14750, True, prior[key])


if __name__ == '__main__':
    unittest.main()
