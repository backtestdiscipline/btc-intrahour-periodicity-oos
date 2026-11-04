# Status

- Historical 2020–2021 Figure 8 reconstruction is exploratory; policy, audit and results remain in explore/.
- Separate-data retrospective validation lineage `btc-intrahour-2025-2026-validation` froze at 2026-11-04T21:27:11Z. Its 21 Binance Vision BTCUSDT spot monthly archives were acquired after freeze, each matching its publisher checksum; acquisition timestamps and identities are in provenance/validation-acquisition.jsonl. No validation data were inspected before freeze in this work; prior external exposure is unknown.
- First and only validation run `20261104T213413Z-4ef67560ac6b` is sealed COMPLETE; semantic verification and platform integrity both PASS. It used 918,720 source rows, 15,311 eligible hours and one excluded hour. The mean contrast was 0.232607 and its one-sided 95% bootstrap lower bound 0.210573: positive evidence under the frozen rule.
- The generated handoff and scientific summary are in handoffs/. The original ZIP and checksum bytes remain locally retained and ignored by Git. Before publication, check Binance Vision attribution, CC BY-NC-SA 4.0 and other applicable terms. No website publication or deployment has been performed.
