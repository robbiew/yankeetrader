"""Check base-world loader grants, late arithmetic and all port calls through tick 50."""
import json

from recover_extended_clocks import read_controls
from recover_late_clocks import run

KEYS = ('6000-60-base', '6250-60-base', '6500-60-base')
DIGEST = 'b1cc74987eda7cdd220ecaabcf06f7047c75d21398415e78606eec159bd6e772'


MARKED = '6500-60-base'


def controls(folder):
    marker, ref = [json.loads((folder/f'{MARKED}{suffix}.json').read_bytes())
                   for suffix in ('-checks', '')]
    events = marker['events']
    order = {i: events[i][5:] for i in (3519, 4437, 4569)}
    if (marker['files'] != ref['files'] or any(len(v) != 4 for v in order.values())
            or [x[:5] for x in events] != [x[:5] for x in ref['events']]):
        raise ValueError('changed IRQ observation')
    rows = read_controls(folder, KEYS, orders={MARKED: order})
    rows[MARKED]['irq_checks'] = [[i, *v] for i, v in order.items()]
    return rows


if __name__ == '__main__':
    run(__doc__, KEYS, DIGEST, controls, [('loader_paths', '-loader')], per_case={MARKED: [('irq_checks', '-checks')]})
