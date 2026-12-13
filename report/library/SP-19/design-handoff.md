# SP-19 — Notifications inbox design handoff

Use the existing SilkPay Personal Pix master and Ink & Mint system. The feature uses text and surfaces, not decorative raster art. Prototype fixtures demonstrate visual states; they are not live transfers, receipt reads, or proof of persistence.

## Pinned Pix revisions

| Surface | Saved revisions |
| --- | --- |
| Authenticated Home entry | 390 px (ref-fecd39f4) · 1440 px (ref-cb98190f) |
| Badge | Positive and zero count (ref-d1caa1f6) |
| Unread inbox | 390 × 844 (ref-fb4ee6c9) · 1440 × 900 (ref-c8d9bb44) |
| Receipt and return | Own-account receipt from Notifications (ref-b2c822bc) · Read inbox with restored row focus (ref-7bbaccb7) |
| Empty, loading and failure | Fresh empty inbox (ref-eee95bf5) · Loading and recovery specimens (ref-3b90a5af) |
| SP-13 saved receipt reference | Own accounts · 1440 (ref-81c37c13) · Received · 320 (ref-3d0342ce) |

Prototype entry at zero: Home → Notifications → empty; positive count: badge specimen → unread inbox → linked receipt → read inbox with restored outline. The desktop inbox demonstrates the wide row but reuses the mobile receipt and return frames in Pix; the product must stay responsive throughout. The own-account specimen retains AED 250.00, SP-T-001 and the same posted timestamp across all three states.

## Data source and state changes

- Project committed, receipt-eligible transfer events from the real local Go/SQLite app. Enforce one alert per authenticated customer and stable posted transfer reference across statement legs and posting retries. List newest first with reference descending as tie-breaker. Exclude quotes, opening balances, failed/rolled-back postings, and financing. Include existing eligible history; absent markers mean unread. Sent and received alerts use signed-in perspective and independent markers; incoming requires an authorized saved receipt and must never expose payer-only data.
- Use the agreed equivalent of `GET /api/notifications` for `{items, unreadCount}`. Render `direction` as between own accounts, sent or received, AED from integer fils to two decimals, posting time in Asia/Dubai, full reference and explicit Read or Unread state. Show the badge only for a positive count. The full link has an accessible name such as “Notifications, 1 unread”; at zero use “Notifications”. No separate badge focus stop.
- A row activation follows the existing same-origin authorized posted receipt route using the encoded reference. Only after a successful receipt read **from Notifications** may the client call `PUT /api/notifications/{reference}/read` or equivalent. Opening the inbox, focusing a row, reload alone, or opening from Activity/Statements must not mark it. The server owns the first `readAt` and returns the same value on repeat, including concurrent updates. Do not decrement optimistically. Refresh badge and row from confirmed server state; retain read alerts as links. Reconcile after sign-in, inbox entry, receipt return and a successful local posting; discard stale responses after logout/account switch and prevent older reads from overwriting newer state. No browser storage as the source of truth.
- Loading is not empty. A failed inbox read offers an inbox retry. A failed receipt read offers a receipt retry and does not change its marker (say it remains unread only if it was unread). A failed marker write after a successful receipt read leaves the receipt visible and offers a nonblocking retry of only the marker. Do not persist markers for unknown/foreign references; return generic unavailable for both, and route expired sessions to sign-in. Protected data and counts must not leak across sessions. Use no-store and session/same-origin protections. No notification read or marker update changes a balance, ledger or receipt.

## Responsive and keyboard behavior

- Keep Notifications in authenticated navigation without displacing Home destinations. At 390 CSS px use 24 px gutters, stacked details and one full-width receipt link per row; at 1440 use a centered region up to 1248 px with direction/state, reference/time and right-aligned amount. Collapse columns before the content collides; wrap long references without truncating digits or adding horizontal page scroll. Use one semantic link per alert and generous touch targets.
- Use visible Mint focus treatment, native keyboard activation, one polite loading/count announcement, and a nonblocking marker error announcement. Focus the receipt heading when it loads. Visible Back and browser Back return to the same inbox position and row when present, otherwise the inbox heading. The outline in the read specimen illustrates actual keyboard focus, not a permanent border on read rows.

## Verification boundary

Reviewed saved Pix renders for Home entry and the inbox at 390 and 1440 CSS px, badge, empty, receipt, restored focus, and recovery; checked the editable unread-row hierarchy and receipt target in the saved layout. Pix reported font substitution. The attached PNGs are design evidence. The real API, reload/restart persistence, browser keyboard/mobile flow and framing headers were not tested in this designer stage. QA owns the walkthrough and tested SHA; follow `acceptance-scenarios.md`. Keep Center framing restricted to the exact `` opt-in, and deny framing otherwise.
