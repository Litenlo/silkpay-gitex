# SP-33 — SilkPay icon system and visual hierarchy

**Tested commit:** `6eb9c5d0838c0ece8edc6934e3fcbc5cb7b6e77a` (Project author, local only; no push).

[Fresh synthetic QA preview](/) · [Live build SHA](/health) · [Accepted Pix revisions](/work/SP-28/design-handoff.md)

Applied the rounded SP-28 icon set and ink-and-mint hierarchy to the existing Go/SQLite Home, Accounts, Transfer review, posted receipt, Financing and Activity screens. Navigation keeps all existing destinations and accessible text. A persistent current marker is separate from keyboard focus. RTL mirrors Back and directional disclosure, not the section icons. The financing artwork and existing financial workflows are unchanged.

| Verification | Observed result |
| --- | --- |
| Go tests, vet, module verification, production build, JavaScript syntax, and Git whitespace | Passed. The local preview reported the tested SHA. |
| Chromium at 390 × 844 and 1440 × 900 CSS px, DPR 1 | Captured Home, Accounts, empty Activity, Financing, and transfer review. Checked no horizontal overflow, keyboard focus plus current marker, real financing artwork, and AED 25.00 review with heading focus. |
| Loading, error, and successful empty Activity | At both widths, pausing the request exposed the announced loading state; failing it exposed an announced error rather than empty results. Retry reached the real empty SQLite-backed Activity, and View accounts opened Accounts. |
| Posted receipt and Activity | A single own-account synthetic transfer on a disposable SQLite database produced a receipt with a saved reference and UAE timestamp. Navigating back from the matching Activity receipt restored row focus. |
| Arabic RTL | At 390 px visual order followed RTL; the Back glyph mirrored, Receipt and navigation glyphs did not, and the receipt heading translated in place. |
| Framing headers | Default denied all ancestors; exact Center opt-in allowed only ``. QA owns the Desktop walkthrough and iframe acceptance. |

The embedded browser also rendered signed-in mobile Home; its next click after the viewport change required sign-in again. Responsive Activity and transfer evidence comes from the successful isolated Chromium run, not that interrupted Desktop attempt. The app uses the existing Work Sans/system fallback; this is not a pixel-exact Pix export.

[Runtime assertions](developer-runtime.json) · [Frame headers](developer-preview.json) · [Desktop empty Activity](activity-empty-1440.png) · [Mobile empty Activity](activity-empty-390.png) · [Mobile Arabic receipt](receipt-rtl-390.png)
