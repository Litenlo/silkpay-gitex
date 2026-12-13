# SP-06 QA — Account statements and ledger

**Passed on `d34a4cc7de854bd65eec47da7c2dbb199e46708a`.** Built from a Git archive of the handed-off commit without changing the checkout. All application activity used a disposable synthetic SQLite database and IPv4 loopback.

| Check | Observed outcome |
| --- | --- |
| `git archive` and `.local/go.cmd build -mod=readonly -buildvcs=false -o <run>/silkpay.exe .` | Archived the exact commit and built it successfully. HTTP `/health` on IPv4 returned `ok` and the full SHA. The initial `demo-host` probe did not confirm health; the listener log showed an IPv4-only bind and the hostname resolved to IPv6 first. The explicit IPv4 probe passed. |
| `.local/go.cmd test -mod=readonly -count=1 -v ./...` | Nine top-level tests passed. Statement integration covered owner isolation, validation, inclusive Dubai dates, debit/credit, tie ordering, integer storage, and exact movement details after reopening SQLite. |
| `.local/go.cmd vet -mod=readonly ./...`, `.local/go.cmd mod verify`, `node --check ui.js`, `node --check views.js` | All exited 0; downloaded modules verified. |
| `node --input-type=module` (SQLite seeding and live HTTP assertions) | Three synthetic posted rows were seeded; SQLite reported `integer` for each amount. After restarting the archived binary with the same database, 14 endpoint responses plus two synthetic sign-ins passed. The Dec 9 debit at 00:00 UAE time was 12,550 fils; the credit at 23:59:59 on Dec 8 was 25,025 fils. Combined and separate filters, no-match results, three malformed filters returning 400, anonymous 401, same-body foreign/missing 404s, and the distinct owners’ exact balances and rows were verified. Filters did not change the 762,475-fils current account balance. |
| Desktop browser, 719 × 986 CSS px, DPR 1.75 | Amina opened Everyday Current at AED 7,624.75 and saw both movements. Selecting Dec 9 and Outgoing narrowed the statement to the AED 125.50 debit. The movement detail showed `QA06-OUT`, AED 125.50, and midnight UAE time. Back to statement preserved the filters; clearing restored both rows. Sign-out returned to the sign-in screen. |

Evidence: [command output](qa-commands.md), [sanitized API responses](qa-api.json), and [filtered statement screenshot](qa-filtered-statement.png).

No payment was initiated: posted rows were fixture data in the isolated database. No transfer or murabaha posting was tested. No product source was changed, no Git commit was created, and nothing was pushed.
