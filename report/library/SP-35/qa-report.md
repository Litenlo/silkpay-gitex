# SP-35 QA — Passed

Tested commit: `22fb2066090842c161f6f937ee78b9a028fc81f0`. Built from `git archive`; the local `/health` endpoint returned the same SHA. All financial fixture actions used a fresh synthetic SQLite database on loopback. Port 4210 was already occupied; QA used port 49992 without stopping the existing service.

## Commands and outcomes

- `git archive` of the tested commit, `go test -count=1 ./...`, `go vet ./...`, `go mod verify`, and `go build -buildvcs=false`: passed. See `qa-go.md` for command output and exit codes.
- `python .local/sp35-qa-live/check_api.py`: passed all seven live check groups in `qa-api.json`. The harness used authenticated HTTP requests, the built binary’s `record-demo-settlement` command, and read-only SQLite snapshots. The initial fixture used only the first customer's seed setting; the second login returned 401. QA restarted on a separate fresh database with both synthetic seed settings populated; both logins then succeeded.

## Live acceptance results

| State | Previously settled (AED fils) | Outstanding (AED fils) |
| --- | ---: | ---: |
| Unpaid | 0 | 440001 |
| Second installment only | 110000 | 330001 |
| Including the unequal installment | 220001 | 220000 |
| Fully settled | 440001 | 0 |

Version 1 totaled 440000 fils and its acceptance returned HTTP 409 after the disposable fixture marked it withdrawn. Version 2 totaled 440001 fils, with a 110001-fils first installment. The estimate used the accepted version even after the draft cost was changed in the disposable fixture. Every installment's state and recorded settlement matched the saved schedule. An anonymous GET returned 401; a foreign agreement returned the same 404 and body as a missing agreement; POST returned 405. Three estimate GETs per state left nine compared tables unchanged, including settlements, balances, activity, and agreements. The recorded installments reconcile to the schedule without any fee or rebate.

## Desktop smoke check

Synthetic sign-in succeeded. A direct navigation showed the session-ended sign-in view; after signing in again, clicking the agreement from Home’s recent activity opened the estimate. Desktop displayed accepted offer version 2, AED 4,400.01 previously settled, AED 0.00 outstanding, all four installments settled, and the explicit read-only/no-payment/no-fee-or-rebate notice. See `qa-desktop-estimate.png`. Partial and unpaid states were verified through the live API, not in Desktop. The QA brief did not require a saved Center walkthrough.

No product changes, commits, or pushes were made.
