"""Export modeled planet-phase inputs from existing native-qualified chains.

Phase worlds and RNG states come only from Python synthesis. Complete native
six-file oracles are opened after each five-day prediction, never by the phase.
"""
import argparse, hashlib, json
from pathlib import Path
from unittest.mock import patch
import verify_maintenance_gateway_hazards as native
import replay_maintenance_gateway_records as chain
import replay_maintenance_gateway_planets as planets
from replay_qb_graph import mbf

ROOT=Path(__file__).resolve().parents[1]
FIXTURE=ROOT/'internal/qbmaint/testdata/gateway_planets.json'
SHA=lambda b:hashlib.sha256(b).hexdigest()
def build():
    native.verify();rows=[];original=planets.maintain
    def phase(world,stream,clocks):
        before=bytes(world);state=stream.rng.state
        stats=original(world,stream,clocks)
        rows.append(dict(before_sha256=SHA(before),initial_state=state,
            clocks=[dict(record=r,day=d,timer_minutes=t.hex())for r,d,t in clocks],
            expected_sha256=SHA(world),final_state=stats['final_rng_state'],draws=stats['rng_draws'],
            rows=[dict(record=r['record'],day=r['day'],elapsed=mbf.enc(r['elapsed']).hex(),
                event_draws=[mbf.enc(v).hex()for v in r['event_draws']],ground=r['ground'],
                cargo_rates=[mbf.enc(v).hex()for v in r['cargo_rates']])for r in stats['rows']]))
        return stats
    with patch.object(planets,'maintain',phase):report=chain.compare_cases()
    assert len(rows)==36 and len(report['cases'])==216 and all(c['byte_mismatches']==0 for c in report['cases'])
    witnesses=sum(c['rng_witness_checks']for c in report['statistics']);assert witnesses==1962
    for row,stat in zip(rows,report['statistics']):row['name']='gateway/'+stat['case']+'/child-'+str(stat['child'])+'/'+stat['observation']
    sources=('scripts/export_gateway_planet_fixture.py','scripts/replay_maintenance_gateway_planets.py',
        'scripts/replay_maintenance_gateway_records.py','scripts/replay_maintenance_gateway_ports.py',
        'scripts/replay_maintenance_gateway_npcs.py','scripts/replay_maintenance_gateway_aux.py',
        'scripts/replay_maintenance_evolved_combat_records.py','scripts/replay_maintenance_gateway_mercenary.py','scripts/replay_maintenance_collision_npcs.py',
        'scripts/replay_maintenance_collision_records.py','scripts/verify_maintenance_gateway_hazards.py',
        'research/yt-maint/gateway-hazard-controls/pins.json','archive/dos-original/YTMAINT.EXE')
    return dict(format='qb-gateway-planet-v1',sources={n:SHA((ROOT/n).read_bytes())for n in sources},cases=rows,native_six_file_comparisons=216,native_rng_witnesses=witnesses)

def validate(document,expected):
    assert document == expected, 'gateway clock, modeled phase or provenance mismatch'

def check(path=FIXTURE):
    expected=build();validate(json.loads(Path(path).read_text()),expected);return expected

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--check',action='store_true');a=p.parse_args()
    if a.check:d=check()
    else:d=build();FIXTURE.write_text(json.dumps(d,indent=2)+'\n')
    print('Verified 36 modeled gateway child planet phases; 216 native six-file comparisons and 1962 child witnesses')
