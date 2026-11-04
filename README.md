# Bitcoin intrahour volatility periodicity

This study tests whether the first minute of a completed UTC hour had a higher normalized absolute return than the other 59 minutes for Binance BTCUSDT spot, using an untouched retrospective January 2025–September 2026 holdout. The motivation is Hansen, Kim and Kimbrough, [*Periodicity in Cryptocurrency Volatility and Liquidity*, arXiv:2109.12142v2](https://arxiv.org/abs/2109.12142v2), particularly Figure 8. The measure uses all 60 minutes of an hour and cannot be known in full until the hour ends. It is not a trading strategy.

An October 2020–May 2021 Binance Vision reconstruction was exploratory, used a different source from the authors' data and did not establish an exact reproduction. Before acquiring the later data, the study froze an equal-hour-weighted first-minute contrast and a one-sided 95% ISO-week cluster bootstrap bound. The validation estimated a contrast of **0.232607**, with lower bound **0.210573**, meeting the specified positive-evidence criterion. The result does not establish trading profitability or a causal mechanism. It is one venue and pair, and the bootstrap relies on assumptions about dependence between weeks.

## Inspect the record

- [Historical method and exclusions](explore/historical-policy.md) and [independent exploratory audit](explore/historical-audit.md).
- [Frozen specification](records/btc-intrahour-2025-2026-validation/spec.json), [source declarations](records/btc-intrahour-2025-2026-validation/manifest.json), and [freeze record](records/btc-intrahour-2025-2026-validation/freeze.json), frozen 2026-11-04 21:27:11 UTC.
- [Sealed validation result](.research-platform/runs/20261104T213413Z-4ef67560ac6b/artifacts/result.json), [semantic verification](.research-platform/runs/20261104T213413Z-4ef67560ac6b/artifacts/semantic.json), and [run seal](.research-platform/runs/20261104T213413Z-4ef67560ac6b/seal.json). The study-owned semantic verifier independently reconstructs the scientific quantities; platform integrity verification is a separate check.
- [Data acquisition ledger](provenance/validation-acquisition.jsonl) and [scientific summary](handoffs/20261104T213413Z-4ef67560ac6b-summary.md). Original source identities and publisher checksums are recorded there and in the sealed execution plan.

The sealed result SHA-256 is `fdad096a7d0138f3518d0495a92464b5a84f1dfcefcac9b447aa38abe2315f99`; the semantic verification artifact SHA-256 is `f0ead08a171efb768826a4788f20db89c26a3a21acfbf251a41303168be7cf31`. Hashes identify bytes; they do not independently prove chronology or validity.

## Code and reproduction

The evaluator, decoder, bootstrap and independent verifier are in [study/](study/); synthetic tests are beside the code. With Go 1.27.2 and a compatible authorized `research-platform` checkout in `../research-platform`, run `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test ./...`. The historical integration test skips when historical data are absent; the remaining tests use synthetic fixtures. The [synthetic lifecycle script](scripts/test-synthetic-lifecycle.sh) uses an isolated Git repository. It also requires the platform dependency and its documented local Go binary.

This public candidate does **not** include raw Binance market archives, the retained paper PDF or the `research-platform` dependency. The referenced platform repository is not currently publicly accessible; users cannot run the tests or platform verification from this snapshot alone. A full replay additionally requires reacquiring the exact source bytes, matching the recorded hashes and obtaining the matching platform implementation. Publisher files may be corrected or unavailable. The frozen records and sealed run are preserved byte-for-byte from the original study; this snapshot has a fresh Git history and a changed local module replacement path, so its Git history and current implementation identity are not the original sealed identity. The original recorded commits are provenance identifiers, not accessible history in this candidate.

The Backtest Discipline publication is at https://backtestdiscipline.com/; the study article is planned for `/research/btc-intrahour-periodicity/` and may not yet be public.

## Data, attribution and licensing

Source candles were obtained from [Binance Vision BTCUSDT spot 1-minute archives](https://data.binance.vision/?prefix=data/spot/monthly/klines/BTCUSDT/1m/). The retained derived profiles and statistics transform those candles into absolute log returns, within-hour normalizations and aggregates. Credit: Binance Vision and Backtest Discipline. Covered derived data are offered for noncommercial use under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/), subject to applicable [Binance Vision Dataset Terms](https://github.com/binance/binance-public-data/blob/master/TERMS_AND_CONDITIONS.md) and general terms. These notices do not grant rights to redistribute raw data or the paper.

**Research code:** no open-source license has been selected or granted in this candidate. The data license does not license the independently written Go code. The owner must choose and document any code license before presenting it as open source. Binance does not endorse this work.
