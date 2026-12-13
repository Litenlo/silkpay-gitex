# SP-31 — Arabic loading and retry rework

**Tested commit:** `de0fa1ba40f37ba7ca57f930eafabb755bec749b` (Project author, author and committer). Local only; not pushed. Built from an exact commit archive to exclude concurrent working files.

- Reproduced the QA failure on `16a60bc3eea9bc246e9ef35747e82772259154e4`: an isolated failed Accounts read left `accounts` in the Arabic Home error. The real service remained available.
- The shared loading/retry renderer now resolves the area through the English, Arabic and French catalogue. If a localized area name is missing, it uses a translated generic message instead of exposing an internal English label. Retry, routing and the financial API are unchanged.
- Chromium verified Arabic Home at 390×844 and Accounts at 1440×900 (DPR 1). The exact Arabic error appeared on both; Accounts also showed the localized loading state. English and French copy updated in place before switching back to Arabic. Retry removed the error and restored the real AED 9,500.00 balance or the Arabic account list. Inspected the rendered mobile error in Desktop.
- An uncached Go test run, Go vet, application and outage-harness JavaScript syntax checks, and build passed. The full development browser replay passed on the clean build: keyboard transfer validation, posted synthetic receipt, notifications, agreement and instalments, and English/Arabic A4 output. Live exact, default and near-match frame headers and all `/health` SHAs passed.
- Independent QA owns the Center walkthrough and post-submission iframe. This submission is development evidence, not independent QA sign-off.

[Preview](/) · `developer-rework-outage.json` · `developer-rework-runtime.json`

## Original development evidence (prior revision)


**Tested commit:** `16a60bc3eea9bc246e9ef35747e82772259154e4`
**Author and committer:** Project author. Committed locally; not pushed.

The shared catalogue now covers Arabic banking, financing, statements, transfers, notifications, agreements, instalments and customer feedback. The selected language updates in place and survives reload. Arabic uses `ar-AE` and RTL, Gregorian dates in Dubai context, and isolated LTR AED and canonical reference tokens. Transfer input accepts ASCII, Arabic-Indic and Eastern Arabic-Indic digits without rounding or accepting grouping and exponent syntax. Service errors with existing stable codes select localized actionable copy; unknown errors in Arabic use a generic localized fallback. The real Go/SQLite API contract and financial rules are unchanged. The posted receipt has a Print receipt control and layout; the existing agreement print uses the same localized document controls and preserves the full accepted schedule.

## Verification on the tested build

- Uncached `go test -count=1 ./...`, `go vet ./...`, application and harness `node --check`, exact commit build and Git whitespace checks passed. Static audit verified Arabic text in all 407 catalogue entries and coverage of nonempty direct literal translation calls.
- The local Chromium regression ran from English at 390×844 and also checked 1440×900, both at DPR 1. It verified source → destination → amount → review keyboard order, error association and focus return, six rejected amount cases and the server's localized insufficient-funds result. The three supported digit sets produced the same AED 125.50 review. Switching language kept the input and route. One confirmation posted 12,550 fils, and account balances moved by −12,550/+12,550 fils. The persisted Arabic receipt retained its canonical reference on reload. The notification linked back to that receipt.
- The replay also verified Arabic Accounts and monthly insights, financed the Work Laptop Kit through the real synthetic murabaha workflow, read the accepted agreement, and checked four instalments and AED 4,400.00 outstanding. Acceptance did not change deposit balances. Tested screens had no horizontal page overflow.
- Chromium generated real one-page A4 output for both receipt and agreement in English and Arabic with the expected direction and navigation hidden. The Arabic print rasters were visually inspected; canonical references, exact AED amounts, parties/costs, all four agreement rows and the demo disclosures were legible.
- Live HTML response assertions verified default and near-match framing deny, exact Center-origin opt-in without conflicting `X-Frame-Options`, and the same `/health` SHA on all three instances.
- In the separate Desktop rehearsal, signed in from the English screen, switched in place to Arabic, and opened the stored AED 125.50 receipt from recent activity. Left that result visible and captured it at 390 CSS px. This Desktop rehearsal did not post another transfer.

Preview: / · Evidence: `developer-runtime.json` and `developer-browser.js` · Design: `design-handoff.md`.

Independent QA owns the full Center walkthrough, post-submission iframe, native print dialog dismissal/focus and expanded branch checks (including recipient lifecycle and stale or expired offers). Those were not marked passed by this development replay.
