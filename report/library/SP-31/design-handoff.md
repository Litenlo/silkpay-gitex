# SP-31 — Arabic RTL design handoff

Eight editable frames in the existing SP-02 SilkPay Personal master. The new frames extend the recovered Arabic Accounts and Transfer validation designs. They use the existing Ink & Mint system and plain Unicode text with the installed Noto Sans Arabic project font. No new illustration is needed for these transactional views; the catalog retains its existing product artwork. References and values in these design specimens are synthetic examples, not API or ledger evidence.

## Pinned Pix revisions

| Design | Chromium evidence |
| --- | --- |
| Accounts · 1440 (ref-3c7b42a8) | [Recovered export](pix-arabic-html-1440.png) |
| Transfer validation · 390 (ref-f102d0d4) | [Recovered export](pix-arabic-html-390.png) |
| Activity and receipt · 1440 (ref-e8900d38) | [PNG](design-activity-1440.png) |
| Posted receipt · 390 (ref-7341036b) | [PNG](design-receipt-390.png) |
| Notifications · 390 (ref-86c6e640) | [PNG](design-notifications-390.png) |
| Murabaha offer · 1440 (ref-698b930c) | [PNG](design-offer-1440.png) |
| Instalment schedule · 390 (ref-dd269ff2) | [PNG](design-instalments-390.png) |
| Agreement print language specimen · A4 (ref-9b837f0c) | [PNG](design-agreement-a4.png) |

## Responsive and interaction rules

- Use `lang="ar-AE" dir="rtl"` at the root before rendering. Keep the English/Arabic switch keyboard-accessible and in the same logical position. Switch in place without changing the active record, form, filters, validation, review, or notification read state. Keep focus on the switch or its logical counterpart. Preserve the existing sign-in and dashboard shell from SP-30.
- At 1440 px, place the primary browsing/quote column at inline start (right) and its detail/consent column to the left. At 390 px use 24 px outer gutters and a single column. The desktop activity list leads; on mobile open the selected receipt as a focused detail view and return focus to the originating transaction. Keep action targets at least 44 CSS px high. Collapse offer terms below the quotation, with the review CTA full-width. Agreement archive lists become stacked labels and values; the document print layout is independent of the screen width.
- Implement with logical CSS and natural DOM order. Tab through language and section navigation, then through filters or actionable rows, then details and actions. Do not use positive `tabindex`. Mirror directional chevrons only. Error text is inline and independent of the focus ring. Describe and announce the first invalid field, move focus to it and retain the entered value. `١٢٥٫٥٠١` is invalid; `١٢٥٫٥٠` is valid. Do not silently round.
- Keep the currency, sign, digits and separators as one LTR token, e.g. `−AED 125.50`. Do the same for canonical IDs, emails and references using `<bdi dir="ltr">`; use `<bdi dir="auto">` for customer-authored labels. Do not store direction marks in copied identifiers. Localize timestamp display to Dubai and preserve calendar-only due dates. Avoid building Arabic messages from English fragments.

## Branch copy and placement

These companion states use the same layouts rather than separate artboards. Loading and failures occupy the relevant result region; do not replace them with empty copy. Use `إعادة المحاولة` only on a safe retry. If a write has an uncertain result, check its status before enabling another submission. Translate accessible labels and announcements as well as visible text.

| Surface | Arabic copy and treatment |
| --- | --- |
| Accounts and activity | `الرصيد المتاح` · `كشف الحساب` · `لا يوجد نشاط حتى الآن` for an unfiltered empty list; `لا توجد عمليات تطابق الفلاتر` for filtered empty; `تعذّر تحميل العمليات` for a failure. Keep signed movement, outgoing/incoming, and own-account transfer distinct. Apply the same rules to statement and insights dates, controls and explanations. |
| Transfers and recipients | `المستلمون المحفوظون` · `إضافة مستلم` · `تعديل الاسم` · `أرشفة المستلم` · `لا يوجد مستلمون محفوظون`. For a directory-only entry show `التحويل إلى هذا المستلم غير متاح` and no confirm action. `أدخل مبلغًا بمنزلتين عشريتين كحد أقصى.` beside Amount; `الرصيد المتاح غير كافٍ.` at the amount or review summary. Keep explicit `مراجعة التحويل` then `تأكيد التحويل`. Only posted transfers show `تم التحويل بنجاح` and `عرض إيصال التحويل`; unavailable receipt uses `تعذّر عرض الإيصال` without a print button. |
| Financing | `طلب تمويل` · `قيد المراجعة` · `العرض جاهز` · `انتهت صلاحية العرض` · `تعذّر تحميل العرض` · `لا توجد عروض تمويل حاليًا`. Keep cost, fixed profit (`الربح الثابت`), fees, upfront amount, and sale total separate. Replace acceptance with refresh/review for expired or changed offers; never treat viewing or accepting the agreement as a payment confirmation. Arabic product and legal terminology still need the review listed in the requirements. |
| Agreement archive and instalments | `الاتفاقيات المحفوظة` · `عرض الاتفاقية المحفوظة` · `لا توجد اتفاقيات محفوظة` · `تعذّر تحميل الاتفاقية`. Keep the accepted version immutable. Label `لم يُدفع بعد` / `تم السداد` in text, not color alone; distinguish `تم سداد جميع الأقساط` from `لا توجد أقساط مجدولة` and `تعذّر تحميل جدول الأقساط`. Keep the schedule chronological and show settlement references only when posted. |
| Notifications | `الإشعارات` · `تم إرسال تحويل` / `تم استلام تحويل` · `غير مقروء` / `مقروء` · `لا توجد إشعارات` · `تعذّر تحميل الإشعارات`. Render amount, time and direction from the event. Use locale plural rules for the unread count. Keep explicit read action separate from navigating to the receipt. |

## Print and QA handoff

- SP-13 is the activity and posted receipt baseline. Receipt print shows the authorized posted record with parties, time, exact amount, fees, reference and demo notice; hide all controls in print. The A4 specimen is language/layout guidance for SP-16's existing print view, not a replacement agreement. Render the full authorized snapshot, including all schedule rows and the immutable version. Use a repeating table header where supported, avoid clipping/splitting atomic tokens, and keep headings with content. Return focus after print. Do not open print for an unavailable record.
- Chrome loaded the pinned native HTML exports of the six new frames at their exact CSS sizes and DPR 1. Live Arabic text used the embedded project font; no horizontal or bottom range overflow remained on the checked text boxes. See [check data](design-render-checks.json). The recovered 390/1440 evidence is in [Pix recovery](pix-recovery.md). The hosted Pix server review PNG still disconnects or reorders glyphs. Chrome exports show joined text; their SVG wrapper does not set document RTL, so neutral punctuation in some prose is not authoritative. Use the running application's RTL document for final bidi, copy/paste and assistive-technology checks. These are visual specimens, not an end-to-end prototype test.
- Live application checks, native print/pagination, keyboard traversal, persistence and CSP were not run in this designer stage. QA owns the Desktop English-to-Arabic walkthrough and should finish on a durable Arabic receipt or other approved posted result. Verify the default deny and exact Center-origin policies recorded in [requirements](requirements.md) and [acceptance scenarios](acceptance-scenarios.md) against the tested build, using synthetic data only.
