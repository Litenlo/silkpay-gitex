# SP-04 QA — Sessions and customer dashboard API

**Stage:** Run automated checks
**Result:** Passed on local commit `5c23b1f324a4f6bddc38ea9a10574307cfa030e4` (tracked checkout clean).
**Environment:** Windows amd64, Go 1.27.4, Node 24.22.3, IPv4 loopback and disposable synthetic SQLite. The built stand returned HTTP 200 at `/health` with `status: ok` and the exact tested commit. No product source was changed, no Git commit was created, and nothing was pushed.

| Command or check | Observed outcome |
| --- | --- |
| `git rev-parse HEAD`; `git status --porcelain --untracked-files=no` (with a per-invocation checkout trust setting) | Matched the developer handoff; no tracked changes. |
| `.local/go.cmd test -mod=readonly -count=1 -v ./...` | Six top-level tests passed. Coverage included anonymous and invalid-credential rejection, session rotation, SQLite persistence and expiry, revocation, owner-scoped populated activity and account legs, stable ordering, integer fils and Dubai `+04:00` timestamps. Bootstrap migration, restart, static allowlist and health regressions passed. |
| `.local/go.cmd vet -mod=readonly ./...`; `.local/go.cmd mod verify`; `node --check ui.js` | Exit 0 for each; all Go modules verified. |
| `.local/go.cmd build -mod=readonly -buildvcs=false -o <isolated-run>/silkpay.exe .` | Exit 0. Ran the built executable with a fresh database (`SILKPAY_DB`) and the tested SHA (`SILKPAY_SHA`) on IPv4 loopback. |
| `node --check center-jobs/SP-04/qa-api.js`; `node center-jobs/SP-04/qa-api.js  <private-fixture>` | Final runner exited 0 with 29 validated HTTP responses (12 × 200, 9 × 401, 6 × 404, 2 × 204). Both customer portfolios contained only owned accounts; missing and cross-owner account details returned identical 404 bodies. Totals matched account details in AED integer fils. Old sessions received 401 after sign-out. No passwords or cookie values were saved in evidence. |
| Desktop browser, 719 × 986 CSS px, DPR 1.75 | Amina saw AED 9,500.00 total (AED 7,500.00 current plus AED 2,000.00 savings), correct current-account detail, and empty account/customer activity. After Amina signed out, Omar saw only one account and AED 1,000.00 total. Both returned to the sign-in view on sign-out. Omar’s saved screenshot matches the browser artifact SHA-256. |

The initial live HTTP runner did not execute because the enclosing Node project treats `.js` as an ES module. The imports were corrected and the successful rerun is the basis for the live result. Screenshot verification used the available SHA-256 library after the first hashing command was unavailable.

**Evidence:** [Automated command output](qa-commands.md), [sanitized live HTTP responses](qa-api.json), [repeatable live check](qa-api.js), and [Omar’s Accounts screen](qa-omar-accounts.png).

**Scope:** The normal synthetic stand starts with no activity; populated activity privacy and ordering were verified by the Go tests using real disposable SQLite with synthetic rows. Transfer posting, murabaha purchase, and the full financial demo walkthrough were not part of this stage and were not run. The loopback URL is test provenance, not a persistent preview. Keep this HTTP demo loopback-only; any network deployment would need HTTPS and secure session cookies.
