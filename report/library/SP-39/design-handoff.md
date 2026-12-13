# SP-39 — Equipment financing comparison design handoff

The three editable frames are in the **Financing** page of the SP-02 SilkPay Personal master. This is a design package, not a live prototype or an implementation. The design keeps the catalogue’s generated equipment art at item entry; comparison is text-first and does not need a second illustration.

| Pinned Pix revision | Visual evidence | Status |
| --- | --- | --- |
| English desktop · 1440 (ref-b91f5cba) | [Saved Pix render](compare-en-1440.png) | Reviewed: aligned rows, ordered schedule and separate Save draft action. |
| French mobile · 390 (ref-0955c2cc) | [Corrected Pix render](compare-fr-390.png) | Reviewed: stacked plans, wrapped title and notice, two-decimal values. Pix uses ordinary nonbreaking spaces in the specimen because its fallback shows a missing glyph for the narrow no-break space; the app should use locale formatting. |
| Arabic RTL mobile · 390 (ref-00645a49) | [Chrome render of pinned export](compare-ar-390-verified.png) | Reviewed: joined Arabic text, Arabic-Indic term counts, intact LTR AED values, and the full Save draft label. |

## Layout and interaction

- Place **Compare plans** on the chosen catalogue item. Show the canonical item name once and the demo-estimate disclosure before the matrix. Only show plans for that exact item ID, ordered by term, then stable ID. Use current Go/SQLite terms; never use a Pix fixture as a live plan or treat estimate selection as acceptance.
- At desktop widths, use real row and column headers for the parallel matrix. At 390 CSS px, stack the plans with repeated labels and let titles and help wrap, retaining the same order and values. Use one vertical page scroll; each currency token stays together. In RTL the row labels lead on the right and amounts trail, with the shortest plan first in reading order. The Arabic assumption is `dir="rtl"` with separate `<bdi dir="ltr">` AED tokens, item identifiers and references. In French use locale grouping/decimal comma (e.g. `4 400,00 AED`).
- Begin with no selection unless restoring a known reviewed selection; the frames depict a later selected state. Use a labelled native radio group with visible keyboard focus and plan-count labels. Arrow keys change the selected plan; Tab reaches the separate save control. Selection, inspecting schedules, leaving and locale switching must not write. Keep the selected plan and focus on locale change. Show the selected state with text and checked status, not only tint. Restore item entry focus on Back.
- Keep acquisition cost, fixed markup, fees, upfront amount, total and instalment amounts visible in both columns. Zero is explicit. Group only adjacent identical instalments and preserve each position; for long schedules make all rows reachable via a keyboard-operable disclosure. No due dates or claims of firm approval. The analyst’s **synthetic estimate specimen** is AED 4,000.00 + AED 400.00 markup, zero fees/upfront, total AED 4,400.00. Four: AED 1,100.00 each; six: AED 733.34 each for positions 1–2 and AED 733.33 each for 3–6. Do not calculate the plan in the browser; format server-returned integer fils only.
- Give save its own CTA naming the selected term. On save pending, guard against double activation. On success open the persisted draft, focus its heading and present the returned reference and saved estimate; nothing was applied for, accepted, or debited. On a conflict clear the old selection, keep the item, replace the estimate with refreshed terms, focus the notice, and require new selection and explicit save. On unknown save outcome, reconcile the owner’s drafts before permitting another write. See [requirements](requirements.md) for the proposed additive contract.

## Companion states and wording

Reuse the same item header and notice region. No save in loading, no-plans, failed-read or expired-session states. One plan shows a labelled estimate card and explicit Save draft, with no comparison language. Retry retains the item; session expiry prompts sign-in and never replays a write.

| State | English | French | Arabic |
| --- | --- | --- | --- |
| Loading | Loading available plans… | Chargement des plans disponibles… | جارٍ تحميل الخطط المتاحة… |
| Empty | No financing plans are available for this item. | Aucun plan de financement n’est disponible pour cet équipement. | لا تتوفر خطط تمويل لهذا الجهاز |
| One plan | One plan is available for this item. | Un seul plan est disponible pour cet équipement. | تتوفر خطة واحدة لهذا الجهاز |
| Read failure | Plans couldn’t be loaded. Try again. | Impossible de charger les plans. Réessayer. | تعذّر تحميل الخطط. أعد المحاولة |
| Session expired | Sign in again to view plans. | Reconnectez-vous pour voir les plans. | سجّل الدخول مجددًا لعرض الخطط |
| Terms changed | Terms have changed. Review the refreshed plans before saving. | Les conditions ont changé. Vérifiez les plans mis à jour avant d’enregistrer un brouillon. | تغيّرت الشروط. راجع الخطط المحدّثة قبل حفظ المسودة |
| Save pending | Saving draft… | Enregistrement du brouillon… | جارٍ حفظ المسودة… |
| Save uncertain | We couldn’t confirm the save. Check your drafts before trying again. | L’enregistrement n’a pas pu être confirmé. Consultez vos brouillons avant de réessayer. | تعذّر تأكيد الحفظ. تحقّق من مسوداتك قبل إعادة المحاولة |
| Saved | Draft saved. No application was submitted. | Brouillon enregistré. Aucune demande n’a été envoyée. | تم حفظ المسودة دون إرسال طلب |

## Design verification

The English desktop and corrected French mobile native Pix renders were visually reviewed. The saved Chrome screenshot of the exact recovered 390 px Arabic revision was inspected: the title and schedule labels are joined, the plan cards follow the expected visual order, and the separate AED values and full Save draft label fit. The pinned Pix layout confirms editable text and project-font metadata on the inspected layers. The [recovery record](pix-recovery.md) documents Noto Sans Arabic on all 15 Arabic layers, Chrome font loading, and no horizontal overflow in the native export. The earlier hosted Pix raster is not evidence for this revision. Both displayed synthetic schedules reconcile to 440,000 fils.

No live application, same-item eligibility, keyboard, persistence, framing or Center walkthrough test ran in this design stage. [QA acceptance scenarios](acceptance-scenarios.md) cover those checks on the tested local Go/SQLite build, including the exact preview-origin allowlist and QA-owned Desktop walkthrough.
