# SP-41 — Localized Pix coverage and engineering reuse

The editable **SilkPay Personal** master remains the source for the design. The thirteen Arabic variants below extend the twenty previously indexed revisions in the [main handoff](design-handoff.md). All balances, product quotes and transfer values in Pix are synthetic design fixtures, not posted records.

| Arabic surface | 390 px | 1440 px |
| --- | --- | --- |
| Sign-in and language choice | Pix (ref-b0013db2) | Pix (ref-23a7a029) |
| Home/Accounts, balance and empty activity | Pix (ref-7121593f) | Pix (ref-4488bdcb) |
| Transfer form and invalid amount | Pix (ref-2da2d2c8) | Reuse this single-column field group in the desktop transfer shell. Do not split labels, values, and errors into different reading columns. |
| Transfer review | Pix (ref-b5372b3f) | Pix (ref-2a5095e9) |
| Equipment catalogue | Pix (ref-56fbe7b1) | Pix (ref-16ee4164) |
| Firm Murabaha offer | Pix (ref-a67f4a08) | Pix (ref-4c73f9f2) |
| Agreement review, consent unchecked | Pix (ref-165a7346) | Pix (ref-7a79209b) |

## Reuse instead of duplicate artboards

- Keep the two existing Arabic receipt revisions and the French mobile sign-in, transfer review, and receipt revisions indexed in the [main handoff](design-handoff.md). Reuse the approved LTR structure for French desktop sign-in, Accounts, transfer input, catalogue, offer, and agreement. Use the French mobile sign-in and transfer review as wrapping examples; allow text, buttons and notices to grow, not shrink or truncate. Keep the live localized copy and existing French flows from SP-32. Use the responsive French receipt/review revisions for long-copy regression targets.
- Use the [accepted SP-31 Arabic state and schedule designs](../SP-31/design-handoff.md) for full dated instalments, the neighbouring notification states, and the existing print specimen. Mount the established estimate, application and possession states between catalogue and firm offer. A preliminary estimate is not a firm offer, reviewing the agreement does not debit funds, and the full server agreement must remain available; the new agreement specimens show its screen summary and explicit consent gate, not a substitute legal document. Keep SP-16 print ownership.
- Reuse the pinned editable component and state specimens (ref-e7b3f3eb) for focus, loading, empty, error, and success. The mobile validation frame shows the reusable separate focus and error boundaries; the mobile Accounts frame shows a grouped balance panel; the sign-in frames group form and artwork independently. Shared fills: `Brass & Limestone / Canvas` (`#181614`, artboard backdrop) and `Brass & Limestone / Primary action` (`#F2BE83`, primary action surfaces, e.g. mobile transfer and both offer layouts). These are reusable grouped specimens and token bindings, not published linked component instances.
- Keep the generated photos in the separate artwork layers. Use the shipping crop files and alt-text contract in the main handoff; never mirror the photographs in RTL. On mobile stack photo above content. At desktop follow the pinned RTL column positions. Treat email, AED values and references as independently directed LTR content; right-align Arabic labels, except centered button labels.

## Verification and limits

Reviewed the thirteen saved revisions in native Pix at the stated frame widths. Native layout inspection of the font-bearing sources and recovered sign-in and offer revisions confirmed editable Unicode layers, the project Noto Sans Arabic font, independent artwork and canonical values, and named frame groups. Review PNGs showed no unresolved geometric text overflow, clipping, or collisions. The mobile sign-in preview flags `Email hint` because it expects a centered control caption; this is intentionally a left-aligned LTR field value rather than a button caption. The earlier 390 px sign-in draft using generic Noto Sans is superseded; only the project-font revision above is a handoff target.

[Mobile validation evidence](transfer-validation-ar-390-pix.png) · [Desktop sign-in evidence](sign-in-ar-1440-pix.png). The Pix raster renderer can substitute fonts and shows disconnected or misordered Arabic glyphs. The PNGs verify placement, not shaping or bidi. The standalone HTML export and interactive browser sign-in were not used in this stage; prior export limitations do not validate the real layout.

Implementation QA: verify joined Arabic, mixed-direction AED, email and references, long French copy and keyboard/focus/error reading order at 390 and 1440 CSS px in the real local Go/SQLite app. Confirm reduced motion and contrast, capture before/after on the tested commit, and exercise a durable action with synthetic data only. QA owns the Center walkthrough and both CSP framing checks; none of those app checks ran as part of Designer.
