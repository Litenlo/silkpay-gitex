# SP-19 · Account notifications

**Tested local commit:** `5baf5aae4ffea02749693876731cd9594737be1a` — Show posted transfer notifications with persistent read state. Author and committer: Project author. Not pushed.

## Delivered

Notifications appears in the authenticated SilkPay shell with an accessible positive unread badge, empty and retry states, and linked alerts showing amount, UAE time, full transfer reference, and explicit Read/Unread status. The screen uses the SP-19 Ink & Mint design handoff without introducing new imagery. Tester hooks include `nav-notifications`, `notifications-badge`, `notifications-empty`, `notification-row`, `notification-reference`, `notification-read-state`, `notification-mark-retry`, and the existing receipt hooks.

`GET /api/notifications` projects the signed-in customer's committed transfer activity joined to the authorized posted receipt. `PUT /api/notifications/{reference}/read` stores the first read in SQLite schema v7, keyed by customer and persisted reference. The browser waits for a successful receipt load before writing the marker; a failed write leaves the receipt available and offers a marker-only retry. Browser Back and the visible Back link restore focus to the notification row. Transfer posting, balances, activity and receipt authorization are unchanged.

## Verified on the tested build

| Check | Observed result |
| --- | --- |
| Go test, vet, build; JavaScript syntax | Passed from the committed source archive. Real SQLite integration covered fresh empty, quote and rejection exclusion, rollback, missing receipt and financing exclusion, duplicate confirm, concurrent read, owner isolation, unchanged balances, stable tie-break, sign-out/re-login and DB reopen. |
| Chrome 158, 390 × 844, DPR 1 | Touch navigation and activation. Posted AED 250.00 from Current to Savings; saw one unread alert and matching saved receipt. Activity and an inbox reload did not mark it; opening from the inbox did. Visible Back restored row focus, reload retained Read, and sign-out cleared the badge. No horizontal overflow on the captured screens. |
| Chrome 158, 1440 × 900, DPR 1 | Tab/Enter opened the receipt; browser history Back restored row focus. The disposable SQLite failure cases verified a failed receipt read writes no marker and a failed marker still shows the receipt and retains the unread badge. Marker-only retry succeeded. Unread and read screenshots and separate JSON evidence saved. |
| Gryphon Desktop, 390 × 844, DPR 1 | Signed in independently and opened Notifications. The previously read transfer was still present, with the full reference visible and no unread badge. |
| `/health` and frame headers | All three live instances returned the tested SHA. `/` returned `frame-ancestors 'none'` for unset and ``, and exactly `frame-ancestors ` for the sanctioned opt-in. No conflicting X-Frame-Options header. |

## QA handoff

The [loopback development preview](/) contains the tested posted/read transfer. Use a fresh disposable database for the Center walkthrough; QA owns that walkthrough and the actual Center iframe check. The private development login fixture was not included in the artifacts.

Saved-recipient outbound and incoming alerts are blocked by upstream capability: this checkout's saved-recipient directory does not post external transfers or expose authorized incoming receipts. Only the real own-account posting and receipt path is implemented and verified; no mock recipient alerts or payer-only data are exposed.
