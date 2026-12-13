# SP-32 — French singular unread notification rework

- Tested local commit: `942e9b433db4f8d44e2e43222ad91e1c7c1afd39` (Project author, author and committer). No push.
- [Fresh synthetic QA preview](/) and [build health](/health). This preview uses its own untouched SQLite database.
- The shared French catalogue now supplies `1 notification non lue` to the inbox status and `Notifications : 1 notification non lue` to the navigation accessible name. Zero, plural and other locale wording are unchanged, as are notification behavior, account labels, AED values, agreement terms and test IDs.

## Verification

- Go tests, vet, module verification, build, JavaScript syntax and Git whitespace checks passed. A comparison against the previous renderer checked 36 strings across French, Arabic and English (six counts, both surfaces); only the two French singular strings changed.
- [Chromium replay](singular-developer-runtime.json) on a separate fresh synthetic SQLite database checked the visible inbox status and the actual accessibility tree at 390×844 and 1440×1000 CSS pixels, DPR 1. Both [mobile](singular-developer-inbox-390.png) and [desktop](singular-developer-inbox-1440.png) captures were visually reviewed; no clipping was seen and the replay checked for horizontal overflow. The replay also verified language switching and reload, exact 12,550-fils transfer and opposite balance deltas, matching localized receipt terms, and the transition to zero unread after opening the receipt.
- The Chromium replay checked the French and English printable agreement text, equivalent due dates and unchanged deposit balances, and generated PDFs in both languages. PDF contents were not separately inspected.
- [Live framing evidence](singular-developer-frames.json): all instances reported the tested SHA; only the exact opt-in allowed ``. Unset and trailing-slash settings returned `frame-ancestors 'none'`. No X-Frame-Options header was present; the policy is enforced by CSP. The initial check incorrectly expected X-Frame-Options: DENY and was corrected against the documented CSP contract.

The embedded Desktop check completed the localized transfer and observed the corrected navigation name on the receipt, then returned a session-expired page when opening the inbox. The independent Chromium replay completed the inbox and agreement checks. QA owns the Center walkthrough and final sign-off.
