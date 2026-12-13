# SP-38 — Financing help from an accepted agreement or its payments

**Tested local commit:** `4d6f549c6f3e656b16e255e810d840c7e14cc334`. The SP-38 commits were authored and committed by Project author. No push.

The signed-in customer can open Financing help from either entry point, choose one of three topics, receive an immediate synthetic reply, and reopen the selected reference from history after reload. Back returns to the origin and restores focus. The localized native form provides inline required-field validation, a pending state, and safe retry with the original submission key. The saved timeline shows the accepted version and UAE timestamps. This uses the existing owner-scoped Go/SQLite service; it does not change agreement terms, payments or account balances.

## Verification

- Built a Git archive of the exact commit and ran the Go tests against it. JavaScript syntax and Git whitespace checks passed. Go vet and module verification also passed during implementation; the final changes after those checks were translations and CSS only.
- [Chromium replay and live headers](developer-runtime.json) used real loopback Go services and fresh disposable SQLite databases with synthetic Amina. At 1440 and 390 CSS pixels it exercised both entry points and return focus, Arabic history load/retry, keyboard-triggered validation and focus, sending, French status and reply text, and same-reference reopening after reload. It verified one saved record after losing the original response and retrying with the same key (HTTP 201 then 200). The accepted agreement and account data stayed unchanged apart from the independently recalculated estimate timestamp.
- [English desktop form](developer-form-en-1440.png), [Arabic mobile validation](developer-validation-ar-390.png), and [French mobile history](developer-history-fr-390.png) capture the tested revision. The final mobile captures were visually inspected for focus, RTL reference rendering, status text and history readability.
- `/health` returned the tested SHA in all three runs. Default and near-miss CSP blocked framing; the exact configuration allowed only ``. No conflicting `X-Frame-Options` header was returned.

The [design handoff](design-handoff.md) and [servicing strings](servicing-strings.md) remain the references for QA. The formal Desktop walkthrough and Center iframe verification are owned by QA and were not executed as part of this developer submission.
