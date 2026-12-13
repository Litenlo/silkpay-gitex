# SP-16 — Printable financing agreement

## Editable master and evidence

- A4 agreement — pinned revision (ref-459d50bf)
- Print states at 390 px — pinned revision (ref-480ded17)
- [A4 render](agreement-a4.png) and [mobile print-state render](print-states-390.png) — design evidence, not browser-generated print output.

Both frames are on **Agreement and Activity** in the shared SP-02 master. Headings, disclosures, values, schedule rows and controls are editable in named layout containers. The print sheet uses typography and rules instead of illustration to conserve ink; the implementation must use selectable text rather than flattening the design into an image.

## SP-13 dependency — pinned Activity and receipt designs

- SP-13 Activity · 390 px (ref-72120774)
- SP-13 saved transfer receipt · 390 px (ref-ad64b509)
- SP-13 accepted agreement entry with Print agreement (ref-9de12295)
- [SP-13 Center handoff and full revision index](/work/SP-13/design-handoff.md)

The mobile Activity agreement row opens the accepted agreement design, whose Print agreement control targets the SP-16 A4 specimen. The saved transfer receipt remains a separate record. References and timestamps on the paper and screen specimens are illustrative; the real app must display and print the same authorized saved snapshot.

## Data and behavior

- Show Print agreement only for an authenticated, owner-scoped accepted agreement. When reached from Activity, resolve the exact saved reference. Opening or printing must not mutate the agreement, create activity, collect an instalment, or debit an account.
- Bind the document to the persisted snapshot: asset, reference, accepted version, accepted timestamp in Asia/Dubai with explicit timezone, agreement start date, cost, fixed profit, additional fees, upfront payment, total sale price, and all saved due dates and amounts. Do not read current catalogue prices or recompute a historical schedule. Render AED with two decimals and tabular numerals. The specimen shows AED 4,000.00 + AED 400.00 = AED 4,400.00; no fees or upfront payment; four AED 1,100.00 instalments due 28 February, 31 March, 30 April and 31 May 2027. Never use specimen values as fallbacks.
- **Ready:** expose a keyboard-accessible Print agreement button after all data loads; explicit activation opens the native print dialog. **Preparing:** announce loading and withhold print. **Read failure:** explain that nothing was sent to print and offer Retry loading for the same reference. **Expired session:** return to sign-in. **Missing or unauthorized:** show a generic unavailable message without disclosing existence. No incomplete record is printable. **Dialog closed:** keep the same agreement onscreen and restore focus to Print agreement; do not claim printed or saved.

## Screen and paper layout

- Screen: use the existing Ink & Mint shell. At 390 px keep 24 px gutters, a full-width 48 px action and one scrolling reading order. On wider screens the action may sit beside the accepted agreement heading; stack and wrap before content clips. Do not use a reduced A4 image as the only mobile view.
- Print: A4 portrait (210 × 297 mm; Pix specimen 794 × 1123 CSS px), white paper with dark type and approximately 14–15 mm side margins. Keep semantic disclosure rows, a schedule table and the nonbinding demo notice. Hide shell, controls and illustration; do not depend on background graphics. Preserve totals and instalment rows across page breaks, repeat schedule headers, and paginate longer content without shrinking or hardcoding the specimen's page count. Destination, scaling and optional headers/footers are browser-controlled.

## Verification

The unchanged saved A4 and 390 px Pix revisions were visually reviewed. The paper shows the full AED cost breakdown, accepted version and timestamp, and all four dated instalments. Pix found no overflow, clipping, collisions or control-alignment issues and reported fallback font substitution. The SP-13 pins are the released design artifacts from its completed designer handoff. Browser print preview, PDF pagination and live keyboard behavior were not run and remain implementation/QA checks.
