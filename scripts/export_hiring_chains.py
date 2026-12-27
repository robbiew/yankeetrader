"""Export source clocks and independent comparison receipts for taxed worlds."""
import argparse
import json
from pathlib import Path
from unittest.mock import patch

import replay_maintenance_tax_hiring_records as chain
import replay_maintenance_tax_hiring_npcs as npcs
from export_survivor_chains import child_clocks

PATH = Path(__file__).resolve().parents[1]/'internal/qbmaint/testdata/hiring_chains.json'


def fixture():
    rows, splits = [], []
    synth, hire = chain.synthesize_chain, npcs.hire

    def mark(world, stream, tax):
        splits.append(stream.index)
        return hire(world, stream, tax)

    def capture(before, case, inputs):
        splits.clear()
        outputs, stats = synth(before, case, inputs)
        assert len(splits)==2
        rows.append(dict(profile=case, prefix=chain.PARENT_CASE,
                         days=child_clocks(before, inputs, splits),
                         hashes=[{n:chain.SHA(b) for n,b in out.items()} for out in outputs],
                         draws=[s['npcs']['total_draws'] for s in stats],
                         states=[s['npcs']['final_rng_state'] for s in stats]))
        return outputs, stats

    with patch.object(chain, 'synthesize_chain', capture), patch.object(npcs, 'hire', mark):
        report = chain.compare_cases()
    assert len(report['cases'])==72 and all(c['byte_mismatches']==0 for c in report['cases'])
    for row, stat in zip(rows,report['statistics'][::2],strict=True):
        assert row['profile']==stat['profile']
        row['observation']=stat['observation']
    print('Child witnesses',sum(s['rng_witness_checks'] for s in report['statistics']))
    return rows


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check',action='store_true')
    if parser.parse_args().check:
        assert json.loads(PATH.read_text())==fixture()
    else:
        PATH.write_text(json.dumps(fixture(),separators=(',',':'))+'\n')
