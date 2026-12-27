# Bitcoin intrahour volatility periodicity

This study tests whether the first minute of a completed UTC hour had a higher normalized absolute return than the other 59 minutes for Binance BTCUSDT spot, using an untouched retrospective January 2025–September 2026 holdout. The motivation is Hansen, Kim and Kimbrough, [*Periodicity in Cryptocurrency Volatility and Liquidity*, arXiv:2109.12142v2](https://arxiv.org/abs/2109.12142v2), particularly Figure 8. The measure uses all 60 minutes of an hour and cannot be known in full until the hour ends. It is not a trading strategy.

An October 2020–May 2021 Binance Vision reconstruction was exploratory, used a different source from the authors' data and did not establish an exact reproduction. Before acquiring the later data, the study froze an equal-hour-weighted first-minute contrast and a one-sided 95% ISO-week cluster bootstrap bound. The validation estimated a contrast of **0.232607**, with lower bound **0.210573**, meeting the specified positive-evidence criterion. The result does not establish trading profitability or a causal mechanism. It is one venue and pair, and the bootstrap relies on assumptions about dependence between weeks.

The original evidence repository ended at commit `8cc3eaa484ce0a9026cc2c917e98a5138b2eec4e`. Validation lineage: `btc-intrahour-2025-2026-validation`; run: `20261104T213413Z-4ef67560ac6b`. The sealed run records **COMPLETE**, study-owned independent semantic verification **PASS**, and platform integrity **PASS**. These are recorded study results, not new verification performed by this snapshot.

## Inspect the record

- [Historical method and exclusions](explore/historical-policy.md) and [independent exploratory audit](explore/historical-audit.md).
- [Frozen specification](records/btc-intrahour-2025-2026-validation/spec.json), [source declarations](records/btc-intrahour-2025-2026-validation/manifest.json), and [freeze record](records/btc-intrahour-2025-2026-validation/freeze.json), frozen 2026-11-04 21:27:11 UTC.
- [Sealed validation result](.research-platform/runs/20261104T213413Z-4ef67560ac6b/artifacts/result.json), [semantic verification](.research-platform/runs/20261104T213413Z-4ef67560ac6b/artifacts/semantic.json), and [run seal](.research-platform/runs/20261104T213413Z-4ef67560ac6b/seal.json). The study-owned semantic verifier independently reconstructs the scientific quantities; platform integrity verification is a separate check.
- [Data acquisition ledger](provenance/validation-acquisition.jsonl) and [scientific summary](handoffs/20261104T213413Z-4ef67560ac6b-summary.md). Original source identities and publisher checksums are recorded there and in the sealed execution plan.

The sealed result SHA-256 is `fdad096a7d0138f3518d0495a92464b5a84f1dfcefcac9b447aa38abe2315f99`; the semantic verification artifact SHA-256 is `f0ead08a171efb768826a4788f20db89c26a3a21acfbf251a41303168be7cf31`. Hashes identify bytes; they do not independently prove chronology or validity.

## Code and reproduction

The evaluator, decoder, bootstrap and independent verifier are in [study/](study/); synthetic tests are beside the code. The [synthetic lifecycle script](scripts/test-synthetic-lifecycle.sh) uses an isolated Git repository. It also requires the platform dependency and its documented local Go binary.

This public snapshot does **not** include raw Binance market archives, the retained paper PDF or the `research-platform` dependency. The separate platform is required; see the setup below. A full replay additionally requires reacquiring the exact source bytes, matching the recorded hashes and obtaining the matching platform implementation. Publisher files may be corrected or unavailable. The frozen records and sealed run are preserved byte-for-byte from the original study; this snapshot has a fresh Git history and a changed `go.mod` replacement from a workstation-specific absolute path to `../research-platform`. The study implementation identity hashes `go.mod`, `go.sum` if present, non-test Go source paths and contents, and the Go runtime version; changing `go.mod` therefore changes that identity even though the substantive Go source is byte-identical. The sealed plan records original implementation SHA-256 `93c6aaa5f6d4e1526854ed276884c323fe8175228578e30eddc85c6fd7878efc` and execution commit `8ef37888a389ef8ec7bb09b8da5d755beae5f43a`. The synthetic lifecycle script was also adapted to isolate its temporary fixture and resolve the sibling platform; it does not affect the recorded scientific evaluation. The original recorded commits are provenance identifiers, not accessible history in this candidate.

### Running the public Go tests

Use Linux, Git, GNU `sha256sum` and Go **1.27.2**. The compatible release is
[Research Platform v0.1.0-rc.1](https://github.com/backtestdiscipline/research-platform/tree/16457f08597af508d9055e09ecb147b87345f14c).
Its production identity is `943b08a2e91e963948b77e193d318cf7098ef9d1520085057d19bef8a1df1947`.

From the study root, clone the platform once into a **new sibling directory**:

```sh
git clone --branch v0.1.0-rc.1 --single-branch https://github.com/backtestdiscipline/research-platform.git ../research-platform
```

In a clean copy without provider inputs, inspect the scripts and run these
checks offline. Use the same checks if the sibling checkout already exists:

```sh
set -e
test "$(git -C ../research-platform rev-parse HEAD)" = 16457f08597af508d9055e09ecb147b87345f14c
(cd ../research-platform && sha256sum -c SHA256SUMS && sh check.sh)
sh ../research-platform/test-study.sh
```

This uses a temporary external Go workspace without changing `go.mod`. It checks
module resolution, build, tests and vet, not a historical replay. It grants no
rights to data, papers or other software. Never regenerate sealed records.

The historical integration test **skips** without matching historical files;
the remaining Go tests use synthetic fixtures. See the [published article](https://backtestdiscipline.com/research/btc-intrahour-periodicity/).

## Data, attribution and licensing

Source candles were obtained from [Binance Vision BTCUSDT spot 1-minute archives](https://data.binance.vision/?prefix=data/spot/monthly/klines/BTCUSDT/1m/). The retained derived profiles and statistics transform those candles into absolute log returns, within-hour normalizations and aggregates. Credit: Binance Vision and Backtest Discipline. Covered derived data are offered for noncommercial use under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/), subject to applicable [Binance Vision Dataset Terms](https://github.com/binance/binance-public-data/blob/master/TERMS_AND_CONDITIONS.md) and general terms. These notices do not grant rights to redistribute raw data or the paper.

**Research code:** Copyright 2026 Mikhail Klemin. The original Go code in `study/` and `cmd/`, including the copied study-template CLI and input adapter, is licensed under the [Apache License 2.0](LICENSE). This grant applies to the Go code included in this snapshot; it does not license the separate `research-platform` repository or third-party data. See [NOTICE](NOTICE) for scope and third-party information. Binance does not endorse this work.
