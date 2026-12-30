"""Verify the slower scans and the loader copy before the first TIMER."""
import json

from recover_late_clocks import read_controls as scans, run

KEYS = ('6750-60-base', '6750-60-empty', '7000-60-base', '7200-60-mixed', '7500-60-base')
DIGEST = 'd37bcadce1919101c1f2938c9fedd7b4c47dcb775013caf1df3fc4e61805074c'


def read_controls(folder, keys=KEYS, *, orders=None):
    rows = scans(folder, keys, orders=orders)
    for key, row in rows.items():
        loader = json.loads((folder / f'{key}-loader.json').read_bytes())
        events = loader['events']
        reference = json.loads((folder / f'{key}.json').read_bytes())['events']
        paths = events[0][5]
        if (loader['files'] != row['files']
                or [e[:5] for e in events] != [e[:5] for e in reference]
                or [p[0] for p in paths] != list(range(25, 122))):
            raise ValueError(('loader trace', key))
        missed = []
        for i, grants, irq, ops in paths:
            if i in (97, 102):
                op, size = (9, 32760) if i == 97 else (17, 12520)
                if not any(x[0] == op and x[4] == size for x in ops):
                    raise ValueError(('copy', key, i))
            if i >= 102:
                if irq:
                    raise ValueError(('loader interrupt', key, i))
                missed += [i for _, _, end, left in grants if end < 0 and left > 0]
        row['missed'] = missed
    return rows


if __name__ == '__main__':
    run(__doc__, KEYS, DIGEST, read_controls, [('loader_paths', '-loader')])
