"""Independent exploratory check of the historical overall profile; not a platform semantic verifier."""
import csv, glob, io, json, math, zipfile
files = sorted(glob.glob('data/historical/*.zip') + ['data/BTCUSDT-1m-2020-10.zip'])
prices = {}
for path in files:
    with zipfile.ZipFile(path) as archive, archive.open(archive.namelist()[0]) as source:
        for row in csv.reader(io.TextIOWrapper(source)):
            t = int(row[0])
            if int(row[6]) == t + 59999:
                if t in prices:
                    raise ValueError('duplicate timestamp')
                prices[t] = float(row[4])
sums = [0.] * 60
count = 0
for t in range(1601510400000, 1622505600000, 3600000):
    times = [t - 60000] + [t + i * 60000 for i in range(60)]
    if not all(x in prices for x in times):
        continue
    absolute = [abs(math.log(prices[times[i+1]]) - math.log(prices[times[i]])) for i in range(60)]
    total = sum(absolute)
    if total == 0:
        continue
    count += 1
    for i, value in enumerate(absolute):
        sums[i] += 60 * value / total
with open('explore/historical-profile.json') as f:
    recorded = json.load(f)
error = max(abs(sums[i] / count - recorded['profile'][i]) for i in range(60))
if count != recorded['eligible_hours'] or error > 1e-10:
    raise ValueError((count, error))
print('PASS: hours', count, 'maximum difference', error)
