#!/usr/bin/env bash
set -euo pipefail
root=$(git rev-parse --show-toplevel)
tmp=$(mktemp -d /tmp/btc-intrahour-lifecycle-XXXXXX)
trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-buildvcs=false
export GOCACHE="${GOCACHE:-$tmp/gocache}"
go_bin=${GO_BIN:-/usr/local/go/bin/go}
mkdir "$tmp/study"
git -C "$root" archive HEAD | tar -x -C "$tmp/study"
# The synthetic fixture must not inherit the separate sealed research run.
rm -rf -- "$tmp/study/.research-platform"
# The public snapshot resolves its separately supplied sibling platform relatively.
ln -s "$(cd "$root/../research-platform" && pwd -P)" "$tmp/research-platform"
cd "$tmp/study"
mkdir -p data
python3 - <<'PY'
import math, datetime, zipfile
start=datetime.datetime(2020,10,1,tzinfo=datetime.timezone.utc); value=math.log(100)
with zipfile.ZipFile('data/BTCUSDT-1m-2020-10.zip','w',zipfile.ZIP_DEFLATED) as z, z.open('BTCUSDT-1m-2020-10.csv','w') as f:
 for i in range(31*24*60):
  t=start+datetime.timedelta(minutes=i)
  if i: value+=.002 if t.minute==0 else .001
  p=math.exp(value); ts=int(t.timestamp()*1000)
  f.write(f'{ts},{p:.12f},{p:.12f},{p:.12f},{p:.12f},0,{ts+59999},0,0,0,0,0\n'.encode())
PY
"$go_bin" build -o "$tmp/platform" research-platform/cmd/research-platform
"$go_bin" build -o "$tmp/study-cli" ./cmd/btc-intrahour-periodicity-oos
"$tmp/platform" manifest synthetic-lifecycle data/BTCUSDT-1m-2020-10.zip
"$tmp/platform" spec new synthetic-lifecycle --kind original
python3 - <<'PY'
import json
p='records/synthetic-lifecycle/manifest.json';m=json.load(open(p));m['artifacts'][0].update(media_type='application/zip',acquisition_locator='synthetic:generated',release_identity='synthetic-v1',acquisition_status='generated',acquisition_date='2026-11-04',checksum_relationship='locally generated synthetic data',retention_policy='temporary test fixture');open(p,'w').write(json.dumps(m))
p='records/synthetic-lifecycle/spec.json';s=json.load(open(p));s['research'].update(question='Does the synthetic fixture exercise the lifecycle?',target_claim='Synthetic minute zero is elevated',hypothesis='Generated hourly contrast is positive');s['project_choices']=[{'id':'fixture','decision':'Synthetic data only'}];s['method'].update(inputs=['synthetic monthly archive'],population='Generated candles',eligibility='Complete UTC hours and preceding close',time_boundary='October 2020 synthetic labels',transformations='Within-hour absolute log returns',acceptance_rule='One-sided lower bootstrap bound exceeds zero',inference_criterion='ISO week cluster bootstrap, 10000 replicates');s['non_goals']=['Real-world inference'];open(p,'w').write(json.dumps(s))
PY
"$tmp/platform" fmt synthetic-lifecycle
"$tmp/platform" check synthetic-lifecycle
git init -q -b main
git config user.name 'Synthetic Test'
git config user.email 'synthetic@example.invalid'
git add .
git commit -q -m 'Synthetic fixture'
"$tmp/platform" freeze synthetic-lifecycle --exploration same-data --note 'Synthetic fixture generated and inspected for software testing.'
git add records
git commit -q -m 'Freeze synthetic lineage'
implementation_commit=$(git rev-parse HEAD)
out=$("$tmp/study-cli" run synthetic-lifecycle)
printf '%s\n' "$out"
run=${out#run: }
git add .research-platform
git commit -q -m "Retain synthetic run"
"$tmp/study-cli" verify "$run"
"$tmp/study-cli" verify "$run"
"$tmp/study-cli" handoff synthetic-lifecycle "$run"
python3 - "$run" "$implementation_commit" <<'PY'
import json,sys,math,hashlib,subprocess
run=sys.argv[1];base='.research-platform/runs/'+run+'/'
p=json.load(open(base+'plan.json'));s=json.load(open(base+'seal.json'));r=json.load(open(base+'artifacts/result.json'));h=json.load(open('handoffs/'+run+'.json'))
assert s['request']['outcome']=='COMPLETE' and h['outcome']=='COMPLETE' and h['integrity']=='PASS' and h['semantic']['status']=='PASS'
assert h['run_id']==run and p['lineage']['id']=='synthetic-lifecycle' and h['sources']==p['source_data'] and h['semantic']['artifact']==s['request']['semantic_verification']
assert p['study_git_commit']==sys.argv[2] and len(p['study_implementation_sha256'])==64
assert r['eligible_hours']==743 and abs(r['inference']['estimate']-60/61)<1e-8 and r['verdict']=='positive_evidence'
assert h['sources'][0]['sha256']==hashlib.sha256(open(h['sources'][0]['path'],'rb').read()).hexdigest()
PY
for kind in source artifact missing unsealed; do cp -a "$tmp/study" "$tmp/$kind"; done
printf x >> "$tmp/source/data/BTCUSDT-1m-2020-10.zip"
printf x >> "$tmp/artifact/.research-platform/runs/$run/artifacts/result.json"
rm "$tmp/missing/.research-platform/runs/$run/artifacts/semantic.json"
rm "$tmp/unsealed/.research-platform/runs/$run/seal.json"
for kind in source artifact missing unsealed; do
 if (cd "$tmp/$kind" && "$tmp/study-cli" verify "$run" >"$tmp/$kind.log" 2>&1); then echo "$kind corruption unexpectedly passed" >&2; exit 1; fi
 echo "$kind rejected: $(head -1 "$tmp/$kind.log")"
done
(cd "$tmp/unsealed" && "$tmp/platform" status .) | grep "run $run UNSEALED"
if (cd "$tmp/unsealed" && "$tmp/study-cli" handoff synthetic-lifecycle "$run" >/dev/null 2>&1); then echo 'unsealed handoff unexpectedly succeeded' >&2; exit 1; fi
"$go_bin" test ./study -run '^TestEvaluateSynthetic$' -count=1
printf 'synthetic lifecycle PASS lineage=synthetic-lifecycle run=%s\n' "$run"
