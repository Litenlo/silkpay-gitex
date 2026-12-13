# SP-37 QA — private financing servicing history

**Verdict: PASS. Tested commit:** `5b8b2b51047497dda70a8edbd2cf7698014832e2` (Git archive). The isolated Go binary ran against a fresh synthetic SQLite database on port 4211; its live health SHA matched the archive.

## Commands and outcomes

| Command | Observed outcome |
| --- | --- |
| `go test -count=1 -run ^TestMurabahaServicingHistory$ -v .` | Exit 0. The focused test exercised accepted version 2, rejected superseded and invalid versions, checked ownership and duplicate handling, and reopened the database. |
| `go test -count=1 ./...` | Exit 0; uncached suite passed. |
| `go vet ./...` | Exit 0. |
| `go mod verify` | Exit 0; all modules verified. |
| `go build -buildvcs=false -o ../silkpay.exe .` | Exit 0 from the archived source directory. |
| `node --check center-jobs/SP-37/qa-b/qa-api.js` | Exit 0. |
| `node center-jobs/SP-37/qa-b/qa-api.js` | Final fresh run: exit 0; 37 real HTTP requests. The harness used the archived executable and the supported second demo account configuration. |

## Live observations

- Owner history started empty. Anonymous GET and POST returned 401; the second customer's GET and POST returned the same 404 response as a missing agreement. Cross-customer GET remained 404 after records existed.
- The wrong accepted version returned 409 `wrong_agreement_version`. Version zero and an invalid topic returned 400. None created history.
- Concurrent identical requests returned 201 and 200 with identical receipts and one stored record. Reusing the key for a different topic returned 409. The three topics produced distinct synthetic replies, version-linked receipts, and Submitted → Replied events with UAE timestamps.
- A new executable process opened the same SQLite file and returned identical history, receipt, and event times. Replaying the request returned 200 without adding a row. Balance, Activity, and agreement GET payloads were identical before and after servicing.
- Signed in as the owner in a new Desktop tab and opened the persisted history after restart. It showed the same agreement and the three saved receipts with version 1, synthetic replies, and Submitted/Replied times. Browser coverage was a readback smoke check; submissions and validation were exercised by the live HTTP harness and Go integration test.

## Earlier attempts

The first live run stopped at secondary sign-in (401) because its fixture setting was not supplied. The next run stopped at an invalid harness comparison of POST acceptance and GET detail payloads. Both failures were retained separately. After enabling the second fixture and comparing like-for-like GET responses, the entire harness passed on a new database. No product source was changed.
