# SP-28 — SilkPay Personal icon system and visual hierarchy

Five editable frames extend the existing SP-02 master. The existing product artwork and printable agreement are unchanged. This ticket uses editable interface glyphs instead of adding a decorative illustration.

## Pinned Pix revisions

| Reference | Revision |
| --- | --- |
| Components · icon library | Icon library (ref-54efa560) |
| Components · empty Activity | 390 px (ref-97334596) · 1440 px (ref-556c8586) |
| Transfers · posted receipt | 390 px (ref-069d4574) · 1440 px (ref-72903e6d) |

## Icon contract

- Use a 24 × 24 design grid and a 2 px optical stroke. Use rounded caps and joins in production SVG. At compact nav sizes (18–20 px) retain optical weight and center the glyph in the icon slot; the control is still at least 48 px. Use SVG `currentColor` with transparent interiors; Pix specimens use editable shape layers and matching-surface cutouts, not linked component instances. Duplicate the named specimen or its glyph layers; the PNG is for review, not shipping.
- Universal: Home (house), Accounts (card), Transfers (opposing legs, a section glyph, not the direction or sign of a transaction), Receipt (document), Financing (equipment), Activity (clock). Do not mirror these even when row order reverses. In RTL mirror Back, Forward and inline disclosure chevrons; leave vertical expand/collapse, status and monetary signs unchanged. Keep masked account suffixes, references, amounts and timestamps isolated from adjacent bidi text. Use logical layout properties and do not reverse keyboard order independently of visual order.
- Default label and icon: `#B3C2C2`. Current section: `#7DE7BD`, raised `#263438` surface, stronger text and a persistent 3 px marker at inline start on desktop or below the label on mobile. Reflect the state with `aria-current="page"`. Focus-visible: 2 px mint outline offset by 3 px. It can coexist with current and must not clip on a rail or safe-area edge. A glyph beside an accessible label is decorative (`aria-hidden`); an icon-only action needs an accessible name and a 48 px target.

## Layout and states

- Work Sans with system fallback; major title 32 px mobile / 44 px desktop, secondary empty title 23–28 px, body 16/24, labels 14/20, receipt amount 40/52 or 56/66 with tabular figures. Use ink `#101619`, graphite `#1B2529`, raised `#263438`, text `#F2F6F4`, secondary `#B3C2C2` and mint `#7DE7BD` (ink text on mint controls). Use 8/12/16/24/32/48 spacing steps.
- 390 px: 24 px main gutters, single scrolling reading order, full-width empty action, receipt heading/status/amount before its saved fields. Respect safe-area and prevent any pinned navigation from covering content or focus. The nav specimens demonstrate selected and focused states, not changes to information architecture: preserve all current destinations (including Recipients and Notifications), sign-out, the synthetic-data notice, and the existing route to equipment financing. Do not remove or rename routes to match the pictured subset. Apply the glyph and label pattern consistently when implementing it.
- 1440 px: separated Activity navigation and content; 104 px outside receipt gutters with a 32 px column gap. Collapse the receipt to one column when either block can no longer hold long localized labels, AED totals or references. Do not crop important values or use a fixed artboard height in production.
- Empty Activity means a successful response with zero posted records. Keep navigation available, show the clock, tell the user what populates the list, and link View accounts without changing data. Loading reserves space and announces status, while unavailable uses explicit error copy and Retry; neither is a true empty state. If filters are present, distinguish no matches and offer to clear filters. A populated row links to the exact authorized saved transaction; Back returns to Activity and restores prior context when available.
- Use authoritative posted status, amount, masked parties, reference and Asia/Dubai time; preserve fees, totals and other existing fields as applicable even though the illustration shows a simple internal transfer. Never construct a posted receipt from a failed or pending operation. The AED number, accounts, date and reference in Pix are synthetic examples. Transfer receipts are not agreements; agreement print is outside this ticket.

## Design verification

Inspected the final five saved Pix renders, the editable component hierarchy and Activity Auto Layout groups. Checked visible glyph direction, empty-state ordering, active/focus separation, and receipt hierarchy at both widths. Pix reported no text overflow, clipping, text collisions or control-alignment findings on these revisions, but reported font substitution. Check real font metrics, long Arabic strings, actual keyboard behavior, focus restoration, and authenticated receipt data in the real local Go/SQLite app during development and QA. No runtime check, financial action, or demo walkthrough was performed for this design stage.
