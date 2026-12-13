// The site uses the English string as the key. Original project records stay verbatim.
const requested = new URLSearchParams(location.search).get('lang');
export const lang = ['ar', 'fr'].includes(requested) ? requested : 'en';
export const rtl = lang === 'ar';
export const bankURL = '/bank/?lang=' + lang;
const dictionary = new Map();
const add = (rows) => {
  for (const line of rows.trim().split('\n')) {
    const [en, fr, ar] = line.split('|');
    if (!en || !fr || !ar) throw Error('Incomplete translation: ' + en);
    dictionary.set(en, { fr, ar });
  }
};
export const t = (key) => dictionary.get(key)?.[lang] ?? key;
export const number = (n) => new Intl.NumberFormat(lang === 'ar' ? 'ar-AE' : lang).format(n);
export const timeLabel = (ms) => {
  const h = Math.floor(ms / 3600000);
  const m = String(Math.floor(ms / 60000) % 60).padStart(2, '0');
  return lang === 'fr' ? h + ' h ' + m + ' min' : rtl ? h + ' س ' + m + ' د' : h + 'h ' + m + 'm';
};

add(`
Overview|Aperçu|نظرة عامة
Build replay|Déroulement|مراحل الإنجاز
AI team|Équipe IA|فريق الذكاء الاصطناعي
The app|Application|التطبيق
Results|Résultats|النتائج
Source code|Code source|الكود المصدري
Artifacts|Livrables|المخرجات
Report|Rapport|التقرير
Menu|Menu|القائمة
Site language|Langue du site|لغة الموقع
Project report|Rapport du projet|تقرير المشروع
Six AI agents.|Six agents IA.|ستة وكلاء ذكاء اصطناعي.
One banking app.|Une appli bancaire.|تطبيق مصرفي واحد.
Meet SilkPay, an Islamic banking prototype built from scratch by CodeGryphon agents for the UAE.|Découvrez SilkPay, un prototype de banque islamique conçu de A à Z par les agents de CodeGryphon pour les Émirats arabes unis.|اكتشف سيلك باي، نموذجاً أولياً لتطبيق مصرفي إسلامي أنشأه وكلاء CodeGryphon من الصفر لدولة الإمارات.
Watch presentation|Voir la présentation|شاهد العرض
Try SilkPay|Essayer SilkPay|جرّب سيلك باي
AI agents|Agents IA|وكلاء الذكاء الاصطناعي
Tasks completed|Tâches terminées|المهام المنجزة
Stage time|Durée des étapes|زمن المراحل
Glyphs used|Glyphes utilisés|الغليفات المستخدمة
Languages|Langues|اللغات
Build totals|Chiffres clés|حصيلة المشروع
01 / Build replay|01 / Déroulement|01 / مراحل الإنجاز
How SilkPay came together|Comment SilkPay a pris forme|كيف تطوّر سيلك باي
Replay 41 tasks from Gryphon Center. The clock skips breaks and counts parallel stages once. Open a card to read the brief and see each handoff.|Revivez 41 tâches dans Gryphon Center. Le compteur exclut les pauses et ne compte les étapes simultanées qu’une fois. Ouvrez une fiche pour consulter le cahier des charges et les livrables.|استعرض 41 مهمة من Gryphon Center. يتخطى العداد فترات التوقف ويحسب المراحل المتزامنة مرة واحدة. افتح أي بطاقة للاطلاع على وصف المهمة ونتائج كل مرحلة.
All 41 tasks|Les 41 tâches|كل المهام الـ41
Board|Tableau|اللوحة
Timeline|Chronologie|الخط الزمني
Even pacing|Rythme régulier|وتيرة منتظمة
Reset replay|Revenir au début|العودة إلى البداية
Play build replay|Lancer la relecture|تشغيل مراحل الإنجاز
Pause build replay|Mettre en pause|إيقاف مؤقت
Build position|Position dans le projet|الموضع في المشروع
Replay duration|Durée de lecture|مدة العرض
2 min|2 min|دقيقتان
1 min|1 min|دقيقة
30 sec|30 s|30 ثانية
complete|terminées|مكتملة
Backlog|En attente|المهام المنتظرة
Analysis|Analyse|التحليل
Pix design|Conception Pix|التصميم في Pix
Development|Développement|التطوير
QA|Tests|الاختبار
Done|Terminé|المنجزة
Completed|Terminée|مكتملة
Assigned|Attribuée|مسندة
Rework|À revoir|تحتاج إلى مراجعة
Queued|En file|في قائمة الانتظار
more|autres|أخرى
Submitted|Livré|تم التسليم
Released|Libérée|أُلغي الإسناد
Returned for rework|Renvoyée pour correction|أُعيدت للتعديل
Excluded|Hors décompte|غير محسوبة
< 1 min|< 1 min|أقل من دقيقة
Search tasks|Rechercher une tâche|بحث في المهام
Search by number or title…|Numéro ou intitulé…|رقم المهمة أو عنوانها…
No matching tasks.|Aucune tâche trouvée.|لا توجد مهام مطابقة.
Home before the redesign|Accueil avant la refonte|الرئيسية قبل إعادة التصميم
Final build|Version finale|الإصدار النهائي
After the redesign|Après la refonte|بعد إعادة التصميم
Tested exhibition build|Version testée au salon|نسخة المعرض المختبرة
An operator verified the recorded evidence and submitted the final result alongside the agents’ work.|Un opérateur a vérifié les preuves et transmis le résultat final avec les livrables des agents.|تحقق المشغّل من الأدلة وسلّم النتيجة النهائية مع عمل الوكلاء.
Assignment history|Historique des étapes|سجل الإسناد
Prerequisites|Prérequis|المتطلبات السابقة
← All tasks|← Toutes les tâches|كل المهام ←
Original brief|Cahier des charges original|الوصف الأصلي
02 / AI team|02 / Équipe IA|02 / فريق الذكاء الاصطناعي
Six agents, four roles|Six agents, quatre rôles|ستة وكلاء وأربعة أدوار
Every three minutes, each agent checked Center for work it could start. The next agent received the previous stage’s files alongside the task.|Toutes les trois minutes, chaque agent cherchait dans Center une tâche disponible. L’agent suivant recevait la tâche et les fichiers de l’étape précédente.|كل ثلاث دقائق، كان كل وكيل يبحث في Center عن مهمة متاحة. وتصل ملفات المرحلة السابقة مع المهمة إلى الوكيل التالي.
Business analyst|Analyste métier|محلل الأعمال
Pix designer|Designer Pix|مصمم Pix
Developer 1|Développeur 1|المطور الأول
Developer 2|Développeur 2|المطور الثاني
QA engineer 1|Testeur 1|مهندس الاختبار الأول
QA engineer 2|Testeur 2|مهندس الاختبار الثاني
tasks|tâches|مهمة
stage time|par étapes|للمراحل
Mapped customer journeys, pricing rules and acceptance criteria for AED accounts and financing.|A défini les parcours, les règles tarifaires et les critères de validation des comptes et financements en AED.|حدّد مسارات العملاء وقواعد التسعير ومعايير القبول للحسابات والتمويل بالدرهم.
Built a shared Pix file with editable screens, imagery, print layouts and right-to-left variations.|A réuni les écrans modifiables, les images, les pages à imprimer et les variantes de droite à gauche dans Pix.|جمع في ملف Pix واحد الشاشات القابلة للتحرير والصور وصفحات الطباعة والنسخ العربية.
Built customer journeys in the browser, including statements, transfers and the final visual redesign.|A développé les relevés, les virements et la refonte graphique de l’application web.|طوّر مسارات الويب، بما فيها كشوف الحساب والتحويلات والتصميم النهائي.
Worked on the Go APIs, SQLite transactions, French localization and plan comparison.|A travaillé sur les API Go, les transactions SQLite, la traduction française et la comparaison des offres.|طوّر واجهات Go ومعاملات SQLite والنسخة الفرنسية ومقارنة الخطط.
Checked builds against the acceptance criteria and prepared interactive walkthroughs.|A vérifié les versions selon les critères d’acceptation et préparé les démonstrations interactives.|طابق الإصدارات مع معايير القبول وأعدّ العروض التفاعلية.
Tested journeys on desktop and mobile, verified the redesign and rehearsed the multilingual release.|A testé les parcours sur ordinateur et mobile, vérifié la refonte et répété la présentation multilingue.|اختبر المسارات على الحاسوب والهاتف وراجع التصميم الجديد وجرّب العرض متعدد اللغات.
03 / The app|03 / Application|03 / التطبيق
Inside SilkPay|Découvrir SilkPay|داخل سيلك باي
Follow Amina from her first transfer to a murabaha agreement. Try the same flows yourself with a private set of fictional accounts in UAE dirhams.|Suivez Amina de son premier virement à son contrat de mourabaha. Essayez ces parcours avec vos propres comptes fictifs en dirhams.|رافق أمينة من أول تحويل إلى عقد المرابحة. جرّب الخطوات بنفسك من حسابات تجريبية خاصة بك بالدرهم الإماراتي.
Screens|Écrans|الشاشات
Accounts|Comptes|الحسابات
Transfers · العربية|Virements · العربية|التحويلات · العربية
Equipment|Équipement|المعدات
Agreement · Français|Contrat · Français|الاتفاقية · الفرنسية
See the available balance, then move money or open a statement. The redesigned home puts common actions next to the current account.|Consultez le solde, effectuez un virement ou ouvrez un relevé depuis l’accueil, à côté du compte courant.|تحقق من الرصيد المتاح ثم حوّل الأموال أو افتح كشفاً. تظهر الإجراءات الشائعة بجوار الحساب الجاري.
The receipt uses right-to-left Arabic text while keeping the AED amount and reference legible.|Le reçu en arabe se lit de droite à gauche, avec le montant en AED et la référence bien distincts.|يعرض الإيصال النص العربي من اليمين إلى اليسار مع إبقاء المبلغ بالدرهم والرقم المرجعي واضحين.
Compare the markup, upfront cost and instalments for the same laptop before saving a plan.|Comparez la marge, l’apport et les échéances pour le même ordinateur avant d’enregistrer un plan.|قارن هامش الربح والدفعة المقدمة والأقساط للحاسوب نفسه قبل حفظ الخطة.
The agreement records the offer Amina accepted, its fixed total and the payment schedule.|Le contrat reprend l’offre acceptée par Amina, le prix fixe et l’échéancier.|يوثّق العقد العرض الذي قبلته أمينة والسعر الإجمالي الثابت وجدول الأقساط.
View task|Voir la tâche|عرض المهمة
1-minute highlights|Résumé en une minute|ملخص في دقيقة
04 / Results|04 / Résultats|04 / النتائج
What the numbers mean|Comprendre les chiffres|ماذا تعني الأرقام؟
of recorded stages|d’étapes enregistrées|من المراحل المسجلة
We count the time between assignment and a submission or return for rework. Overlaps count once. Breaks and 67 attempts released without a result are excluded.|Nous comptons le temps entre l’attribution et la remise ou le retour pour correction. Les chevauchements ne comptent qu’une fois. Les pauses et les 67 tentatives sans résultat sont exclues.|نحسب الوقت من الإسناد حتى التسليم أو الإعادة للتعديل، مع احتساب التداخل مرة واحدة واستبعاد فترات التوقف و67 محاولة انتهت دون نتيجة.
Across individual agents the same stages total|Pour l’ensemble des agents, ces étapes cumulent|عند جمع مدد المراحل لكل وكيل يصبح الإجمالي
. These records measure handoffs and can include waiting within a stage.|. Les durées peuvent inclure des attentes pendant une étape.|. وقد تشمل المدة بعض الانتظار داخل المرحلة.
{count} glyphs|{count} glyphes|{count} غليف
Estimated value of usage across the six chats at the Pro rate of USD {price} per {count} glyphs on December 13, 2026. Actual charges depend on the packages purchased.|Estimation de la consommation des six conversations au tarif Pro du 13 décembre 2026, soit {price} $ US pour {count} glyphes. Le montant facturé dépend des forfaits achetés.|تقدير لقيمة استهلاك المحادثات الست وفق سعر باقة Pro في 13 ديسمبر 2026، وهو {price} دولارًا أمريكيًا لكل {count} غليف. تعتمد التكلفة الفعلية على الباقات المشتراة.
9 returns for rework|9 retours pour correction|9 مرات للإعادة للتعديل
Some tasks went back for another pass. A human operator also helped recover the stand, checked the final build and submitted the last QA result.|Des tâches ont nécessité des corrections. Un opérateur a aussi relancé le stand, vérifié la version finale et transmis le dernier rapport de test.|أُعيدت بعض المهام للمراجعة. وساعد مشغّل بشري في استعادة عمل المنصة وفحص الإصدار النهائي وتسليم نتيجة الاختبار الأخيرة.
Final QA checks|Tests finaux|الاختبارات النهائية
View release task ↗|Voir la tâche de livraison ↗|عرض مهمة الإصدار ↗
Complete TV finale in English, Arabic and French|Présentation TV en anglais, arabe et français|العرض التلفزيوني الكامل بالإنجليزية والعربية والفرنسية
Localized comparison cards at 390 px and matrix at 1440 px|Comparaison traduite sur 390 et 1440 px|بطاقات المقارنة المترجمة بعرض 390 و1440 بكسل
Servicing validation, focus, reload and durable saved history|Validation des demandes, focus et historique après rechargement|التحقق من الطلبات والتركيز وسجل الطلبات بعد إعادة التحميل
Early-settlement estimate uses accepted agreement data and leaves the ledger unchanged|Estimation du remboursement anticipé sans modification du grand livre|تقدير السداد المبكر من العقد المقبول دون تغيير السجل
Original QA Desktop Chromium walkthrough|Parcours Chromium testé dans Desktop|مسار الاختبار الأصلي على Chromium
Run it yourself.|Lancez l’application.|شغّله بنفسك.
Explore the source|Explorer le code|استعرض الكود
GITEX GLOBAL 2026 · SilkPay uses fictional data only.|GITEX GLOBAL 2026 · SilkPay utilise uniquement des données fictives.|GITEX GLOBAL 2026 · يستخدم سيلك باي بيانات وهمية فقط.
Back to top ↑|Haut de page ↑|العودة إلى الأعلى ↑
`);

add(`
Close|Fermer|إغلاق
SilkPay concept card with an eight-point star pattern over folds of purple silk|Carte SilkPay ornée d’une étoile à huit branches sur de la soie violette|بطاقة سيلك باي بنجمة ثمانية فوق حرير بنفسجي
Previous home layout|Ancien accueil|التصميم السابق للصفحة الرئيسية
SilkPay home|Accueil SilkPay|الصفحة الرئيسية لسيلك باي
Run SilkPay locally|Exécuter SilkPay en local|تشغيل سيلك باي محلياً
The Go service, SQLite fixtures, web client, automated tests and narrated presentation run together. The report includes a snapshot of the task history.|Le service Go, les données SQLite, l’interface web, les tests et la présentation commentée sont réunis. Le rapport contient l’historique des tâches.|تعمل خدمة Go وبيانات SQLite وواجهة الويب والاختبارات الآلية والعرض الصوتي معاً. يشمل التقرير سجلاً للمهام.
Download source ZIP|Télécharger le code ZIP|تنزيل الكود بصيغة ZIP
Running from the standalone source tree. No release ZIP is attached.|Version lancée depuis le dépôt, sans archive ZIP jointe.|يعمل التطبيق من ملفات المصدر دون أرشيف ZIP مرفق.
With Go 1.27|Avec Go 1.27|باستخدام Go 1.27
Unzip the archive and open its silkpay folder.|Décompressez l’archive et ouvrez le dossier silkpay.|فك ضغط الأرشيف وافتح مجلد silkpay.
From the repository root, run the following commands.|Exécutez les commandes suivantes à la racine du dépôt.|شغّل الأوامر التالية من المجلد الرئيسي للمستودع.
Open|Ouvrez|افتح
in a browser. The visitor demo uses fictional money and expires after 30 minutes of inactivity.|dans le navigateur. Les fonds sont fictifs et la session expire après 30 minutes d’inactivité.|في المتصفح. يستخدم العرض أموالاً وهمية وتنتهي الجلسة بعد 30 دقيقة من عدم النشاط.
Download the 41 task records ↓|Télécharger l’historique des 41 tâches ↓|تنزيل سجلات المهام الـ41 ↓
SilkPay guided presentation|Présentation guidée de SilkPay|عرض سيلك باي التفاعلي
Presentation mode|Mode de présentation|وضع العرض
All languages|Toutes les langues|كل اللغات
Highlights|Résumé|ملخص
Pause|Pause|إيقاف مؤقت
Restart|Recommencer|إعادة البدء
Mute|Couper le son|كتم الصوت
Full screen|Plein écran|ملء الشاشة
Exit full screen|Quitter le plein écran|مغادرة وضع ملء الشاشة
Close presentation|Fermer la présentation|إغلاق العرض
Presentation progress|Progression de la présentation|تقدّم العرض
of|sur|من
Tap sound to enable narration|Activez le son pour écouter|اضغط على الصوت لتشغيل التعليق
Enable narration|Activer la narration|تشغيل التعليق الصوتي
Replay|Revoir|إعادة العرض
Presentation complete|Présentation terminée|انتهى العرض
Six agents. 41 tasks delivered.|Six agents. 41 tâches terminées.|ستة وكلاء أنجزوا 41 مهمة.
Requirements in Center, editable designs in Pix, a Go and SQLite application, then browser and API checks. An operator verified the final build and submitted the release result.|Spécifications dans Center, maquettes modifiables dans Pix, application Go et SQLite, puis tests du navigateur et des API. Un opérateur a vérifié la version finale et envoyé le résultat.|وُضعت المتطلبات في Center والتصاميم القابلة للتعديل في Pix، ثم بُني التطبيق باستخدام Go وSQLite واختُبر في المتصفح وعبر واجهات البرمجة. راجع المشغّل النسخة النهائية وسجّل النتيجة.
Try SilkPay ↗|Essayer SilkPay ↗|جرّب سيلك باي ↗
See all 41 tasks|Voir les 41 tâches|عرض المهام الـ41
Watch again|Revoir|مشاهدة مجدداً
Analysis → Pix → Development → QA|Analyse → Pix → Développement → Tests|التحليل ← Pix ← التطوير ← الاختبار
The interactive session stopped. Restart to open a fresh demo.|La session s’est arrêtée. Relancez la démo pour recommencer.|توقفت الجلسة التفاعلية. أعد التشغيل لبدء عرض جديد.
Presentation interrupted|Présentation interrompue|توقف العرض
Restart presentation|Relancer la présentation|إعادة تشغيل العرض
Resume|Reprendre|متابعة
Opening a fresh demo…|Ouverture d’une nouvelle démo…|جارٍ فتح عرض جديد…
SilkPay live demo|Démo interactive de SilkPay|عرض سيلك باي المباشر
05 / Artifacts|05 / Livrables|05 / المخرجات
Browse all testing files →|Voir tous les fichiers de test →|تصفّح جميع ملفات الاختبار ←
← Back to test reports|← Retour aux rapports de test|→ العودة إلى تقارير الاختبار
Test reports|Rapports de test|تقارير الاختبار
Test report|Rapport de test|تقرير الاختبار
Explore the final QA reports for 36 tasks and nine earlier reviews that sent work back to development. Each report keeps the findings from that run.|Consultez les rapports finaux de 36 tâches et les neuf contrôles ayant entraîné un retour en développement. Chaque rapport conserve les observations du test concerné.|استعرض تقارير الاختبار النهائية لـ36 مهمة وتسع مراجعات سابقة أُعيدت بعدها المهام للتطوير. يحتفظ كل تقرير بنتائج اختباره.
Release rehearsal|Répétition finale|التجربة النهائية
One journey, three languages|Un parcours en trois langues|رحلة واحدة بثلاث لغات
Follow the last rehearsal from sign-in to a financing agreement. Compare mobile and desktop layouts in English, Arabic and French.|Suivez la répétition finale de la connexion au contrat de financement. Comparez les écrans sur mobile et ordinateur en anglais, arabe et français.|تابع التجربة الأخيرة من تسجيل الدخول إلى عقد التمويل. قارن شاشات الهاتف والحاسوب بالإنجليزية والعربية والفرنسية.
Read release report|Lire le rapport final|قراءة التقرير النهائي
Read release report ↗|Lire le rapport final ↗|قراءة التقرير النهائي ↗
Final reports|Rapports finaux|التقارير النهائية
Sent back|Renvois|أُعيدت للتعديل
All runs|Tous les tests|جميع الجولات
Search reports|Rechercher un rapport|البحث في التقارير
Search reports…|Rechercher un rapport…|البحث في التقارير…
No matching reports.|Aucun rapport trouvé.|لا توجد تقارير مطابقة.
reports|rapports|تقرير
Final report|Rapport final|التقرير النهائي
Back to document|Retour au document|العودة إلى المستند
Tested build|Version testée|النسخة المختبرة
Recorded on|Date du test|تاريخ الاختبار
Reviewed by|Testé par|المختبر
QA and exhibition operator|Équipe de test et opérateur|فريق الاختبار ومشغّل المعرض
Browser checks|Tests du navigateur|اختبارات المتصفح
Browser results|Résultats du navigateur|نتائج المتصفح
Passed|Réussi|نجح
Failed|Échec|فشل
Partial|Partiel|جزئي
Incomplete|Incomplet|غير مكتمل
Not run|Non exécuté|لم يُنفذ
Blocked|Bloqué|متعذر
Recorded|Enregistré|مسجّل
Coverage notes|Limites des tests|حدود الاختبار
Test evidence|Preuves de test|أدلة الاختبار
Related reports|Rapports associés|تقارير ذات صلة
View report|Lire le rapport|عرض التقرير
Build and automated tests|Compilation et tests automatisés|البناء والاختبارات الآلية
Other findings|Autres observations|نتائج أخرى
Screenshots|Captures d’écran|لقطات الشاشة
Language checks|Tests linguistiques|اختبارات اللغات
Plan comparison|Comparaison des offres|مقارنة الخطط
Language|Langue|اللغة
Direction|Sens de lecture|الاتجاه
Mobile cards|Cartes sur mobile|بطاقات الهاتف
Desktop matrix|Tableau sur ordinateur|جدول الحاسوب
Yes|Oui|نعم
No|Non|لا
Recorded By|Vérification par|سجّله
Limitations|Limites|القيود
Outcome|Résultat|النتيجة
Viewport|Taille de la fenêtre|أبعاد العرض
Fixture|Jeu de données|بيانات الاختبار
Environment|Environnement|البيئة
Detail|Détail|التفاصيل
Browser|Navigateur|المتصفح
Not Run|Non exécuté|لم يُنفذ
Source data|Données sources|البيانات المصدرية
Test steps|Étapes du test|خطوات الاختبار
Developer notes|Notes de développement|ملاحظات التطوير
Project record|Fiche du projet|سجل المشروع
File details|Détails du fichier|تفاصيل الملف
Task summary|Synthèse de la tâche|ملخص المهمة
Attachments|Pièces jointes|المرفقات
No entries|Aucune entrée|لا توجد بيانات
More details|Plus de détails|المزيد من التفاصيل
Observed|Observé|الملاحظة
Expected|Attendu|المتوقع
Actual|Résultat|النتيجة
Evidence|Preuves|الأدلة
Screenshot|Capture|لقطة شاشة
Checks|Contrôles|الفحوصات
Commands|Commandes|الأوامر
Notes|Remarques|ملاحظات
Steps|Étapes|الخطوات
Results by language|Résultats par langue|النتائج حسب اللغة
Script|Script|برنامج نصي
Data table|Tableau de données|جدول البيانات
Status|Statut|الحالة
Scope|Périmètre|النطاق
Details|Détails|التفاصيل
Included files|Fichiers inclus|الملفات المرفقة
Open in library|Ouvrir dans la bibliothèque|فتح في المكتبة
View comparison|Voir la comparaison|عرض المقارنة
Back to reports|Retour aux rapports|العودة إلى التقارير
Report submitted with partial, failed or unexecuted checks. See individual results below.|Ce rapport contient des tests partiels, échoués ou non exécutés. Consultez les résultats détaillés ci-dessous.|يتضمن التقرير اختبارات جزئية أو فاشلة أو غير منفّذة. راجع النتائج الفردية أدناه.
Project artifacts|Livrables du projet|مخرجات المشروع
Explore requirements, Pix designs, development notes and test reports from all 41 tasks. Files are in their original languages. Private links and local details have been removed.|Retrouvez les exigences, les maquettes Pix, les notes de développement et les rapports de test des 41 tâches. Les fichiers sont dans leur langue d’origine. Les liens privés et les détails locaux ont été retirés.|تصفّح المتطلبات وتصاميم Pix وملاحظات التطوير وتقارير الاختبار للمهام الـ41. الملفات بلغاتها الأصلية، وقد أُزيلت الروابط الخاصة والتفاصيل المحلية.
All files|Tous les fichiers|كل الملفات
Requirements|Exigences|المتطلبات
Pix designs|Maquettes Pix|تصاميم Pix
Testing|Tests|الاختبارات
Search files|Rechercher des fichiers|البحث في الملفات
Search by task, title or filename…|Tâche, titre ou nom de fichier…|المهمة أو العنوان أو اسم الملف…
File format|Format de fichier|نوع الملف
All formats|Tous les formats|كل الأنواع
Documents|Documents|المستندات
Images|Images|الصور
Pix exports|Exports Pix|تصديرات Pix
Test scripts|Scripts de test|برامج الاختبار
Download all files|Tout télécharger|تنزيل كل الملفات
Download|Télécharger|تنزيل
Open original size|Voir en taille réelle|عرض بالحجم الأصلي
files|fichiers|ملف
File unavailable|Fichier indisponible|الملف غير متاح
No matching files.|Aucun fichier trouvé.|لا توجد ملفات مطابقة.
Previous|Précédent|السابق
Next|Suivant|التالي
Browse files|Parcourir les fichiers|تصفح الملفات
All task files|Tous les fichiers de la tâche|كل ملفات المهمة
Reset filters|Effacer les filtres|مسح عوامل التصفية
Original file|Fichier d’origine|الملف الأصلي
Pix export|Export Pix|تصدير Pix
Read-only Pix export. Editing requires access to the original project.|Export Pix en lecture seule. La modification nécessite l’accès au projet d’origine.|تصدير Pix للقراءة فقط. يتطلب التعديل الوصول إلى المشروع الأصلي.
Project library|Bibliothèque du projet|مكتبة المشروع
Contents|Sommaire|المحتويات
View Pix export|Ouvrir l’export Pix|فتح تصدير Pix
View screenshot|Voir la capture|عرض لقطة الشاشة
Print|Imprimer|طباعة
The archived screenshot preserves the project font.|La capture d’origine conserve la police du projet.|تحتفظ لقطة الشاشة الأصلية بخط المشروع.
`);

const titles = `
Cartographier les parcours bancaires aux Émirats|تحديد مسارات الخدمات المصرفية للأفراد في الإمارات
Concevoir le fichier principal de SilkPay dans Pix|تصميم ملف سيلك باي الرئيسي في Pix
Configurer le service Go et les données fictives SQLite|إعداد خدمة Go وبيانات SQLite التجريبية
Créer les sessions et l’API du tableau de bord|إنشاء الجلسات وواجهة لوحة العميل البرمجية
Construire l’interface et l’accueil dynamique de SilkPay|بناء واجهة سيلك باي والصفحة الرئيسية التفاعلية
Créer les détails du compte, les relevés et le grand livre|إنشاء تفاصيل الحساب والكشوف ودفتر الحسابات
Calculer et confirmer les virements en AED|حساب التحويلات بالدرهم وتأكيدها
Livrer les relevés et le parcours de virement|إتاحة كشوف الحساب وخطوات التحويل
Créer le catalogue et le brouillon de mourabaha|إنشاء كتالوج المعدات ومسودة المرابحة
Enregistrer la décision simulée de la banque et la prise de possession|تسجيل قرار البنك التجريبي وحيازة السلعة
Gérer les versions de l’offre et du contrat|إدارة إصدارات العرض والعقد
Livrer le parcours de financement d’équipement|إتمام مسار تمويل المعدات
Finaliser l’activité, les reçus et l’impression|استكمال سجل النشاط والإيصالات وتنسيق الطباعة
Tester les régressions dans le navigateur et en Go|إجراء اختبارات الانحدار المستقلة للمتصفح وGo
Répéter la démo depuis une copie vierge du dépôt|تجربة عرض الجناح من نسخة نظيفة من المستودع
Concevoir le contrat imprimable dans Pix|تصميم عقد التمويل للطباعة في Pix
Exporter le relevé filtré au format CSV|تصدير كشف الحساب المصفّى بصيغة CSV
Conserver les bénéficiaires du client|حفظ المستفيدين لدى العميل
Afficher les notifications et leur état de lecture|عرض الإشعارات وحالة القراءة
Gérer les bénéficiaires dans SilkPay|إدارة المستفيدين المحفوظين في سيلك باي
Calculer les indicateurs mensuels à partir des écritures|حساب المؤشرات الشهرية من الحركات المسجلة
Afficher les indicateurs mensuels du compte|عرض التحليلات الشهرية للحساب
Permettre de renommer ses comptes|السماح بتسمية الحسابات
Rouvrir les contrats de financement acceptés depuis les archives|فتح عقود التمويل المقبولة من الأرشيف
Enregistrer les échéances à venir et réglées|تسجيل أقساط التمويل المقبلة والمدفوعة
Afficher les échéances à venir et les versements effectués|عرض الدفعات المقبلة والأقساط المسددة
Répéter la version étendue du salon|تجربة نسخة المعرض الموسعة
Affiner les icônes et la hiérarchie visuelle dans Pix|تحسين الأيقونات والتسلسل البصري في Pix
Créer les visuels de SilkPay dans le fichier Pix|إنشاء صور سيلك باي الأصلية في ملف Pix
Ajouter un sélecteur de langue et un catalogue de traductions|إضافة مبدّل اللغة وفهرس ترجمة مشترك
Adapter SilkPay à l’arabe et à la lecture de droite à gauche|تعريب خدمات سيلك باي المصرفية والتمويلية ودعم الكتابة من اليمين
Traduire les services bancaires et le financement en français|ترجمة الخدمات المصرفية والتمويلية إلى الفرنسية
Appliquer les nouvelles icônes et la hiérarchie visuelle|تطبيق الأيقونات والتسلسل البصري المحدّث
Intégrer les images générées dans SilkPay|دمج الصور المولّدة في تطبيق سيلك باي
Calculer le montant indicatif du règlement anticipé de la mourabaha|حساب تقدير السداد المبكر للمرابحة دون تعديل البيانات
Afficher le montant indicatif à côté de l’échéancier|عرض تقدير السداد المبكر بجوار جدول الأقساط
Enregistrer les demandes liées aux contrats acceptés|حفظ طلبات خدمة عقود التمويل المقبولة
Permettre de demander de l’aide depuis son contrat|إتاحة طلب المساعدة من عقد التمويل
Comparer les plans de financement avant la demande|مقارنة خطط تمويل المعدات قبل تقديم الطلب
Répéter la démo multilingue de SilkPay pour le salon|تجربة نسخة سيلك باي متعددة اللغات للمعرض
Repenser SilkPay Personal comme une banque numérique haut de gamme|إعادة تصميم سيلك باي للأفراد كمصرف رقمي فاخر
`
  .trim()
  .split('\n')
  .map((line) => line.split('|'));
export const translatedTitle = ({ key, title }) =>
  lang === 'en' ? title : (titles[Number(key.slice(3)) - 1]?.[rtl ? 1 : 0] ?? title);

export function localize(root) {
  for (const link of root.querySelectorAll('a[href="/bank/"]')) link.href = bankURL;
  if (lang === 'en') return;
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    if (node.parentElement.closest('script, [data-original]')) continue;
    const key = node.data.trim();
    if (dictionary.has(key)) node.data = node.data.replace(key, t(key));
  }
  for (const node of root.querySelectorAll('[aria-label],[placeholder],[alt]')) {
    for (const attr of ['aria-label', 'placeholder', 'alt']) {
      const key = node.getAttribute(attr);
      if (key && dictionary.has(key)) node.setAttribute(attr, t(key));
    }
  }
}

export function setupLocale() {
  document.documentElement.lang = lang;
  document.documentElement.dir = rtl ? 'rtl' : 'ltr';
  document.title = t('Six AI agents.') + ' ' + t('One banking app.') + ' | CodeGryphon · GITEX GLOBAL 2026';
  localize(document.body);
  const selector = document.getElementById('site-language');
  selector.value = lang;
  selector.onchange = () => {
    const url = new URL(location.href);
    url.searchParams.set('lang', selector.value);
    location.assign(url);
  };
}
