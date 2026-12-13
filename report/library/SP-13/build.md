# SP-13 development rework — Activity, receipts and print layout

Tested commit: `65d3c9e72672338464cf03dcbcdcd8a1f83af1e8` (local only; Project author as author and committer).

Both generated transfer picker test IDs are lowercase (`transfer-sourceid`, `transfer-destinationid`). The request field names and transfer behavior are unchanged. The existing Activity, receipts and print implementation was not changed; see `design-handoff.md` for the pinned Pix revisions, including SP-16.

- PASS: `node --check transfer_views.js`, `go test -count=1 ./...`, `go vet ./...`, and `git diff --check`.
- PASS: the loopback build reported the exact SHA at `/health` and returned the exact configured Center frame ancestor. Built with automatic VCS stamping disabled after the checkout ownership check failed.
- PASS: the Desktop browser signed in to the seeded SQLite service, inspected the live lowercase destination hook and unchanged `destinationId`, selected `DEMO-OMAR`, reviewed AED 25.00 with no fee, and confirmed a posted sender receipt. See `rework-developer-checks.json` and `rework-developer-receipt.png`.

Initial sign-in attempts on the unseeded preview failed; the regression passed on the separately seeded preview. QA owns the formal walkthrough and native dialog, neither of which was run in this stage. Prior QA mobile keyboard return, default/near-match framing and one-page A4 checks apply to `16514cf4b40d22f74b9ee06d758a7b346e6485dc`, not this rework SHA.
