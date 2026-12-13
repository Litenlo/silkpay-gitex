# SP-17 · Filtered account statement CSV

**Tested local commit:** `2082f86adf496c7bc19312a25262bf8382d6f9eb` (`Export filtered account statements to CSV`). Author and committer: Project author. No push.

## Delivered

The existing account statement has a native **Download CSV** button (`data-testid="statement-download-csv"`). The file is named `statement-<account-id>.csv` and contains every row in the applied result, in statement order, for the selected account only. It uses the authenticated Go/SQLite statement read for date and direction, and the same visible text-search result as the screen. There is no second query or change to finance flows, Pix, or assets.

Columns are UAE timestamp (with `+04:00`), reference, description, direction and signed AED amount. Output uses UTF-8 with BOM and CRLF records, escapes quotes and preserves commas and line breaks. Formula-like text is prefixed with an apostrophe; signed amounts are generated from integer fils. No matches produces a header-only CSV.

## Verified

| Check | Observed result |
|---|---|
| `node --check views.js`; `node --test center-jobs/SP-17/statement-csv.test.js` | Syntax check and 3 tests passed; coverage includes 250 input rows, exact signed amounts, escaped and non-ASCII text, formula prefixes, and no matches. |
| `go test -count=1 ./...`; `go vet ./...`; `go build -buildvcs=false -trimpath` | Passed using the local Go launcher from an archive of the tested commit. The suite includes authenticated SQLite statement isolation and UAE date/direction tests. |
| Gryphon Desktop Chromium, 390 × 844, DPR 1 | Signed in as the synthetic customer. Downloaded outgoing, incoming plus text search, and empty statements from the actual button. Confirmed the button was focusable and visually fit on the narrow statement. |
| Independent parser on all three downloaded files | Outgoing: exactly both matching rows, `-2.75` and `-125.50`, in order, including midnight and the last second of the Dubai day; excluded the adjacent days and savings leg. Quote/comma/newline round-tripped and formula-like text received a literal prefix. Incoming: one `+0.01` row. Empty: correct headers, no data. See `browser-checks.json` and `statement-outgoing-390.png`. |
| Two loopback configurations on the tested build | `/health` returned the exact SHA in both; `/` returned `frame-ancestors 'none'` by default and only `` with that exact opt-in. See `preview-policy.json`. |

Development checked actual browser downloads and parsed the resulting CSV; desktop spreadsheet applications were not tested. QA owns the Center iframe walkthrough.
