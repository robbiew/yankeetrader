"""Reproduce the 250-cycle training grid and TIMER to write-seek fit."""
import gzip
import json

from recover_active_civil import FIXTURES, world


def coefficients(samples):
    size = len(samples[0])-1
    matrix = [[sum(r[i]*r[j] for r in samples) for j in range(size+1)] for i in range(size)]
    for i in range(size):
        matrix[i] = [v/matrix[i][i] for v in matrix[i]]
        for j in range(size):
            if i != j:
                matrix[j] = [b-matrix[j][i]*a for a, b in zip(matrix[i], matrix[j])]
    return [round(row[-1], 2) for row in matrix]


def fit():
    old = json.loads(gzip.decompress((FIXTURES / 'launch_io.json.gz').read_bytes()))['rows']
    new = json.loads(gzip.decompress((FIXTURES / 'ordinary_costs.json.gz').read_bytes()))
    data = world()['YTDATA.DAT']
    samples = []
    for rate in range(10000, 15001, 250):
        key = f'{rate}-60'
        if key in old:
            p = [(e[1]+1)*rate-e[2]-e[3] for e in old[key]]
        else:
            p = new[str(rate)]['positions']
        print(rate, p[23], p[122]-p[25], p[884]-p[122])
        for i in range(999):
            j = 885+6*i
            tick = p[j]*1193182//(65536000*rate)
            # Positive MBF stocks sort by exponent, then mantissa.
            base = (3051+i)*137
            x, y, z = [int.from_bytes(data[base+k:base+k+4], 'little') for k in (49, 53, 57)]
            cost = p[j+1]-p[j]
            if cost > 25000:
                cost -= 34550
            samples.append([1, 10000/rate, tick == 19, tick > 19, i >= 512, i == 0,
                            z > max(x, y), y > max(x, z), y > x, cost])
    return coefficients(samples)


if __name__ == '__main__':
    print(fit())
