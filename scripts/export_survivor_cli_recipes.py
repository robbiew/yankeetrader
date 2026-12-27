"""Create five-day source recipes without handing comparison data to the CLI."""
import argparse
from pathlib import Path

import export_chain_cli_recipes as convergence
import export_evolved_chain_cli_recipes as occupied
from export_gateway_cli_recipes import export_rows
from export_chain_cli_recipes import ROOT, SHA


def build():
    parents = {r['name']: r for r in convergence.build()+occupied.build()}
    paths = ['research/yt-maint/'+family+'-controls/pins.json'
             for family in ('survivor-chain','evolved-clock')]
    paths.extend(['scripts/export_survivor_chains.py', 'scripts/export_survivor_cli_recipes.py',
                  'scripts/replay_maintenance_survivor_records.py'])
    sources = {n:SHA((ROOT/n).read_bytes()) for n in paths}
    return child_recipes(parents, sources, 'survivor_chains', 12)


def child_recipes(parents, sources, fixture, expected):
    rows = []
    for case in occupied.load(fixture):
        obs = case['observation']
        parent = parents[case['prefix']+'-'+obs if case['prefix'] else obs]
        name = case['profile']+'-'+obs
        recipe = dict(parent['recipe'], format='qbmaint-replay-v6', profile='survivor-five-day', name=name)
        if fixture == 'hiring_chains':
            recipe.update(format='qbmaint-replay-v7', profile='hiring-'+case['profile'])
        recipe['source_sha256'] = {**recipe['source_sha256'], **sources}
        days = recipe['days'][:5-len(case['days'])]
        for d in case['days']:
            days.append(dict(day=d['day'], initial_state=d['startup_state'],
                ports=dict(days=d['ports']['days'],timer_minutes=d['ports']['timers']),
                planets=[dict(record=r['record'],day=r['day'],timer_minutes=r['timer']) for r in d['planets']],
                creation=[], home_helpers=d['home_helpers'], tail_helpers=d['tail_helpers'], aux=d['reports']))
        recipe['days'] = days
        oracles = [dict(files=h, final_state=s, draws=n)
                   for h,s,n in zip(case['hashes'],case['states'],case['draws'],strict=True)]
        rows.append(dict(name=name, recipe=recipe, before=parent['before'], oracles=oracles))
    assert len(rows)==expected
    return rows


def export(out):
    return export_rows(out, build())


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--out', type=Path, required=True)
    print('Exported', export(parser.parse_args().out), 'survivor chains')
