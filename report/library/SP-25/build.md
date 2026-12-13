# SP-25 — Development build

**Tested local commit:** `f3f20ad0222f0443d53ecbafb9209c94ee0c2c2a` (author and committer: Project author). Not pushed. The loopback binary built from the clean commit archive returned this exact SHA at `/health`, including after a real process restart.

## Delivered

- The accepted AED snapshot stays immutable. Agreement detail adds customer-scoped, non-cacheable `settlementSummary` with exact integer-fils totals and per-sequence state. The customer sees upcoming, unsettled, and settled instalments, with Dubai time and references on settled rows. Printable terms do not include settlement progress.
- SQLite persists distinct synthetic settlement rows. The same event and target replay the original receipt; different events on the same instalment and reuse of an event on a different target conflict. No browser write route, payment operation, account debit, or new acceptance event is added.
- The trusted local operator runs the same stand executable as `silkpay-sp25.exe record-demo-settlement DEMO-SET-001 <agreement-reference> 1`, with `SILKPAY_DB` explicitly set to the already initialized synthetic stand DB. The command derives the full amount from the agreement and returns `created` or `already_recorded`; invalid targets and conflicts exit nonzero. Use a fresh agreement and unique event references for the QA walkthrough.

## Verified

- Clean-archive Go regression suite, `go vet`, `go mod verify`, JavaScript syntax, and `go build -buildvcs=false` passed. The initial archive build failed on Git metadata discovery; the explicit archive build passed. A separate earlier mixed-checkout run failed on an in-progress notification test (`/api/notifications` returned 404); those files were not part of the SP-25 commit. See [actual command evidence](go-checks.md).
- Real SQLite and HTTP tests covered accepted-offer immutability, exact totals through AED 0.00, rollback and unavailable reads, duplicate and competing delivery on separate connections, foreign and anonymous reads, no customer settlement route, no deposit or Activity changes, and database reopening. The controlled Dubai midnight / uneven-fils projection test passed.
- The built executable and Amina's synthetic agreement showed four upcoming instalments and AED 4,400.00 remaining, then one settled instalment and AED 3,300.00 remaining. Exact replay preserved reference and timestamp before and after stopping and restarting the service on the same database. Omar received the same 404 for foreign and unknown agreements; signed-out reads returned 401. See [live API and command receipts](settlement-runtime.json).
- Desktop browser smoke verified the initial view, persisted settled row and AED 3,300.00 after restart, and the printable route with the four original terms and no settlement metadata. Native print pagination and the formal QA walkthrough were not performed in this development stage.
