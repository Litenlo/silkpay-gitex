# SP-41 — Developer walkthrough evidence

Tested local commit: `381dbff2c3dc5e7a0ddb1a6e7efec5121f4a1e22`. Chromium at 390 × 844 and 1440 × 900 CSS px, DPR 1, on an isolated Go server and disposable SQLite database. This is the developer replay, not the formally published Center walkthrough.

1. The Go sign-in API issued a session to synthetic Amina. Home displayed the available balance and New transfer. The Arabic accounts screen kept AED amounts left-to-right.
2. On the transfer form, Tab reached Review with a visible offset focus ring. Space on invalid amount `0` triggered visible validation, set `aria-invalid`, and returned focus to the amount.
3. Entered `125.50`, switched to French without losing the amount, and opened [the review](after-review-fr-390.png). The amount and total debit were readable in French.
4. Switched to Arabic and confirmed. The [actual posted receipt](after-receipt-ar-390.png) received focus and showed `AED 125.50` and reference `TR-91a155372984a0280fa394ca2145cab1`. The server returned the same receipt after reload. Integer-fils ledger deltas were −12,550 and +12,550.
5. Opened the equipment catalogue, created a draft and advanced the existing simulated bank stages through possession. The [firm offer](after-offer-ar-1440.png) showed AED 4,400.00 and four dated instalments. Explicit acceptance created `MA-e350163319fac91e6589134fa817a89a`. The [French agreement](after-agreement-fr-390.png) and its print route opened; account balances were unchanged by acceptance.

[Machine-readable assertions](developer-after.json) · [Repeatable browser script](developer-browser.js). All financial actions used only synthetic data.
