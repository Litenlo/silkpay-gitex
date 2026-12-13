# SP-07 — Quoted and confirmed AED transfers

**Tested commit:** `2d9e32c798aebe5291ad15f841e7f02516cd952c`. Author and committer: Project author. Committed locally; no push.

## Delivered

- `POST /api/transfers/quote` accepts JSON `{sourceId,destinationId,amount}`. `amount` is a positive decimal string with up to two fractional digits. Only two distinct owned accounts are eligible. A ten-minute quote saves exact integer fils, the source and destination, and a stable reference without moving money. Fee is zero and total debit equals the amount.
- `POST /api/transfers/{reference}/confirm` takes no body. It rechecks available funds, then records the debit, credit, both statement legs, one Activity event, and the receipt in one SQLite transaction. Repeating confirmation returns the original receipt, including after restart. `GET /api/transfers/{reference}` returns only the authenticated owner's posted receipt.
- The same-origin Transfers screen supports review, edit, cancel and explicit confirmation. Activity and account statements reopen the persisted receipt. The migration preserves existing account and ledger data. Transfers to saved recipients are outside the SP-07 scope.

## Verification

| Check | Result |
| --- | --- |
| Clean commit archive: `go test -mod=readonly -count=1 -v ./...` | Passed. Includes real SQLite and HTTP tests for atomic debit and credit, concurrent replay, receipt persistence, invalid amounts, cross-owner access, insufficient funds at quote and confirm, expiry, and rollback when writing the credit ledger leg fails. See `go-tests.md`. |
| `go vet`, `go mod verify`, JavaScript syntax checks, staged `git diff --check`, and Go build | Passed. |
| Loopback `/health` with `PORT`, `SILKPAY_DB`, and `SILKPAY_SHA` | Initial startup assertion failed. A follow-up probe on `demo-host` and `demo-host` both returned `ok` with the exact tested SHA before browser testing. |
| Desktop browser, 719 × 986 CSS pixels at DPR 1.75 | Amina reviewed and canceled an AED 250.00 quote, created a fresh quote, confirmed it, and reopened the matching receipt from Activity. Updated balances were AED 7,250.00 and AED 2,250.00; total remained AED 9,500.00. Signed out. See `sp07-transfer-receipt.png`. |
| Read-only inspection of the disposable browser SQLite database | Passed: two quotes, exactly one posted receipt and one activity event, and matching debit/credit legs of one AED 250.00 transfer. See `sqlite-evidence.json`. |

Only the synthetic local application was used. The disposable service, database, and credential fixture were removed. The full QA-owned demo walkthrough was not run in this development stage.
