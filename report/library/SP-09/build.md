# SP-09 — Equipment catalogue and murabaha draft

- Tested commit: `2df8d262fa902b3d800067efd743241d19ed1463`
- Author and committer: `Project author`
- Local commit only; no push.

Authenticated customers can browse bank-owned equipment, create a synthetic murabaha draft, and reopen it from their saved drafts. Go computes the itemized estimate in integer fils. SQLite stores the equipment terms as a snapshot and saves the draft and its creation event in one transaction. A draft neither creates an agreement nor posts a transaction.

## Checks

| Check | Observed result |
| --- | --- |
| `go test -count=1 -v -timeout 60s ./...` | Passed, including authentication and owner isolation, eligibility, audit-event rollback, restart persistence after catalogue changes, exact installment arithmetic, and transfer regressions. See `go-tests.md`. |
| `go vet ./...`, Go formatting, Node module syntax, and staged `git diff --check` | Passed. |
| `go build -buildvcs=false` and live `/health` | Passed. Automatic Go VCS stamping could not read the shared checkout; the successful build ran with `SILKPAY_SHA` set explicitly. The live endpoint returned `status: ok` and the full tested SHA. |
| Desktop browser smoke check | Signed in as `amina@example.test`, opened the catalogue, created the laptop draft, returned to the saved list, and reopened the same reference. The initial dashboard text assertion used the wrong casing for “equipment”; the dashboard loaded and the subsequent catalogue, creation, and reopen assertions passed. See `draft-estimate.png`. |
| Read-only SQLite inspection of the smoke database | Confirmed one draft and one `created` event. The synthetic current and savings balances remained AED 7,500.00 and AED 2,000.00. See `sqlite-evidence.json`. |

The reopened draft showed AED 4,000.00 acquisition cost, AED 400.00 fixed profit, AED 4,400.00 estimated sale price, AED 0.00 fees and upfront payment, and four installments of AED 1,100.00. The full demo walkthrough remains with QA.
