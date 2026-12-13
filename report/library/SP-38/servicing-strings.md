# SP-38 · Servicing interface strings

Reuse matching keys in the SP-30 catalogue. New labels or validation copy below are design copy. Keep dynamic references, status keys and placeholders invariant across locales.

| English | العربية | Français |
| --- | --- | --- |
| Financing help | مساعدة التمويل | Aide au financement |
| Back to agreement | العودة إلى الاتفاقية | Retour au contrat |
| Back to financing payments | العودة إلى دفعات التمويل | Retour aux paiements de financement |
| Version {version} | الإصدار {version} | Version {version} |
| New request | طلب جديد | Nouvelle demande |
| Demo requests receive an immediate synthetic reply. Do not enter personal information. | تتلقى الطلبات التجريبية ردًا محاكى فوريًا. لا تدخل معلومات شخصية. | Les demandes de démonstration reçoivent une réponse simulée immédiate. Ne saisissez aucune donnée personnelle. |
| Help topic | موضوع المساعدة | Sujet de la demande |
| Choose a topic | اختر موضوعًا | Choisir un sujet |
| Financing statement | كشف التمويل | Relevé de financement |
| Payment schedule | جدول الدفعات | Échéancier |
| Accepted agreement | الاتفاقية المقبولة | Contrat accepté |
| Choose a topic before sending. | اختر موضوعًا قبل إرسال الطلب. | Choisissez un sujet avant d’envoyer la demande. |
| Send request | إرسال الطلب | Envoyer la demande |
| Sending request… | جارٍ إرسال الطلب… | Envoi de la demande… |
| Request saved. A synthetic reply is in your history. | تم حفظ الطلب. الرد المحاكى متاح في السجل. | Demande enregistrée. Une réponse simulée figure dans votre historique. |
| Request could not be sent. Check the agreement and try again. | تعذّر إرسال الطلب. تحقق من الاتفاقية وحاول مرة أخرى. | Impossible d’envoyer la demande. Vérifiez le contrat et réessayez. |
| Could not confirm the request. Retry the same submission. | تعذّر تأكيد الطلب. أعد محاولة إرسال الطلب نفسه. | Impossible de confirmer la demande. Réessayez le même envoi. |
| Retry | إعادة المحاولة | Réessayer |
| Request history | سجل الطلبات | Historique des demandes |
| Loading request history… | جارٍ تحميل سجل الطلبات… | Chargement de l’historique des demandes… |
| Could not load request history. | تعذّر تحميل سجل الطلبات. | Impossible de charger l’historique des demandes. |
| No servicing requests yet. | لا توجد طلبات مساعدة بعد. | Aucune demande d’assistance pour le moment. |
| Submitted | تم الإرسال | Envoyée |
| Replied | تم الرد | Réponse envoyée |
| {date} UAE time | {date} بتوقيت الإمارات | {date}, heure des Émirats |
| Synthetic reply | رد محاكى | Réponse simulée |
| Make a new request | تقديم طلب جديد | Faire une nouvelle demande |
| Your session ended. Sign in again. | انتهت جلستك. سجّل الدخول مجددًا. | Votre session a expiré. Reconnectez-vous. |
| This agreement is unavailable. | هذه الاتفاقية غير متاحة. | Ce contrat n’est pas disponible. |

## Synthetic reply bodies

| Topic key | English | العربية | Français |
| --- | --- | --- | --- |
| `statement` | Open Financing payments for this agreement to review the recorded and outstanding installments. | افتح دفعات التمويل لهذه الاتفاقية للاطلاع على الأقساط المسجلة والمتبقية. | Ouvrez les paiements de financement de ce contrat pour consulter les échéances enregistrées et restant dues. |
| `schedule` | The saved installment schedule shows the agreed amounts and UAE due dates. This request does not change them. | يعرض جدول الأقساط المحفوظ المبالغ المتفق عليها وتواريخ الاستحقاق في الإمارات. لا يغيّرها هذا الطلب. | L’échéancier enregistré indique les montants convenus et les dates d’échéance aux Émirats. Cette demande ne les modifie pas. |
| `agreement` | Open Printable agreement to review the exact offer version you accepted. This request does not amend it. | افتح الاتفاقية القابلة للطباعة لمراجعة نسخة العرض التي قبلتها. لا يعدّلها هذا الطلب. | Ouvrez le contrat imprimable pour consulter la version exacte de l’offre acceptée. Cette demande ne la modifie pas. |

Use the current locale and `Asia/Dubai` for date presentation. Keep the stored timestamp, agreement reference and request reference unchanged; isolate identifiers and UTC offsets in RTL. Text alternatives for status and validation are required even when color is also present.
