# SP-29 — SilkPay Personal photography handoff

Original generated photography extends the existing editable SilkPay Personal master. Warm limestone, directional shadows, graphite and restrained jade connect a quiet courtyard on welcome to the Work Laptop Kit on financing. No text, logos, rates or balances are baked into the imagery.

## Pinned Pix revisions

| Placement | 390 px | 1440 px |
| --- | --- | --- |
| Welcome / sign-in | Mobile (ref-e585d870) | Desktop (ref-b611b6be) |
| Catalogue / financing draft | Mobile (ref-f8b98c23) | Desktop (ref-a4fe6bfd) |
| Existing Home / accounts (prototype destinations; unchanged) | Mobile (ref-fecd39f4) | Desktop (ref-cb98190f) |

## Raster exports and placement

| Asset | PNG delivery | Pix box | Art direction and crop |
| --- | --- | --- | --- |
| Welcome desktop | `welcome-desktop.png` · 1536 × 1024 | 630 × 420 | Full 3:2 frame, below the welcome heading and next to the credentials. |
| Welcome mobile | `welcome-mobile.png` · 1536 × 808 | 342 × 180 | Center crop across full source width, starts 108 px from top. Keep the arch opening and pool reflection. Place below the form. |
| Catalogue desktop | `catalogue-desktop.png` · 1536 × 1024 | 660 × 440 | Full 3:2 frame alongside the pricing and installment disclosure. |
| Catalogue mobile | `catalogue-mobile.png` · 1536 × 862 | 342 × 192 | Center crop across full source width, starts 81 px from top. Keep the entire laptop, adapter and cable. |

Use an art-directed `<picture>` or equivalent local assets; preserve the image slot ratio and size it before the image loads. Choose the crop by layout, not device detection. At 390 px use 24 px gutters and normal document scrolling. Never place credential fields, prices or other text over the photos. At narrow widths or in a compact viewport keep the welcome art below the form; it may be deferred or omitted rather than delaying sign-in. For the kit retain all three objects; if an intermediate ratio clips a piece, use the full frame instead. Keep the image separate from actions, and retain visible focus and contrast on the existing ink, graphite and mint surfaces.

## Alternative text and states

- **Welcome:** decorative in sign-in; use `alt=""` and no focus target. Optional editorial caption outside the app: “Sunlit limestone arch reflected in a courtyard pool.” Do not announce duplicate branding.
- **Catalogue:** “Open graphite laptop with a power adapter and coiled USB-C cable.” Use empty alt only if adjacent text already describes all three items. Do not add pricing, approval claims, brands, or unverified hardware specifications to alt text. Treat the photo as an illustrative product image, not contractual evidence.
- If either image fails, keep all labels, controls and selection behavior available. Welcome can omit the decoration; catalogue can retain a neutral reserved image slot while item name and actual availability stay visible in text. Do not reuse a draft CTA for unavailable equipment or present a stale quote as current.
- The saved welcome variants show the existing generic error specimen. Default, pending and error remain application states; artwork is not error feedback. The catalogue variants show the existing draft, with sample values as editable Pix text. In the product, item names, cost, fixed profit, installment terms, customer/account names and balances come from the existing real local Go/SQLite application. Sign-in, Home and review destinations were retained in the copied Pix layers; the application and print agreement are unchanged.

## Verification

Inspected both generated originals and the final four Pix renders. Both crops preserve the intended subjects; text stays outside the image layer and Pix reported no text overflow, clipping, collisions, or control-alignment findings. Pix reported font substitution. Reopened both mobile PNG exports to verify dimensions. No browser, authentication, or financing transaction was run in this design stage; QA owns the walkthrough.
