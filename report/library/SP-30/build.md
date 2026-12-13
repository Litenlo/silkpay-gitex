# SP-30 — Language switching and shared translation catalogue

**Tested commit:** `43bdd292d0245a8874946f1df3587a7fa148d528`. Both SP-30 commits were authored and committed by Project author locally. No push.

[Fresh synthetic QA preview](/) · [Build identity](/health)

The shared header offers EN, العربية, and Français on sign-in and authenticated routes. English is the source and fallback. The preference is saved per browser origin, and Arabic applies RTL at the document level. The switch updates display bindings rather than replacing the current view; existing routes, selectors, form values, and API contracts are unchanged. The shared formatter keeps AED fils exact and uses Asia/Dubai for timestamps; machine-readable references and date attributes remain unchanged. Existing artwork, the Go server, and SQLite-backed application are retained.

| Check | Observed result |
| --- | --- |
| Go tests, Go vet, JavaScript syntax and staged whitespace checks | Passed. |
| Desktop browser sign-in | The native language control had the accessible name Language. Selecting العربية rendered Arabic labels and mirrored the layout. |
| Chromium at 390 and 1440 CSS px | Arabic sign-in and authenticated AED figures; French transfer view, with unchanged route, amount, and account option IDs while switching. No horizontal overflow in captured scenes. |
| Persistence and fallback | French persisted through reload and direct Accounts navigation. Switching back to English restored labels and grouping without navigation. Unknown copy fell back to English. |
| Formatting and feature smoke | Exact large negative AED value, Dubai date rollover, financing totals and instalment states updating in place, notification count, empty archive, and sign-out passed. No transfer was submitted. |
| Live framing response | `/health` reported the tested SHA on all three checked instances. Only the exact Center origin was allowed; default and demo-host near-miss returned `frame-ancestors 'none'`. |

[Chromium assertions](developer-runtime.json) · [Framing headers](developer-preview.json) · [Arabic sign-in, 390 px](developer-sign-in-ar-390.png) · [Arabic Home, 390 px](developer-home-ar-390.png) · [French Transfer, 1440 px](developer-transfer-fr-1440.png)

Some secondary messages still use English fallback, and data supplied by the app or entered by customers is not translated. This was a development regression pass, not the formal Center iframe walkthrough; QA owns that walkthrough.
