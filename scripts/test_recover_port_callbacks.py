"""Portable repacking and corruption controls for timing archives."""
import gzip
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from recover_clock_paths import DIGEST as CLOCK_DIGEST
from recover_late_clocks import DIGEST as LATE_DIGEST
from recover_mixed_radio import DIGEST as MIXED_DIGEST
from recover_retention import DIGEST as RETENTION_DIGEST
from recover_message_paths import DIGEST as MESSAGE_DIGEST
from recover_input_paths import DIGEST as INPUT_DIGEST
from recover_slower_clocks import DIGEST as SLOWER_DIGEST
from recover_extended_clocks import DIGEST as EXTENDED_DIGEST
from recover_guest_paths import DIGEST as PATHS_DIGEST, normalize
from recover_guest_cost import DIGEST as GUEST_DIGEST
from recover_port_callbacks import FIXTURES, HELD_DIGEST, OBSERVED, pack
from recover_port_pc import DIGEST as PC_DIGEST
from recover_port_propagation import DIGEST
from recover_threshold_paths import DIGEST as THRESHOLD_DIGEST
from recover_timer_arithmetic import DIGEST as TIMER_DIGEST
from recover_transfer_paths import DIGEST as PATH_DIGEST


class CallbackControls(unittest.TestCase):
    def test_pack_requires_whole_set(self):
        script = Path(__file__).with_name('recover_port_callbacks.py')
        with tempfile.TemporaryDirectory() as folder:
            target = Path(folder) / 'out.gz'
            result = subprocess.run([sys.executable, str(script), str(target),
                                     '--case', '14750-60-empty', '--pack', folder],
                                    capture_output=True, text=True)
            self.assertEqual(result.returncode, 2)
            self.assertIn('--case', result.stderr)
            self.assertIn('--pack', result.stderr)
            self.assertFalse(target.exists())

    def test_string_restart_and_refund(self):
        # A move split across two grants still consumes six iterations.
        ops = [[1, 17, 6, 1, 0, 4], [2, 17, 4, 8, 5, 0],
               [3, 8, 0, 5, 6, 0]]
        self.assertEqual(normalize([10, 10, 20], ops), ([10, 20], [6, 0]))
        ops[1][-1] = 1
        with self.assertRaisesRegex(ValueError, 'string charge'):
            normalize([10, 10, 20], ops)

    def test_frozen_cases(self):
        for name, digest, key in [('callbacks', OBSERVED, '14750-60-empty'),
                                  ('callbacks_held', HELD_DIGEST, '14625-55-quarter'),
                                  ('propagation', DIGEST, '11750-40-quarter'),
                                  ('threshold_paths', THRESHOLD_DIGEST, '10000-nearest'),
                                  ('timer_arithmetic', TIMER_DIGEST, '12125-half'),
                                  ('guest_paths', PATHS_DIGEST, '14750-60-empty'),
                                  ('port_pc', PC_DIGEST, '14750-60-empty'),
                                  ('mixed_radio', MIXED_DIGEST, 'deletion'),
                                  ('retention', RETENTION_DIGEST, '6500-55-base'),
                                  ('message_paths', MESSAGE_DIGEST, '6500-5-full'),
                                  ('input_paths', INPUT_DIGEST, 'r6'),
                                  ('slower_clocks', SLOWER_DIGEST, '6500-60-base'),
                                  ('extended_clocks', EXTENDED_DIGEST, '7000-60-base'),
                                  ('late_clocks', LATE_DIGEST, '8000-60-base'),
                                  ('clock_paths', CLOCK_DIGEST, '14750-60-empty'),
                                  ('guest_cost', GUEST_DIGEST, '14750-60-empty'),
                                  ('transfer_paths', PATH_DIGEST, '11011-60-base')]:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as folder:
                raw = gzip.decompress((FIXTURES / (name+'.json.gz')).read_bytes())
                rows = json.loads(raw)
                path = Path(folder) / 'packed.gz'
                pack(rows, path, digest)
                self.assertEqual(gzip.decompress(path.read_bytes()), raw)
                if name == 'transfer_paths':
                    rows[key]['paths'][1]['spans'][0] += 1
                elif name == 'threshold_paths':
                    rows[key]['sites'][0][-1] += 1
                elif name == 'timer_arithmetic':
                    rows[key]['work'][0][1] += 1
                elif name == 'guest_paths':
                    rows[key]['footprints']['122']['visits'][0][1] += 1
                elif name == 'port_pc':
                    rows[key]['work'][-1][-1] += 1
                elif name == 'mixed_radio':
                    rows[key]['following'] = ''
                elif name == 'retention':
                    rows[key]['cursor'][6][1][2][0] += 1
                elif name == 'message_paths':
                    rows[key]['work'][0][3] += 1
                elif name == 'input_paths':
                    rows[key]['sites'][0][0] += 18
                elif name == 'slower_clocks':
                    rows[key]['irq_checks'][0][1] += 1
                elif name == 'extended_clocks':
                    rows[key]['missed'].pop()
                elif name == 'late_clocks':
                    rows[key]['positions'][-1] += 1
                elif name == 'clock_paths':
                    rows[key]['work'][763][1] += 1
                elif name == 'guest_cost':
                    rows[key]['work'][0][2] += 1
                else:
                    rows[key]['entries'][0]['done'] += 1
                bad = path.with_suffix('.changed')
                with self.assertRaises(ValueError):
                    pack(rows, bad, digest)
                self.assertFalse(bad.exists())


if __name__ == '__main__':
    unittest.main()
