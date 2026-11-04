# Feasibility notes (2026-11-04)

Preliminary; not a frozen specification or research result.

The supplied paper identifies itself as arXiv:2109.12142v2, dated 3 November 2021. Local PDF SHA-256: 9822df8c3344a950a2b003222d0190c9953ebd5fe7e79c172ca5c74945840d60. No independent publisher hash was available.

The supplied October 2020 ZIP has SHA-256 d7b0fc63c86b2d54f4391fd4ed69e0fd12497108061ca4006d9f709e653cfe40, matching the checksum fetched from https://data.binance.vision/data/spot/monthly/klines/BTCUSDT/1m/BTCUSDT-1m-2020-10.zip.CHECKSUM on 2026-11-04. A local checksum with the extra extension .zip.zip also matched. ZIP CRC check passed. One CSV, 44,640 rows, 12 fields each; preliminary scan found no gaps, duplicates, unsorted timestamps or invalid positive OHLC relationships. First open 1601510400000 (2020-10-01 00:00 UTC); last open 1604188740000 (2020-10-31 23:59 UTC). Times in this sample are milliseconds. Binance documents spot timestamps from 2025-01-01 as microseconds. Further strict field validation and return eligibility checks remain necessary.

Binance documents the fields as open time, open, high, low, close, base volume, close time, quote volume, trade count, taker buy base volume, taker buy quote volume, ignored field: https://github.com/binance/binance-public-data. The close is usable for adjacent-minute log returns after verifying continuity; the first row needs an earlier close for its return.

Binance Vision Dataset Terms v1.0, updated 2026-08-26, describe noncommercial research uses and cover derived statistics; redistributed derivatives require Binance Vision attribution and CC BY-NC-SA 4.0. General Binance terms also apply. See https://github.com/binance/binance-public-data/blob/master/TERMS_AND_CONDITIONS.md. Confirm applicable conditions before publication.

Paper section 5 defines one-minute log returns from successive log prices and describes minute volatility relative to the 60-minute period just ended. Its printed minute-volatility denominator has summation index k but the subscript h-j rather than an expression indexed by k; the volume expression similarly uses i. This apparent typesetting inconsistency needs a documented interpretation checked against the original figure and context. Figure 8 instead normalizes by the same calendar hour and must not be substituted for Figure 7's statistic. Source equivalence to Nomics/CCXT has not been established.

No validation data acquired or inspected in this work. Prior exposure outside this work is unknown. No protocol has been frozen.
