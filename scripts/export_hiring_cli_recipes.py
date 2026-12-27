"""Export the two funded five-day profiles without comparison data."""
import argparse
from pathlib import Path

import export_evolved_chain_cli_recipes as occupied
from export_chain_cli_recipes import ROOT, SHA
from export_gateway_cli_recipes import export_rows
from export_survivor_cli_recipes import child_recipes


def build():
    parents = {r['name']: r for r in occupied.build()}
    paths = ['research/yt-maint/tax-hiring-controls/pins.json',
             'scripts/export_hiring_cli_recipes.py', 'scripts/export_survivor_cli_recipes.py',
             'scripts/export_hiring_chains.py', 'scripts/export_survivor_chains.py']
    paths.extend(str(p.relative_to(ROOT)) for p in
                 sorted((ROOT/'scripts').glob('replay_maintenance_tax_hiring_*.py')))
    sources = {n: SHA((ROOT/n).read_bytes()) for n in paths}
    return child_recipes(parents, sources, 'hiring_chains', 6)


def export(out):
    return export_rows(out, build())


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--out', type=Path, required=True)
    print('Exported', export(parser.parse_args().out), 'hiring chains')
