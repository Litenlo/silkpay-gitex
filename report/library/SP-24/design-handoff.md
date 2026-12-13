# SP-24 · Agreement archive — design handoff

In authenticated Financing, place **Agreement archive** above the offer/catalogue content so the entry remains visible with no drafts or offers. Keep the existing Activity agreement link and transfer receipts separate. Archive contains accepted agreements only; drafts, pending offers, and retired offers are not archive entries. Opening or printing is read-only and must not create activity, alter instalments, or debit an account.

## Editable Pix revisions

All four new frames are grouped on **Agreement and Activity** in the existing SilkPay Personal master. Open the application-relative links in Gryphon.

- [Populated archive · 390]( ref-888b4b2e)
- Reopened agreement · 390 (ref-cd009614)
- Empty archive · 390 (ref-99f8396f)
- Populated archive · 1440 (ref-4a37e2ba)
- Reused, unchanged: SP-16 A4 print layout (ref-459d50bf).

Both populated list frames link to the reopened specimen, which links to the existing A4 specimen. The reopened specimen’s return goes to the mobile list in Pix; in the app it returns to the list at the current viewport. Financing entry/return routes are specified here rather than wired into old Pix frames. The values and version typography are reference examples from SP-16, not live data. Display the service’s integer `offerVersion` as-is (e.g. “Version 3”), not a fabricated decimal.

## Data and UI behavior

- Use existing authenticated `GET /api/murabaha/agreements` (`{agreements: [...]}`) and its newest-first order. Show the saved asset name, agreement `reference`, accepted `offerVersion`, and `acceptedAt` in Asia/Dubai. A successful empty list shows “No accepted agreements yet.” A pending read shows “Loading agreements…”; a read failure shows “Couldn’t load agreements” and Retry. Do not present a failure as empty.
- Open by **agreement reference**, not draft reference, catalogue asset ID, or latest offer. Use `GET /api/murabaha/agreements/{reference}` and render the attached accepted offer snapshot. Preserve the saved asset and version, acceptance time, start date, acquisition cost, fixed profit, fees, upfront payment, total, and all original dated instalments. Current settlement status, if shown elsewhere, must not rewrite those saved terms. Resolve owner on the server; unknown or foreign references share a generic unavailable state. Session expiry returns to sign-in and clears protected data. A transient detail failure can retry the exact reference; hide Print until the complete snapshot is loaded.
- Reuse the existing SP-16 accepted-agreement print implementation and portrait A4 layout, using the same loaded immutable snapshot as the screen. Do not redesign A4, reprice, or regenerate the schedule. Print is explicit; closing the dialog retains the same agreement and restores focus without claiming a print succeeded.
- At 390 px use 24 px insets and stack asset, reference/version, acceptance date, then a 48 px action. At 1440 px use the existing shell and align the same data in a horizontal row; collapse to a stack before any value truncates. Use content-driven heights and no horizontal page scrolling; keep the detail a readable reflowing screen, not a scaled A4 image. Give each row a distinct accessible Open name including its reference. On open move focus to the detail heading; on back restore previous scroll and focus to that row’s Open link, or to the archive heading if it is gone. No illustration is needed for this document list.

## Verification and QA

Visually reviewed the four pinned Pix frames; corrected and rechecked the overflowing empty-state copy. The final renders had no overflow, clipping, text collision, alignment, or rendering findings. Confirmed the Print layer targets the unchanged SP-16 A4 revision. The PNGs are Pix renders, not application screenshots. Source inspection at `1639c57473c1fae6e49cb30c12678c53da27c2ac` confirmed the owner-scoped reads and versioned offer storage. The existing `TestVersionedOfferLifecycle` was attempted but did not run: Go was not available on PATH or at the standard Windows installation path. No live application or print checks ran in the design stage.

QA owns the Desktop walkthrough on a tested SHA with disposable synthetic data: open a truly empty archive; accept an agreement; record its reference, version, timestamp, full terms and schedule; reopen and print it. Issue a different later offer on a separate eligible draft (same-draft reissue is rejected after acceptance), confirm the offer alone is absent from the archive, then re-read and reprint the first agreement and compare the recorded fields. Include a restart on the same SQLite database and use a second synthetic owner to verify an empty owner list and generic inaccessible detail. Exercise 390 × 844 and 1440 × 900 CSS px including keyboard return focus, and collect print-preview evidence. Verify the tested shell headers: default and near-miss `SILKPAY_FRAME_ANCESTOR` yield `frame-ancestors 'none'`; only `` permits the Center origin. Do not mark any runtime check passed until executed.
