# SP-18 QA report — Saved recipients

**Result: Passed.** Tested handoff commit `2e745e237c8afcc6f76631f3a3af9129ad52805d`. The build came from a Git archive of that exact commit, not the working checkout. All application activity ran against loopback services with disposable synthetic SQLite databases. No product files were changed and nothing was pushed.

## Automated checks

| Command | Outcome |
| --- | --- |
| `go test -mod=readonly -count=1 -v ./...` | Exit 0; uncached Go suite passed. |
| `go vet -mod=readonly ./...` | Exit 0; no findings reported. |
| `go mod verify` | Exit 0; all modules verified. |
| `go build -mod=readonly -buildvcs=false -o <QA directory>/silkpay.exe .` | Exit 0; built the exact archived sources. |
| `python .local/sp18-qa-2e745e2/qa-api.py` (from project root) | Exit 0; 53 live assertions passed. The initial health response reported the exact handoff SHA. |

The API harness verified list, add, rename and archive; stable IDs; invalid-input rejection; anonymous denial; and isolation between two signed-in fixture customers. It verified persisted changes across two service restarts, including that the archived row remains in SQLite but is excluded from the active list. Before-and-after checks showed no changes to balances, account activity, ledger legs or transfer quotes.

## Desktop browser walkthrough

On the isolated browser instance, an invalid synthetic reference produced a visible error. A valid `DEMO-SP18UI` recipient was then added and renamed to `QA Desktop Renamed`. Confirming archive displayed “Recipient archived.” and the empty list. The list stayed empty after a page reload. Process-restart and second-customer checks were performed through the API harness, not inferred from the browser reload.

## Evidence

- [Go command output](qa-go.md)
- [Sanitized live API and SQLite assertions](qa-api.json)
- [Desktop browser — renamed recipient](qa-recipient-renamed.png)
- [Desktop browser — archive confirmation and empty list](qa-recipient-archived.png)
