"""Extract survivor clocks separately from the Python replay's comparison hashes."""
import argparse
import json
from pathlib import Path
from unittest.mock import patch

import replay_maintenance_survivor_records as chain
import replay_maintenance_evolved_combat_mercenary as combat
import replay_maintenance_occupied_mercenary as convergence
from export_gateway_chains import clocks

PATH = Path(__file__).resolve().parents[1]/'internal/qbmaint/testdata/survivor_chains.json'


def child_clocks(before, inputs, splits):
    start = 5-len(splits)
    days = []
    for i in range(start, 5):
        src = inputs[i]
        split = splits[i-start]
        c = src.clock
        days.append(dict(day=306+i, startup_state=c.initial_state,
            ports=dict(days=[chain.legacy_day(before['YTDATA.DAT'], d) for d in c.port_dates],
                       timers=[t.hex() for t in c.port_timer_minutes]),
            planets=[dict(record=r, day=d, timer=t.hex()) for r,d,t in src.planet_clocks],
            home_helpers=clocks(src.schedule[:split]), tail_helpers=clocks(src.schedule[split:]),
            reports=dict(news_date=c.news_date.isoformat(), news_clock=c.news_clock,
                         score_date=c.score_date.isoformat(), score_clock=c.score_clock)))
    return days


def fixture():
    rows = []
    splits = []
    synth = chain.synthesize_chain

    def mark(fn):
        def measured(world, stream):
            splits.append(stream.index)
            return fn(world, stream)
        return measured

    def capture(before, inputs):
        profile = chain.profile_for(before)
        splits.clear()
        outputs, stats = synth(before, inputs)
        start = 1 if profile == 'mine-survivor' else 3
        days = child_clocks(before, inputs, splits[start-5:])
        rows.append(dict(profile=profile, prefix=chain.COMBAT_CASES.get(profile), days=days,
                         hashes=[{n:chain.SHA(b) for n,b in out.items()} for out in outputs],
                         draws=[s['npcs']['total_draws'] for s in stats],
                         states=[s['npcs']['final_rng_state'] for s in stats]))
        return outputs, stats

    with patch.object(chain, 'synthesize_chain', capture), \
         patch.object(combat, 'maintain', mark(combat.maintain)), \
         patch.object(convergence, 'maintain', mark(convergence.maintain)):
        report = chain.compare_cases()
    assert len(report['cases']) == 144 and all(c['byte_mismatches']==0 for c in report['cases'])
    assert sum(s['rng_witness_checks'] for s in report['statistics']) == 1182
    for row, stat in zip(rows, report['statistics'][::2], strict=True):
        assert row['profile'] == stat['profile']
        row['observation'] = stat['observation']
    return rows


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true')
    if parser.parse_args().check:
        assert json.loads(PATH.read_text()) == fixture()
    else:
        PATH.write_text(json.dumps(fixture(), separators=(',', ':'))+'\n')
