# SP-10 — Simulated bank decision and possession

- Tested commit: `a413a9939f8e8d7477c98a67c3cc462683c2f812`
- Author and committer: `Project author`
- Local commit only; no push.

The workflow records customer submission, simulated bank verification, simulated supplier purchase, and simulated bank possession in that order. The existing owner-scoped SQLite history is the source of truth; SP-09 drafts retain their estimates and need no schema migration. The customer and simulator controls are visibly distinct, and only the next action is available. These are demo events: there are no real bank or supplier operations, charges, or agreements.

## Verification

| Check | Observed result |
| --- | --- |
| `go test -count=1 -v -timeout 60s ./...` | Passed. Wrong-order and repeat requests returned HTTP 409. Concurrent duplicate submissions produced one HTTP 200, one HTTP 409, and one saved submission. Authentication, owner isolation, rollback, restart persistence, and existing regressions passed. See `go-tests.md`. |
| `go vet ./...`, `go mod verify`, `gofmt -l`, `node --check`, staged `git diff --check` | Passed. |
| `go build -buildvcs=false` and live `/health` | Passed. The loopback build consumed `PORT`, `SILKPAY_DB`, and `SILKPAY_SHA`; `/health` returned `ok` and the full tested SHA. |
| Desktop browser development smoke check | Signed in as `amina@example.test`, created a laptop draft, and completed all four actions. Each control unlocked in order; the final screen showed actor-labeled history and no agreement. See `possession-history.png`. |
| Read-only check of the browser SQLite database | Confirmed the five ordered events, including draft creation, with no duplicate or posted banking activity. Amina's balances remained AED 7,500.00 and AED 2,000.00. See `sqlite-evidence.json`. |

The full demo walkthrough remains with QA.
