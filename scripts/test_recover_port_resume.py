"""Portable corruption controls for the dispatch observer and packer."""
import gzip
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

import recover_port_resume as resume


class DispatchTraceTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        path = Path(__file__).resolve().parents[1] / 'internal/qbmaint/testdata/resume.json.gz'
        with gzip.open(path) as stream:
            cls.runs = json.load(stream)

    def test_complete(self):
        for key, row in self.runs.items():
            resume.validate_trace(row['events'], int(key.split('-')[0]))

    def test_corruption(self):
        events = self.runs['14750-60-empty']['events']
        for bad in (None, events[:-1]):
            with self.assertRaises(ValueError):
                resume.validate_trace(bad, 14750)
        tick = next(i for i in range(887, 6878, 6) if len(events[i]) > 17)
        for i, field in [(0, 4), (887, 0), (889, 9), (tick, 13),
                         (tick, -10), (tick, -4), (6877, -1)]:
            with self.subTest(i=i, field=field), self.assertRaises(ValueError):
                bad = events.copy()
                bad[i] = events[i].copy()
                bad[i][field] += 1
                resume.validate_trace(bad, 14750)

    def test_handler_only_rejected_by_both_paths(self):
        events = self.runs['14750-60-empty']['events'].copy()
        events[887] = events[887][:10]
        with patch.object(resume, 'capture', return_value=({}, {}, events)):
            with self.assertRaisesRegex(ValueError, 'dispatch'):
                resume.measure(None, None, 14750, 60, 'empty')
        with tempfile.TemporaryDirectory() as scratch:
            root = Path(scratch)
            target = root / 'packed.gz'
            (root / '14750-60-empty.json').write_text(json.dumps({'events': events}))
            with patch.object(sys, 'argv', ['pack', str(target), '--pack', scratch]), \
                    patch.object(resume.shutil, 'which', return_value=__file__), \
                    patch.object(resume, 'HOST', resume.SHA(Path(__file__).read_bytes())), \
                    patch.object(resume, 'capture') as capture:
                with self.assertRaisesRegex(ValueError, 'dispatch'):
                    resume.main()
                capture.assert_not_called()
            self.assertFalse(target.exists())


if __name__ == '__main__':
    unittest.main()
