"""Retain calculated child recipes and comparisons, sharing the existing v4 prefix."""
import argparse
import hashlib
import json
import importlib
from pathlib import Path
from unittest.mock import patch

import replay_maintenance_gateway_records as gateway
import replay_maintenance_gateway_mercenary as victory
import replay_maintenance_stock_records as stock
import replay_maintenance_stock_mercenary as pickup

ROOT = Path(__file__).resolve().parents[1]
PATH = ROOT/'internal/qbmaint/testdata/gateway_chains.json'


def clocks(rows):
    return [dict(family=1 if f=='h1' else 2, caller=c, timer=t.hex()) for f,c,t in rows]


def build(chain, phase, comparisons, witnesses):
    rows, boundaries = [], []
    synth, maintain = chain.synthesize_chain, phase.maintain

    def mark(world, stream):
        boundaries.append(stream.index)
        return maintain(world, stream)

    def capture(before, inputs, case):
        start = len(boundaries)
        outputs, stats = synth(before, inputs, case)
        days = []
        for i, split in enumerate(boundaries[start:], 3):
            src, npc = inputs[i], stats[i]['npcs']
            c = src.clock
            days.append(dict(day=306+i, startup_state=c.initial_state,
                ports=dict(days=[chain.legacy_day(before['YTDATA.DAT'],d) for d in c.port_dates],
                           timers=[t.hex() for t in c.port_timer_minutes]),
                planets=[dict(record=r,day=d,timer=t.hex()) for r,d,t in src.planet_clocks],
                home_helpers=clocks(src.schedule[:split]), tail_helpers=clocks(src.schedule[split:]),
                reports=dict(news_date=c.news_date.isoformat(), news_clock=c.news_clock,
                             score_date=c.score_date.isoformat(), score_clock=c.score_clock),
                expected_files={n:chain.SHA(b) for n,b in outputs[i].items()},
                draws=npc['total_draws'], final_state=npc['final_rng_state']))
        assert len(days)==len(inputs)-3
        rows.append(dict(case=case,days=days))
        return outputs,stats

    with patch.object(chain,'synthesize_chain',capture), patch.object(phase,'maintain',mark):
        report = chain.compare_cases()
    assert len(report['cases'])==comparisons and all(c['byte_mismatches']==0 for c in report['cases'])
    assert len(rows)==3*len(chain.CASES)
    for row,stat in zip(rows,report['statistics'][::len(rows[0]['days'])],strict=True):
        assert row['case']==stat['case']
        row['observation']=stat['observation']
    assert sum(s['rng_witness_checks'] for s in report['statistics'])==witnesses
    print(len(rows),'chains, witnesses',witnesses)
    return rows


def fixture():
    rows = build(gateway,victory,216,1962)+build(stock,pickup,216,1656)
    for family, count, witnesses in [('defender_stock',144,1074),('friendly_stock',144,1104),
                                    ('departed_stock',144,1152),('neutral_owner_stock',108,855)]:
        chain = importlib.import_module('replay_maintenance_'+family+'_records')
        phase = importlib.import_module('replay_maintenance_'+family+'_mercenary')
        rows.extend(build(chain,phase,count,witnesses))
    # Share identical source schedules across cases. No oracle belongs in a recipe.
    schedules = {}
    for row in rows:
        for day in row['days']:
            src = {k:day.pop(k) for k in list(day) if k not in ('draws','final_state','expected_files')}
            key = hashlib.sha256(json.dumps(src,sort_keys=True).encode()).hexdigest()
            schedules[key]=src
            day['schedule']=key
    return dict(schedules=schedules,cases=rows)


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check',action='store_true')
    args=parser.parse_args()
    result=fixture()
    if args.check:
        assert json.loads(PATH.read_text())==result
    else:
        PATH.write_text(json.dumps(result,indent=2)+'\n')
