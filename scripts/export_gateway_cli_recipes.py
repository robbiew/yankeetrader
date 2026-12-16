"""Export clock-only v5 stock and gateway recipes. Keep comparison oracles separate."""
import argparse
import json
import shutil
from pathlib import Path

import export_evolved_chain_cli_recipes as prefix
from export_evolved_chain_cli_recipes import ROOT, SHA


def build():
    parents = {v['name']: v for v in prefix.build()}
    fixture = prefix.load('gateway_chains')
    sources = {}
    for name in ('gateway_victory','clear_gateway_stock','defender_stock','friendly_stock','departed_stock','neutral_owner_stock'):
        sources.update(prefix.load(name)['sources'])
    for path in (Path(__file__), ROOT/'scripts/export_gateway_chains.py'):
        sources['scripts/'+path.name] = SHA(path.read_bytes())
    for n,h in sources.items():
        assert SHA((ROOT/n).read_bytes())==h, 'stale source: '+n
    rows = []
    for row in fixture['cases']:
        parent = parents['route-mercenary-100000-'+row['observation']]
        profile = 'gateway-'+row['case']
        name = profile+'-'+row['observation']
        recipe = dict(parent['recipe'],format='qbmaint-replay-v5',profile=profile,name=name)
        recipe['source_sha256'] = {**recipe['source_sha256'], **sources}
        days = list(recipe['days'])
        oracles = list(parent['oracles'])
        for result in row['days']:
            d = fixture['schedules'][result['schedule']]
            days.append(dict(day=d['day'], initial_state=d['startup_state'],
                ports=dict(days=d['ports']['days'],timer_minutes=d['ports']['timers']),
                planets=[dict(record=r['record'],day=r['day'],timer_minutes=r['timer']) for r in d['planets']],
                creation=[],home_helpers=d['home_helpers'],tail_helpers=d['tail_helpers'],aux=d['reports']))
            oracles.append(dict(files=result['expected_files'],final_state=result['final_state'],draws=result['draws']))
        recipe['days']=days
        rows.append(dict(name=name,recipe=recipe,before=parent['before'],oracles=oracles))
    assert len(rows)==132
    return rows


def export(out):
    return export_rows(out, build())


def export_rows(out, rows):
    out=Path(out)
    out.mkdir()
    try:
        for row in rows:
            folder=out/row['name']
            before=folder/'before'
            before.mkdir(parents=True)
            for name,data in row['before'].items():
                (before/name).write_bytes(data)
            for part in ('recipe','oracles'):
                (folder/(part+'.json')).write_text(json.dumps(row[part],indent=2)+'\n')
    except BaseException:
        shutil.rmtree(out)
        raise
    return len(rows)


if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--out',required=True,type=Path)
    print('Exported',export(p.parse_args().out),'gateway/stock chains')
