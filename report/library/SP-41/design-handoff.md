# SP-41 — Brass & Limestone design handoff

**Status: Designer handoff complete.** The existing SP-02 SilkPay Personal master includes the twenty baseline revisions below and thirteen [localized RTL variants and reuse references](localization-coverage.md). This package is a designer-stage result, not a live app change. Product values shown in Pix are synthetic specimens. Use the existing Go API and SQLite records when implementing; do not replace functional journeys or persisted data.

## References and decisions

- [Revolut](https://www.revolut.com/en-IE/bank-account/): its official account page groups everyday money management and describes transfers in a few taps. For SilkPay, show the available balance first and make transfer the strongest action. The [requested App Store listing](https://apps.apple.com/ie/app/revolut-mobile-finance/id932493382) did not render its screenshots in the review browser.
- [Banco Plata](https://bancoplata.mx/en/app): its official app page foregrounds payments and transaction history. For SilkPay, make input, review, and posted outcome distinct; put the total debit on review and the stable reference on the receipt. The [payment PDF](https://prime.platacard.mx/file-service/static/Plata_Credito_Metodos_de_pago.pdf#page=4) did not render; no screenshot-specific finding is claimed.
- [T-Bank on RuStore](https://www.rustore.ru/catalog/app/com.idamob.tinkoff.android): the bank's public gallery puts easy money management, quick bill payment and transfers together on one promo panel. The listing text distinguishes daily payments from savings and investments. For SilkPay, put Transfer near the available balance and place secondary accounts below the main account. The [requested article](https://www.tbank.ru/finance/blog/new-mb/) failed certificate validation; the substitute is promotional material, not evidence of the signed-in screen layout or interaction speed.
- [Wio Personal](https://wio.io/): the official site highlights everyday sending and a UAE-oriented product catalogue. Keep AED visible and treat financing as a distinct journey, without borrowing brand elements or product terms.
- [Reference brief](design-references.md): Vigo Jansons’s limestone and daylight and Manuel Chinchilla’s warm device lighting informed the asset direction. No reference photos, logos or interface artwork are included in the shipping asset candidates.

## Pinned editable frames

| Frame | Saved revision | Review |
| --- | --- | --- |
| Home / accounts · 1440 | Pix (ref-741513f9) | [Reviewed](home-1440.png) |
| Home / accounts · 390 | Pix (ref-43734f9a) | Reviewed |
| Sign-in · 1440 | Pix (ref-aba65993) | Reviewed |
| Sign-in · French · 390 | Pix (ref-47bc818d) | [Reviewed](sign-in-fr-390.png) |
| Transfer input and error · 390 | Pix (ref-bc9cac11) | Reviewed; field value intentionally left aligned |
| Transfer review · 390 | Pix (ref-21b19e4a) | Saved |
| Transfer review · French · 1440 | Pix (ref-a67036b9) | [Reviewed](transfer-review-fr-1440.png); Pix reported font substitution |
| Posted receipt · 390 | Pix (ref-355d4543) | Saved |
| Transfer review · French · 390 | Pix (ref-6a372886) | [Reviewed](transfer-review-fr-390.png) |
| Equipment catalogue · 390 | Pix (ref-09e757b9) | Reviewed |
| Firm offer · 390 | Pix (ref-dc325475) | Reviewed |
| Firm offer (desktop) | Pix (ref-c8b5896f) | [Reviewed at 1440 px](firm-offer-1440.png) |
| Agreement review · 1440 | Pix (ref-8fb6ff5c) | Saved |
| Agreement review (mobile) | Pix (ref-f0db2463) | [Reviewed at 390 px](agreement-review-390.png) |
| Focus, loading, empty, error, success · 1440 | Pix (ref-e7b3f3eb) | [Visually reviewed](interaction-states-1440.png); Pix reported font substitution, but no clipping or overlap. Editable specimens, not published shared instances or a runtime keyboard check. |
| Posted receipt (English, 1440 px) | Pix (ref-27848a5c) | [Reviewed](receipt-en-1440.png); editable nested Auto Layout confirmed |
| Posted receipt (French, 390 px) | Pix (ref-dab098af) | [Reviewed](receipt-fr-390.png); no overflow, clipping, collisions or font substitution reported |
| Arabic receipt (390 px) | Pix (ref-8f97ebb2) | [Native layout only](receipt-ar-390-native-layout.png) |
| Arabic activity and receipt (1440 px) | Pix (ref-c0cf1d0f) | [Native layout only](receipt-ar-1440-native-layout.png) |
| French posted receipt (1440 px) | Pix (ref-6000032a) | [Visually reviewed](receipt-fr-1440.png) |

The desktop firm offer pairs the quote with the expanded instalment amounts. The specimen does not assert due dates; the live app must display the exact due dates from the existing offer. Review is not acceptance.

The mobile agreement specimen is a scrollable reading order: terms, separate print entry, and explicit consent followed by a disabled acceptance button. The specimen does not simulate agreement acceptance or replace the SP-16 print layout.

## Photography and implementation notes

| Crop for application team | Generated master | Treatment |
| --- | --- | --- |
| [Welcome desktop · 16:9](welcome-desktop-16x9.png) | [Original wide](welcome-wide-source.png) | Limestone corridor and palm shadow. Use decorative `alt=""` beside the wholly independent sign-in form; no text overlays the image. |
| [Welcome mobile · 4:5](welcome-mobile-4x5.png) | [Original portrait](welcome-portrait-source.png) | Portrait companion above the form. Same decorative treatment; don’t stretch and don’t prevent sign-in if it fails. |
| [Work Laptop Kit · 4:3](laptop-4x3.png) | [Original still life](laptop-source.png) | Alt EN: “Graphite laptop with power adapter and coiled cable on a wood desk.” FR: “Ordinateur portable gris graphite, adaptateur secteur et câble enroulé sur un bureau en bois.” AR: “حاسوب محمول رمادي داكن مع محوّل طاقة وكابل ملفوف على سطح خشبي”. Keep the product name editable and separate. |

Use responsive optimized derivatives from these masters, preserve intrinsic ratio and reserve space to avoid layout shifts. Saved visual renders show actual images in the sign-in and catalogue frames. [Recorded checks](design-checks.json) verify the generated crop dimensions and eight proposed static contrast pairs, not final application conformance.

## Layout and interaction contract

- Canvas `#181614`, panels `#241F1C` / `#2C2420`, emphasis `#30241D`, body `#F8ECE0`, muted `#D3BFB2`, brass `#F2BE83` on `#211A15` ink, focus `#F5CE9F`, error `#FFA79F`, success `#B8D6AB`. Use a visible `#8D776A` field boundary where fill alone is not distinguishable. Keep status text alongside color. Use Work Sans or the existing fallback stack for Latin and project Noto Sans Arabic for Arabic, with Arabic leading tested independently. Use tabular digits for money and avoid altering customer-entered names or references.
- Use 24 px mobile content gutters, 16–24 px groups, 92–96 px desktop rails at 1440 and touch targets at least 44 px high. Desktop balances and review emphasis can sit beside their details. Mobile follows source order in one column with no page-level horizontal scroll. French headings, notices, and buttons may wrap and grow. Native select icons should use a consistent 2 px stroke on a 20/24 px grid; mirror navigation arrows in RTL, not checks, numbers or universally directional selectors.
- Keep the application language chooser accessible on sign-in and signed-in screens with English, العربية and Français. Set `lang` and `dir` at document root, use logical properties, and isolate canonical signed AED tokens and references (`bdi dir="ltr"`). Let names determine their own direction. Preserve route, entered values, selected account and keyboard position when changing language.
- Use `:focus-visible` with a separate, offset ring. Never use positive `tabindex` or place focus on a spinner. Use one polite status message and static placeholders while loading, a separate empty state, and Retry only for safe reads. On input error preserve values, associate the inline message with the field, and focus first invalid input. During confirmation prevent duplicate activation. After a successful posted transfer focus the receipt heading; acquire a posted reference from the server. Reconcile unknown write outcomes before allowing a new attempt. Do not rely on the Pix prototype to simulate financial actions.
- Transfer flow is form → review → posted receipt. Murabaha is catalogue → draft estimate → existing application/possession lifecycle → firm offer → agreement review → explicit acceptance. Preserve fees, upfront amount, fixed profit, total, and full schedule. No early debit or implied acceptance. SP-16 retains ownership of the printable agreement. Prefer a restrained 120–180 ms opacity transition, no balance count-up or automatic motion. Under `prefers-reduced-motion: reduce` switch states instantly and keep loading placeholders static.

## Open checks and QA handoff

Native Pix layout reads confirmed editable Unicode text using project Noto Sans Arabic, right-aligned Arabic labels (centered print label), artboard bounds, and separate editable AED amount, fee, and reference layers at 390 and 1440 px. The receipts share Canvas and Primary action fill variables. The updated Designer brief accepts editable grouped component specimens, these shared variables, and pinned reuse references. No linked instance placement is claimed. See the [localized coverage and verification](localization-coverage.md) and the [earlier localization addendum](localization-review.md).

Pix raster previews substitute fonts and visibly break Arabic joining and order. Prior standalone HTML export had authentication and text-direction limitations; neither standalone export nor browser sign-in was part of this Designer run. Implementation QA must verify Arabic joining, mixed-direction AED and references, French wrapping, keyboard focus, contrast, and fit in the Go/SQLite application at 390 and 1440 px. Record the tested commit, before/after captures, default and exact Center-origin framing policy, and a real posted synthetic receipt. No application QA, commit, or push ran in this design stage.
