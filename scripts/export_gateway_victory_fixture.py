"""Reuse retained five-day Python replay for guarded and unguarded Mercenary phases.

The full modeled parent and both children finish before native targets and RNG
witnesses audit them. No observed endpoint corrects phase synthesis.
"""
import argparse,base64,gzip,hashlib,json
from pathlib import Path
from unittest.mock import patch
import replay_maintenance_gateway_records as chain
import replay_maintenance_gateway_mercenary as phase
import verify_maintenance_gateway_hazards as native
ROOT=Path(__file__).resolve().parents[1]
FIXTURE=ROOT/'internal/qbmaint/testdata/gateway_victory.json'
SHA=lambda b:hashlib.sha256(b).hexdigest()
PACK=lambda b:base64.b64encode(gzip.compress(b,mtime=0)).decode()
UNGUARDED=FIXTURE.with_name('gateway_unguarded.json')

def build(unguarded=None):
    native.verify();rows=[];worlds={};real=phase.maintain
    def wrapped(world,stream):
        before=bytes(world);state=stream.rng.state;draws=stream.rng.draws;start=stream.index;seed=len(stream.seeds)
        result=real(world,stream);worlds[SHA(before)]=PACK(before)
        rows.append(dict(before_sha256=SHA(before),initial_state=state,
            helpers=[dict(family=1 if f=='h1'else 2,caller=site,timer=t.hex())for f,site,t in stream.schedule[start:stream.index]],
            expected_sha256=SHA(world),final_state=stream.rng.state,draws=stream.rng.draws-draws,statistics=result,
            seeds=stream.seeds[seed:],gates=[chain.mbf.enc(a['gate']).hex()for a in result['activations']]))
        return result
    with patch.object(phase,'maintain',wrapped):report=chain.compare_cases()
    assert len(rows)==36 and len(report['cases'])==216 and all(c['byte_mismatches']==0 for c in report['cases'])
    witnesses=sum(s['rng_witness_checks']for s in report['statistics']);assert witnesses==1962
    for row,s in zip(rows,report['statistics']):
        row['name']=s['case']+'/child-'+str(s['child'])+'/'+s['observation'];row['rng_witness_checks']=s['rng_witness_checks']
    if unguarded is not None:
        selected = [r for r in rows if r['name'].split('/')[0] in
                    ('empty','pickup','mine-pickup','fatal-before-pickup')]
        assert len(selected)==24 and sum(r['rng_witness_checks'] for r in selected)==1302
        # Go supplies these worlds through the port, planet and mobile phases.
        unguarded.update(format='qb-gateway-unguarded-v1', cases=selected,
                         native_audit=dict(exact_comparisons=144,files=864,
                                           normalized_bytes=0,rng_witness_checks=1302))
    rows=[row for row in rows if row['name'].split('/')[0] in ('guarded-pickup','mine-guarded')]
    assert len(rows)==12
    worlds={row['before_sha256']:worlds[row['before_sha256']] for row in rows}
    names=('scripts/export_gateway_victory_fixture.py','scripts/replay_maintenance_gateway_records.py','scripts/replay_maintenance_gateway_mercenary.py','scripts/replay_maintenance_stock_mercenary.py','scripts/replay_maintenance_gateway_npcs.py','scripts/replay_maintenance_gateway_ports.py','scripts/replay_maintenance_gateway_planets.py','scripts/replay_maintenance_gateway_aux.py','scripts/replay_maintenance_evolved_combat_records.py','scripts/verify_maintenance_gateway_hazards.py','research/yt-maint/gateway-hazard-controls/pins.json','archive/dos-original/YTMAINT.EXE')
    sources={n:SHA((ROOT/n).read_bytes())for n in names}
    if unguarded is not None:
        unguarded['sources']=sources
    return dict(format='qb-gateway-victory-v1',sources=sources,worlds=worlds,cases=rows,native_audit=dict(exact_comparisons=216,files=1296,normalized_bytes=0,rng_witness_checks=witnesses),selected_native_audit=dict(exact_comparisons=72,files=432,rng_witness_checks=sum(r['rng_witness_checks']for r in rows)))
def validate(d,e):
    def norm(v):
        v=json.loads(json.dumps(v));v['worlds']={k:base64.b64encode(gzip.decompress(base64.b64decode(b,validate=True))).decode()for k,b in v['worlds'].items()};return v
    assert norm(d)==norm(e),'complete modeled victorious phases and native qualification'
def validate_unguarded(document, expected):
    assert document==expected, 'unguarded gateway receipts or source provenance differ'

def check():
    other={}
    guarded=build(other)
    validate(json.loads(FIXTURE.read_text()),guarded)
    validate_unguarded(json.loads(UNGUARDED.read_text()),other)
    return guarded

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--check',action='store_true')
    if p.parse_args().check:
        d=check()
    else:
        other={}
        d=build(other)
        FIXTURE.write_text(json.dumps(d,indent=2)+'\n')
        UNGUARDED.write_text(json.dumps(other,indent=2)+'\n')
    print('Verified 12 guarded and 24 unguarded gateway phases',d['native_audit'])
