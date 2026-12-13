# SP-36 — Early-settlement estimate

## Editable Pix references

Saved on **Agreement and Activity** in the existing SilkPay Personal master. The schedule’s estimate link opens the desktop partial estimate and Back returns to the schedule. The mobile frames are alternate state specimens, not a flow that changes viewport or settlement state.

- Schedule entry · 1440 × 900 (ref-20301ae8)
- Partial estimate · 1440 × 900 (ref-e625a59c)
- No payments recorded · 390 × 844 (ref-23973ce8)
- Fully settled · 390 × 844 (ref-f4ca2a3a)

## Behavior and data

- Add a secondary link next to the selected agreement summary, without replacing SP-26 schedule details, agreement selector, or **Open saved agreement**. Encode the selected accepted reference in the destination and keep a direct route safe to reload. Back restores the same reference, scroll and link focus; focus the estimate heading on entry. Nothing initiates payment, modifies settlements, or changes the printable agreement. The schedule in Pix is an abbreviated entry specimen.
- Read the authenticated `GET /api/murabaha/agreements/{reference}` for that reference. Use the immutable accepted agreement and version, `earlySettlementEstimate` data (confirm the response envelope in the handler), `previouslySettledFils` and `outstandingFils`; cross-check against the response settlement summary. Use the agreed server calculation date/time; if not in the existing contract, add server-dated estimate metadata rather than presenting the browser clock or acceptance date as calculation time. Display in Asia/Dubai via the shared formatter. Use catalogue money formatting on integer fils; no client-side recalculation, fee or rebate.
- [SP-35 API evidence](/work/SP-35/qa-api.json), tested commit `22fb2066090842c161f6f937ee78b9a028fc81f0`: no payments AED 0.00 paid / AED 4,400.01 outstanding; second instalment settled AED 1,100.00 / AED 3,300.01; fully settled AED 4,400.01 / AED 0.00. Match states to server records and instalment counts. The design reference and calculation date are illustrative, not API record values. Zero is valid only after a successful reconciled response. Keep fully settled distinct from an unavailable estimate.
- While loading, keep the heading and Back visible, announce the status and hide figures. On network or inconsistent response show a general unavailable message and Retry for the same reference; ignore stale responses after switching agreement or signing out. On missing/foreign reference show the same unavailable state with Back; do not leak ownership or echo protected fields. Clear protected data on session expiry. For no accepted agreement, retain the schedule empty state and omit the estimate link.
- Desktop starts at 96 px shell inset with an 880 px estimate column; mobile uses a 24 px inset, 44 px minimum controls, and a single column. Allow the title, labels, disclosure and long French translations to wrap and grow. In Arabic use logical insets, mirror directional arrows, preserve DOM/focus order, isolate complete currency values and canonical references, and keep the product name as stored. The status always has text; never distinguish states by color alone. No illustration is needed for this data view.

## Shared catalogue copy

Reuse existing shared entries where equivalent; add missing entries in English, Arabic and French. Interpolate quantities and dates through locale-aware messages, not concatenated label fragments. These Arabic and French strings are implementation references, not rendered Pix variants.

| English | Arabic | French |
| --- | --- | --- |
| View early-settlement estimate | عرض تقدير السداد المبكر | Voir l’estimation de remboursement anticipé |
| Early-settlement estimate | تقدير السداد المبكر | Estimation de remboursement anticipé |
| Back to payment schedule | العودة إلى جدول الأقساط | Retour à l’échéancier |
| Synthetic estimate | تقدير تجريبي | Estimation de démonstration |
| Accepted agreement | الاتفاقية المقبولة | Contrat accepté |
| Agreement reference | مرجع الاتفاقية | Référence du contrat |
| Offer version | نسخة العرض | Version de l’offre |
| Outstanding balance | الرصيد المتبقي | Solde restant |
| Paid amount | المبلغ المسدّد | Montant réglé |
| Calculation date | تاريخ الاحتساب | Date de calcul |
| No payments recorded | لم تُسجّل أي دفعات | Aucun paiement enregistré |
| Partially settled | مسدّد جزئيًا | Partiellement réglé |
| All instalments settled | سُدّدت جميع الأقساط | Toutes les échéances sont réglées |
| Loading estimate… | جارٍ تحميل التقدير… | Chargement de l’estimation… |
| Estimate unavailable | التقدير غير متاح | Estimation indisponible |
| Retry | إعادة المحاولة | Réessayer |
| For information only. This synthetic estimate does not initiate a payment and does not include a fee or rebate. | للمعلومات فقط. هذا تقدير تجريبي لا يبدأ عملية دفع ولا يتضمن رسومًا أو خصمًا. | À titre informatif uniquement. Cette estimation de démonstration ne déclenche aucun paiement et n’inclut ni frais ni remise. |

## Verification and QA handoff

Inspected all four saved English Pix renders; there was no reported clipping, overflow, collision or control misalignment. Pix reported font substitution, but all English text was visible. The desktop layout reads confirmed editable nested groups and both saved prototype targets. Rendered totals were matched to the prior API evidence above. No SP-36 application code, browser runtime, locale rendering or live financial operations were tested in this design stage.

QA owns the live walkthrough: on the tested Go/SQLite build, sign in with a synthetic fixture, open Financing payments, choose the accepted agreement, open the estimate from the schedule, verify reference, version, paid/outstanding totals and server date against the API, then return and confirm selection and focus. Cover unpaid, partial and fully settled on mobile and desktop, locale switching in English/Arabic/French, error/retry, authorization, and read-only behavior. Verify exact and default `frame-ancestors` behavior and record the tested commit. Distinguish a direct Desktop rehearsal from a post-submission Center iframe run.
