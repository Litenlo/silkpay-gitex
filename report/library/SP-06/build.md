# SP-06 — Account detail, statements, and ledger

**Tested final commit:** `d34a4cc7de854bd65eec47da7c2dbb199e46708a`
**Backend commit:** `cfc1ecbf488e5a1f1a06904a4a9f4e8bc712350a`
**Author and committer:** Project author. Local commits only; no push.

## Delivered

- `GET /api/accounts/{id}` still returns the authenticated owner's account and `activity` array. Optional `from` and `to` are inclusive Dubai calendar dates (`YYYY-MM-DD`); `direction` is `debit` or `credit`. Bad filters return 400 for owned accounts, anonymous reads return 401, and missing or non-owned accounts return the same 404.
- The statement reads posted transfer legs from SQLite. It returns the saved reference, event kind, integer fils, UAE timestamp, and the selected account's debit or credit direction. Ordering is newest first with a descending reference tie-breaker. Opening balances and non-cash murabaha agreements do not appear as deposit movements. The account balance is not changed by a statement filter.
- The same-origin account view applies and clears filters, shows when there are no matches, and opens movement details from the selected account. Returning from a movement restores the filters. The overall Activity feed remains separate.

## Observed checks

| Check | Result |
| --- | --- |
| Final archived commit: `go test -mod=readonly -count=1 -v ./...` | Passed. Real HTTP and SQLite coverage includes owner isolation, invalid filters, exact Dubai midnight boundaries, debit and credit, equal-time ordering, SQLite `integer` storage, and exact movement details after database reopen. |
| Final commit: `go vet`, `go mod verify`, `node --check` on `ui.js` and `views.js`, and `git diff --check` before commit | Passed. |
| Final commit: Go build and loopback `/health` | Passed. The process used its own `PORT` and `SILKPAY_DB`; `/health` returned `ok` and the exact `SILKPAY_SHA` above. An earlier committed-backend HTTP sample is separately labeled with its own tested SHA in `ledger-api.json`. |
| Desktop browser, final commit, 719 × 986 CSS pixels at DPR 1.75 | Passed. Signed in as Amina, opened Everyday Current at AED 7,124.50 with two posted movements, filtered to the Dec 9 debit of AED 125.50, opened and verified its reference and UAE time, returned with filters preserved, checked the incoming no-match state, cleared filters to restore both rows, confirmed a Current-only reference was not available within Savings, and signed out. Screenshot: `sp06-filtered-statement.png`. |

A pre-final working-copy check on `demo-host` lost its browser session (401). The final committed check used `demo-host` to separate it from the shared browser cookie namespace and completed end to end. The test used only disposable synthetic rows; no transfers were initiated and the QA-owned full demo walkthrough was not run in this development stage.
