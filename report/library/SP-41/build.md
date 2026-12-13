# SP-41 — Brass & Limestone live redesign

- Tested local commit: `381dbff2c3dc5e7a0ddb1a6e7efec5121f4a1e22`. Author and committer: Project author. No push.
- Before baseline: `aec79cad013ce83caadcfd47b742a02157cdb22f`.
- Design source: [references](design-references.md), [editable Pix handoff and imagery](design-handoff.md), [localized Pix pins](localization-coverage.md).

## Implementation

The live Go/SQLite app now uses warm limestone neutrals, a brass primary action and a distinct transfer-success treatment. Home leads with the real available balance and transfer, followed by accounts and activity. Accounts separate the balance from the directory. The transfer review surfaces total debit, and the receipt isolates its canonical reference in RTL. The catalogue uses the approved device still life; the firm offer and agreement retain their real quote, due dates and explicit acceptance action. Responsive JPEGs are served from the same origin. The welcome art is decorative; the catalogue alt is localized. No business API, account seed, print layout, or financing calculation changed.

## Developer checks

- Built the two Git archives separately. Go tests, vet and module verification passed on the final archive; changed JavaScript syntax and Git whitespace checks passed. `/health` reported the exact tested SHA. Default and trailing-slash CSP blocked framing; only the exact Center origin was permitted when configured, with no conflicting legacy header.
- [Final Chromium evidence](developer-after.json) and [baseline evidence](developer-before.json) record 390 and 1440 CSS pixels at DPR 1 with disposable local SQLite. The replay checked reduced motion, keyboard focus, required-field validation, a temporary read failure and retry, and the empty state. Measured contrast: 14.03:1 text/panel, 9.21:1 muted/panel, 10.19:1 primary foreground/background, 10.30:1 focus/raised and 3.61:1 field border/raised. These are selected pairs, not a full accessibility conformance claim.
- The [developer walkthrough](developer-walkthrough.md) records a real AED 125.50 synthetic transfer, its reloaded receipt, and a separately accepted AED 4,400 agreement with four instalments and no account debit. Browser sessions used a synthetic Amina session issued by the real sign-in API; sign-in form appearance and image loading were checked, not interactive credential entry.
- Screenshots compare baseline (left) and final (right): [Home and sign-in, 390](comparison-home-mobile.png) and [1440](comparison-home-desktop.png), [French review and Arabic receipt, 390](comparison-flows-mobile.png), [catalogue and Arabic offer, 1440](comparison-financing-desktop.png). Final captures include [Arabic validation](after-validation-ar-390.png) and [French agreement](after-agreement-fr-390.png). Captured routes had no page-level horizontal overflow; developer visual review found readable French review copy, joined Arabic, and an intact AED amount and receipt reference at 390 px.

The formal visible Desktop walkthrough, independent accessibility checks and actual Center iframe verification remain with QA. Browser typography uses the declared system fallback where Work Sans or Noto Sans Arabic is unavailable locally; no external font service is required.
