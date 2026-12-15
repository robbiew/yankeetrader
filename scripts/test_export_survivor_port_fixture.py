import base64,copy,gzip,unittest
from pathlib import Path
from unittest.mock import patch
import export_survivor_port_fixture as e

class SurvivorPortFixture(unittest.TestCase):
    @classmethod
    def setUpClass(cls):cls.expected=e.check()
    def test_inventory_and_corruption(self):
        d=self.expected
        self.assertEqual(len(d['cases']),60)
        self.assertEqual(sum(r['family']=='gateway'for r in d['cases']),36)
        self.assertEqual({r['days'][0]for r in d['cases']},{309,310})
        for change in (lambda d:d['cases'].pop(),lambda d:d['sources'].pop(next(iter(d['sources']))),
            lambda d:d['cases'][0].__setitem__('expected_sha256','0'*64),
            lambda d:d['cases'][0]['timer_minutes'].__setitem__(999,'ffffffff'),
            lambda d:d['qualification']['gateway'].__setitem__('rng_witnesses',0)):
            damaged=copy.deepcopy(d);change(damaged)
            with self.assertRaises(AssertionError):e.validate(damaged,d)
    def test_container_portability_and_input_bytes(self):
        d=copy.deepcopy(self.expected);key=next(iter(d['worlds']));raw=gzip.decompress(base64.b64decode(d['worlds'][key]))
        d['worlds'][key]=base64.b64encode(gzip.compress(raw,mtime=17)).decode();e.validate(d,self.expected)
        d['worlds'][key]=base64.b64encode(gzip.compress(raw[:-1]+bytes([raw[-1]^1]),mtime=0)).decode()
        with self.assertRaises(AssertionError):e.validate(d,self.expected)
    def test_prediction_precedes_targets_and_mismatch_fails(self):
        real_read=Path.read_bytes;models={'survivor':0,'gateway':0};targets=dict(models)
        def wrapper(family,original):
            def call(*args):models[family]+=1;return original(*args)
            return call
        def read(path):
            for family,module in (('survivor',e.survivor),('gateway',e.gateway)):
                if path.name=='after-YTDATA.DAT.gz'and module.DEFAULT in path.parents:
                    self.assertEqual(models[family],2*(targets[family]//12+1))
                    targets[family]+=1
            return real_read(path)
        # Independent provenance audits open observations themselves; isolate
        # prediction/target ordering in the actual export comparison path.
        with patch.object(e.survivor_native,'verify'),patch.object(e.gateway_native,'verify'),patch.object(e.survivor,'replay_ports',wrapper('survivor',e.survivor.replay_ports)),patch.object(e.gateway,'replay_ports',wrapper('gateway',e.gateway.replay_ports)),patch.object(Path,'read_bytes',read):
            e.validate(e.build(),self.expected)
        self.assertEqual(models,dict(survivor=24,gateway=36));self.assertEqual(targets,dict(survivor=144,gateway=216))
        def corrupt(path):
            raw=real_read(path)
            if path.name=='after-YTDATA.DAT.gz'and e.survivor.DEFAULT in path.parents:
                world=bytearray(gzip.decompress(raw));world[e.START+136]^=1
                return gzip.compress(world,mtime=0)
            return raw
        with patch.object(e.survivor_native,'verify'),patch.object(e.gateway_native,'verify'),patch.object(Path,'read_bytes',corrupt):
            with self.assertRaises(AssertionError):e.build()

if __name__=='__main__':unittest.main()
