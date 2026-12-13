# SP-22 — Monthly account insights: development build

**Tested commit:** `a99f38287bdee6af11a3803c9f4e2a6c8d8744d2`
**Author and committer:** Project author. Local only; no push.

## Delivered

Authenticated Home now links to Monthly insights across owned deposit accounts. A native keyboard-operable selector offers the service's Dubai month and 11 preceding months. The Go/SQLite summary uses posted ledger legs and shows exact AED Income, Outgoings, and signed Net movement. Own-account legs remain on statements but are excluded from gross totals. Existing per-account insights remain unchanged. The statement chooser applies the summary's Dubai dates, and returning preserves the selected month. The data-focused view follows the [Pix handoff](design-handoff.md); existing generated equipment artwork is unchanged.

## Checks

- `go test -count=1 ./...`, `go vet ./...`, `node --check` for the three changed scripts, and `git diff --check` passed. The local executable built with `go build -buildvcs=false`. The HTTP/SQLite regression reconciled both owners’ statement totals and covered a leap-month Dubai boundary, malformed and future months, authentication, empty results, and unsafe totals.
- The running build returned its exact SHA from `/health`. Its November API matched both filtered Amina statement responses: **AED 75.25 income, AED 125.50 outgoings, −AED 50.25 net**. Both AED 250.00 own-account legs appeared on the statements under `SP22-T1`; neither counted toward the summary. The qualifying count was two. October returned zero totals and zero movements. See [reconciliation evidence](developer-reconciliation.json).
- Desktop browser at **390 × 844** and **1440 × 900**, DPR approximately 1: October showed three zero totals, an empty-state message, the transfer explanation, and visible keyboard focus. Mobile stacked the totals; desktop showed three columns. [Mobile empty state](developer-empty-390.png) · [Desktop empty state](developer-empty-1440.png).
- November showed the same figures at both sizes. At desktop width, the statement chooser opened the November Current statement with all three references; returning restored November and its net total. [Desktop November](developer-november-1440.png).
- Both live shells reported the tested SHA. The configured instance allowed only `` via CSP; the default instance sent `frame-ancestors 'none'`. No conflicting `X-Frame-Options` was present.

## QA handoff

The loopback preview uses disposable, synthetic SQLite data. November's posted rows were seeded because this checkout has no cross-customer posting route; no live external transfer or external replay was claimed. The Savings statement was checked through its live API, not opened in the browser. Screen-reader output, forced failures and delayed-response recovery were not exercised. QA owns the formal Desktop walkthrough and actual Center iframe.
