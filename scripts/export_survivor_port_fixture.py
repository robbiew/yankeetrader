"""Export modeled day309/310 port inputs from existing qualified five-day chains.

No captured child before-world enters synthesis. The complete Python chain is
predicted before comparison-side native targets open; observations are unchanged.
"""
import argparse, base64, copy, gzip, hashlib, json
from pathlib import Path
from unittest.mock import patch
import replay_maintenance_survivor_records as survivor
import replay_maintenance_gateway_records as gateway
import verify_maintenance_survivor_chains as survivor_native
import verify_maintenance_gateway_hazards as gateway_native
from replay_qb_graph import mbf

ROOT=Path(__file__).resolve().parents[1]
FIXTURE=ROOT/'internal/qbmaint/testdata/survivor_ports.json'
SHA=lambda b:hashlib.sha256(b).hexdigest()
START,SIZE=3051*137,1000*137

def build():
    survivor_native.verify();gateway_native.verify()
    worlds={};rows=[];qualification={}
    for family,module,count in (('survivor',survivor,144),('gateway',gateway,216)):
        original=module.replay_ports;phases=[]
        def phase(before,days,timers):
            block,stats=original(before,days,timers)
            digest=SHA(before);worlds[digest]=base64.b64encode(gzip.compress(before,mtime=0)).decode()
            phases.append(dict(family=family,before_sha256=digest,days=list(days),timer_minutes=[t.hex()for t in timers],
                expected_sha256=SHA(block),class_counts=stats['class_counts'],rate_promotions=stats['rate_promotions'],
                elapsed_min=mbf.enc(stats['elapsed_min']).hex(),elapsed_max=mbf.enc(stats['elapsed_max']).hex()))
            return block,stats
        with patch.object(module,'replay_ports',phase):report=module.compare_cases()
        assert len(report['cases'])==count and all(c['byte_mismatches']==0 for c in report['cases']),'complete native chain mismatch'
        assert len(phases)==count//6==len(report['statistics'])
        for row,stat in zip(phases,report['statistics']):
            row['name']=family+'/'+stat.get('profile',stat.get('case'))+'/child-'+str(stat['child'])+'/'+stat['observation']
        rows.extend(phases)
        qualification[family]=dict(six_file_comparisons=count,rng_witnesses=sum(s['rng_witness_checks']for s in report['statistics']))
    sources=('scripts/export_survivor_port_fixture.py','scripts/replay_maintenance_survivor_ports.py',
        'scripts/replay_maintenance_gateway_ports.py','scripts/replay_maintenance_survivor_records.py',
        'scripts/replay_maintenance_gateway_records.py','scripts/replay_maintenance_evolved_combat_records.py',
        'scripts/replay_maintenance_evolved_clock_records.py','scripts/replay_maintenance_survivor_npcs.py',
        'scripts/replay_maintenance_gateway_npcs.py','scripts/replay_maintenance_survivor_aux.py',
        'scripts/replay_maintenance_gateway_aux.py','scripts/verify_maintenance_survivor_chains.py',
        'scripts/verify_maintenance_gateway_hazards.py','research/yt-maint/survivor-chain-controls/pins.json',
        'research/yt-maint/gateway-hazard-controls/pins.json','archive/dos-original/YTMAINT.EXE')
    return dict(format='qb-survivor-port-replay-v1',sources={n:SHA((ROOT/n).read_bytes())for n in sources},
        worlds=worlds,cases=rows,native_block_comparisons=360,qualification=qualification)

def validate(document,expected):
    def normalized(d):
        d=copy.deepcopy(d)
        d['worlds']={k:base64.b64encode(gzip.decompress(base64.b64decode(v,validate=True))).decode()for k,v in d['worlds'].items()}
        return d
    assert normalized(document)==normalized(expected),'modeled port inputs and complete native-qualified outcomes'

def check(path=FIXTURE):
    expected=build();validate(json.loads(Path(path).read_text()),expected);return expected

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--check',action='store_true');a=p.parse_args()
    if a.check:d=check()
    else:d=build();FIXTURE.write_text(json.dumps(d,indent=2)+'\n')
    print('Verified 60 modeled later port phases; 360 native block comparisons within complete Python six-file qualification')
