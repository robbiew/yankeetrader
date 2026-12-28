"""Rebuild the stock-sensitive TIMER-to-seek fit from training runs alone."""
import gzip
import json

from fit_ordinary_costs import coefficients
from recover_active_civil import FIXTURES
from recover_partial_ports import TRAIN, LAYOUTS, layout
from recover_port_irq import ORDER, layout as full_layout
from replay_qb_graph import mbf


def fit():
    samples = []
    for archive, names, build in [('port_irq', ORDER, full_layout),
                                  ('partial_ports', LAYOUTS, layout)]:
        rows = json.loads(gzip.decompress((FIXTURES / (archive+'.json.gz')).read_bytes()))
        for n in TRAIN:
            for name in names:
                data = build(name)['YTDATA.DAT']
                p = rows[f'{n}-{name}']['positions']
                for i in range(999):
                    j = 885+6*i
                    tick = p[j]*1193182//(65536000*n)
                    base = (3051+i)*137
                    goods = [mbf.dec(data[base+o:base+o+4]) for o in range(49, 73, 4)]
                    pairs = list(zip(goods[:3], goods[3:]))
                    x, y, z = (c+2*r for c, r in pairs)
                    cost = p[j+1]-p[j]
                    if cost > 25000:
                        cost -= 34550
                    samples.append([1, 10000/n, tick == 19, tick > 19, i >= 512, i == 0,
                                    y > x, z > max(x, y), sum(c > 9*r for c, r in pairs),
                                    goods[:3].count(0), sum(7*r < c < 9*r for c, r in pairs), cost])
    return coefficients(samples)


if __name__ == '__main__':
    print(fit())
