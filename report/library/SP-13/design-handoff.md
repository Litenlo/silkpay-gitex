# SP-13 — Activity and saved receipts · design handoff

All screens are editable in the existing **SilkPay Personal → Agreement and Activity** page. Keep the Ink & Mint system. Activity and receipt surfaces are records, so they do not use decorative raster art; the generated Work Laptop Kit artwork remains in the equipment catalogue. Nothing illustrated in Pix is a posted record or a live print preview.

## Pinned Pix revisions

| Surface | Pinned revisions |
| --- | --- |
| Activity feed | 390 px (ref-72120774) · 1440 px (ref-131bdc30) |
| Filtered results and keyboard return | 390 px, reference match and restored row focus (ref-a6fbc418) |
| Persisted receipts | Sent · 390 px (ref-ad64b509) · Received · 320 px (ref-3d0342ce) · Own accounts · 1440 px (ref-81c37c13) |
| Loading, empty, no match, retry and unavailable | 390 px state specimens (ref-716a01c2) |
| Accepted agreement | 390 px with Print agreement action (ref-9de12295) |
| Print (owned by SP-16; unchanged) | A4 paper specimen (ref-459d50bf) · Mobile print readiness, loading and retry (ref-480ded17) |

The mobile prototype demonstrates Activity → Search → matching row → saved receipt → return to the matching row, and Activity → accepted agreement → A4 specimen. Pix Search simulates one query; the product must keep real search, browser history, filters and focus. The return link in the sent-receipt specimen demonstrates the filtered case, not a rule that return always applies a filter. The paper and 320 px wrap stress specimens use their own sample metadata. In the app, all entry points display the same saved reference, posting/acceptance time and terms for the same record.

## Data and state mapping

- **Activity:** use authenticated `GET /api/activity` and the existing owner-scoped detail contract. Show posted transfers and accepted agreements newest first, with reference descending on equal timestamps. Show direction by name (between own accounts, sent, received); the agreement amount is labeled **sale price · no account debit**. Use the server-provided canonical detail reference; never guess from text or prefixes. Show one own-account transfer per Activity feed; retain its separate statement legs and existing statement filters and CSV. Empty feed and empty search results are distinct. Announce loading and result counts; clear returns to all posted records. Keep quotes, drafts and failed mutations out of the feed.
- **Saved receipt:** confirmation success, Activity and authorized statement movement all open the same owner/party-scoped `GET /api/transfers/{reference}` or upstream equivalent. Display saved `reference`, `postedAt`, source and destination labels, direction, amount, and Posted state. For payer/own accounts use returned `feeFils` and `totalDebitFils`; for a recipient show amount credited and saved safe party labels only. Do not return sender-only identifiers, balances, fee or total debit in the recipient projection. Do not re-read mutable recipient names for historical receipts; no second save action or local snapshot.
- **Accepted detail:** use the immutable stored agreement, not estimates or current catalogue terms. Route from Activity, Agreements and acceptance to the same canonical record. Show exact accepted version, start date, accepted UAE timestamp, itemized costs, fees, upfront amount, sale price, and each stored schedule date and amount. Unauthenticated reads sign in and clear protected UI. Unknown and foreign references share generic unavailable copy; transient failures offer a retry of the same read, never a retry of a posting or acceptance. Keep protected responses no-store. Format integer fils to two AED decimals and timestamps in Asia/Dubai; keep due dates as calendar dates.

## Layout and keyboard contract

- At 390 px stack the feed and receipt with 24 px gutters. At 320 px and 200% zoom let rows, names and long references wrap freely; keep the full reference text selectable and do not split digits within monetary values. At 1440 px center up to a 1248 px content area and put receipt summary left and detail right. Collapse columns when their intrinsic content no longer fits; no page-level horizontal scrolling. Use the same markup/reading order at every width.
- Prefer named native links for rows and native buttons for actions, visible Mint focus outlines with offset, and 44–48 px targets. Use Enter on links and Enter/Space on buttons. Following a record moves focus to the detail heading. Back and browser history restore the original search/query or statement filters, then focus the matching originating row; if missing, focus the results heading. Preserve scroll where possible and do not duplicate announcements.
- **Print:** enable a full-width mobile 48 px action only when the authorized accepted snapshot is complete. Preparing announces status and withholds printing. A read failure reports that nothing was sent and permits loading the same reference again. A user activation opens native print; dismissal leaves the record unchanged, restores focus to Print agreement, and does not claim success. Print semantic A4 portrait with white background and approximately 15 mm side margins; hide shell, controls and artwork. Keep the demo/nonbinding notice, repeated table headings and intact rows and totals on long schedules. Use the same accepted snapshot and do not hardcode page counts or fixture terms.

## Evidence and next checks

Visually reviewed saved Pix renders at 320, 390 and 1440 px, including the focus state, receipts, state specimens, and the mobile Print agreement action. Corrected narrow text overflow and desktop search field clipping and reviewed the resulting versions. Pix preview reported font substitution. The attached PNGs are Pix evidence only. No product code changed; API execution, browser keyboard and zoom, native printing, frame headers, and the Center walkthrough were not exercised. QA owns those checks and should use `acceptance-scenarios.md`, including both tested framing policy values and the exact tested SHA.
