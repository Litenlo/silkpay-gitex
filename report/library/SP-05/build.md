# SP-05 — SilkPay shell and live Home

**Tested local commit:** `03711f6c7a994586ade9b48fd9ef378bcebf1309`
**Author and committer:** Project author. No push was performed.

## Delivered

- Ink & Mint desktop and mobile shell based on the pinned desktop Home (ref-85f5e054), mobile Home (ref-c84b092c), and desktop sign-in (ref-bb4f5c7a). The browser uses the system fallback when Work Sans is not installed; Pix also reported font substitution. Navigation and 48-pixel controls are functional additions to the static reference.
- Go session sign-in and sign-out; Home uses owned accounts and the first three records of the server-ordered activity feed. Accounts, UAE-time statement filters, and activity record links remain available. A failed accounts read never presents an AED 0.00 balance. Initial, empty, unavailable/retry, and expired-session handling are implemented.
- The Work Laptop Kit preview reads the item name from the authenticated Go/SQLite API and uses the original same-origin artwork. No transfer submission or financing acceptance is exposed by this stage.
- Runtime consumes `PORT`, `SILKPAY_DB`, and `SILKPAY_SHA`. An ordinary launch uses `frame-ancestors 'none'`; only `SILKPAY_FRAME_ANCESTOR=` changes that directive, to that exact origin.
- Stable selectors include `sign-in-email`, `sign-in-password`, `sign-in-submit`, `sign-in-error`, `sign-out`, `nav-home`, `nav-accounts`, `nav-activity`, `home-balance`, `account-row`, `account-detail`, `activity-row`, `activity-detail`, `activity-empty`, `view-loading`, `view-unavailable`, and `view-retry`.

## Verified

| Check | Observed outcome |
| --- | --- |
| Go format, `test -mod=readonly -count=1 ./...`, `vet -mod=readonly ./...`, `mod verify`, JavaScript syntax, staged whitespace | Passed. Go tests cover real SQLite ownership, sessions, statement filtering, HTTP/asset allowlisting, SHA and fail-closed iframe policy. Go test/vet and both JS syntax checks also ran from the exact archived commit. |
| Exact archived build | Built with `-mod=readonly -buildvcs=false`; `/health` on both isolated loopback instances returned HTTP success, `status: ok`, and the exact tested SHA. Live response headers matched the intended opt-in and ordinary policies. |
| Chromium desktop and mobile | At 1440 × 900 and 390 × 844 CSS px (DPR 1), inspected rendered screenshots. Invalid credentials displayed the generic error. Keyboard Enter signed in as `amina@example.test` using a private synthetic fixture. Home displayed AED 9,500.00, with Everyday Current AED 7,500.00 and Savings AED 2,000.00. The current-account detail, empty Activity, equipment artwork, and sign-out were exercised. |
| Real backend interruption | Stopping the isolated preview caused Home to show unavailable accounts and activity with Retry and no displayed balance. Restarting the same binary with the same SQLite file and clicking Retry restored AED 9,500.00 without signing in again. |

Browser screenshots are attached separately. The isolated test processes were stopped and the temporary password fixture removed. The Center-hosted iframe interaction and the full demo walkthrough remain QA-owned and were not run here. The browser used a fresh empty feed; posted-event ordering and owner access were exercised by the Go tests, not a posted-event browser walkthrough. The transient loading indicator was not separately captured.
