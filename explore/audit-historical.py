import csv,io,zipfile,datetime,json,math,glob,collections,hashlib,os
root='data/';paths=sorted(glob.glob(root+'historical/*.zip')+[root+'BTCUSDT-1m-2020-10.zip']); prices={};alltimes=set(); bad=[];rows=0
for p in paths:
 expected='d7b0fc63c86b2d54f4391fd4ed69e0fd12497108061ca4006d9f709e653cfe40' if '2020-10.zip' in p else open(p+'.CHECKSUM').read().split()[0]
 assert hashlib.sha256(open(p,'rb').read()).hexdigest()==expected
 with zipfile.ZipFile(p) as z,z.open(z.namelist()[0]) as f:
  for no,r in enumerate(csv.reader(io.TextIOWrapper(f)),1):
   rows+=1;t=int(r[0]);assert t not in alltimes;alltimes.add(t)
   if int(r[6])!=t+59999:bad.append((os.path.basename(p),no,t));continue
   prices[t]=float(r[4])
start=1601510400000;end=1622505600000;missing=[t for t in range(start,end,60000) if t not in alltimes];intervals=[]
for t in missing:
 if intervals and intervals[-1][1]+60000==t:intervals[-1][1]=t;intervals[-1][2]+=1
 else:intervals.append([t,t,1])
counts=[0]*24;sums=[[0.]*60 for _ in range(24)];eligible=set();excluded=[]
for t in range(start,end,3600000):
 keys=[t-60000]+[t+j*60000 for j in range(60)]
 if any(k not in prices for k in keys):excluded.append(t);continue
 a=[abs(math.log(prices[keys[j+1]])-math.log(prices[keys[j]])) for j in range(60)];den=sum(a)
 if not den:excluded.append(t);continue
 h=datetime.datetime.fromtimestamp(t/1000,datetime.timezone.utc).hour;counts[h]+=1;eligible.add(t)
 for j in range(60):sums[h][j]+=60*a[j]/den
out=json.load(open('explore/historical-profile.json'))
assert rows==348967 and len(missing)==953 and len(bad)==3 and len(eligible)==5809 and len(excluded)==23
assert set(excluded)=={int(datetime.datetime.fromisoformat(x['start'].replace('Z','+00:00')).timestamp()*1000) for x in out['hour_exclusions']}
err=max(abs(sums[h][j]/counts[h]-out['by_hour'][h][j]) for h in range(24) for j in range(60));assert err<1e-10
print('rows',rows,'missing',len(missing),'malformed',bad,'eligible',len(eligible),'excluded',len(excluded),'max group difference',err)
for a,b,n in intervals:print(datetime.datetime.fromtimestamp(a/1000,datetime.timezone.utc).isoformat(),datetime.datetime.fromtimestamp(b/1000,datetime.timezone.utc).isoformat(),n)
