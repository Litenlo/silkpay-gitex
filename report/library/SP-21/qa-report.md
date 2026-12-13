# SP-21 QA — Monthly account insights

**Result: passed.** Tested commit `3e63d8e5394b174eaa7fd1b764d590c1af4f22d0`. The exact Git archive was built separately from the stand checkout. The live `/health` response matched the SHA. All financial activity used a disposable synthetic SQLite database on loopback. No product files were changed and nothing was pushed.

| Command | Observed outcome |
| --- | --- |
| `go test -mod=readonly -count=1 -v ./...` | Exit 0; uncached suite passed, including `TestMonthlyInsightsLedger` and `TestDefaultInsightsMonthUsesUAETime`. |
| `go vet -mod=readonly ./...` | Exit 0. |
| `go mod verify` | Exit 0. |
| `go build -mod=readonly -buildvcs=false -o <QA directory>/silkpay.exe .` | Exit 0. |
| `python -u .local/sp21-qa-3e63d8e/qa-api.py` | Exit 0; 57/57 live and fixture assertions passed. |

The Go commands ran through the local Go wrapper in the extracted archive. The API excluded the opening balance and the unconfirmed quote. Posting one AED 37.19 transfer produced `(incoming, outgoing, net)` of `(0, 3719, -3719)` on Current and `(3719, 0, 3719)` on Savings, as JSON integers. The empty month returned three zeros. Invalid and duplicate month inputs returned 400; anonymous reads returned 401; both cross-customer reads returned 404. The tested foreign-account response matched the missing-account response.

Synthetic ledger rows at the first second of UAE February 2028 and March 2028, and one second before each, verified the inclusive start and exclusive end over leap February. January, February and March totals matched only the rows in their respective months. The second customer saw none of these rows. The Go suite also checked the UAE December-to-January rollover.

## Desktop walkthrough

At 719 × 986 CSS px, DPR 1.75, Amina signed in and opened Monthly insights from the Everyday Current statement. December 2026 showed AED 0.00 incoming, AED 37.19 outgoing, and −AED 37.19 net. Selecting January 2000 showed three zeros and the empty-state message. Sign-out returned to the sign-in screen. Destination-account totals and second-customer isolation were verified by API, not inferred from the browser captures.

[Go command output](qa-go.md) · [Live assertions](qa-api.json) · [Posted month](qa-posted-month.png) · [Empty month](qa-empty-month.png)
