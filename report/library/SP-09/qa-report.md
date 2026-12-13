# SP-09 QA — Equipment catalogue and murabaha drafts

**Passed on `2df8d262fa902b3d800067efd743241d19ed1463`.** The 25 tracked archive files matched the archived source; the live API and browser stands reported the exact SHA and used separate fresh SQLite databases. No changes were made to product code or pushed.

| Command or check | Observed result |
| --- | --- |
| `.local/go.cmd test -mod=readonly -count=1 -v ./...` from the exact archive | Passed: 13 top-level tests, including draft authorization, eligibility, transactional audit rollback, persistence across restart, estimate remainder and limits, and transfer regression coverage. |
| `.local/go.cmd vet -mod=readonly ./...`; `.local/go.cmd mod verify` | Both exited 0. The already built executable from the same archive was reused; `/health` confirmed the full SHA on both live stands. |
| `node --check center-jobs/SP-09/qa-api.mjs`; `node center-jobs/SP-09/qa-api.mjs .local/sp09-qa-f23ea848d8` | Syntax passed. The completed live run passed all 25 HTTP checks and payload assertions. Anonymous access was denied, invalid items created no drafts, and a second customer could neither list nor reopen the owner's draft. |
| Live AED estimate and event trail | Two independently saved drafts had distinct references and one `created` event per draft. Reopening from a fresh session returned the same item, estimate, and audit event. The laptop estimate was AED 4,000.00 cost plus AED 400.00 fixed profit; fees and upfront payment were zero, with four AED 1,100.00 installments. Balances and posted activity were unchanged. |
| Gryphon Desktop | From signed out, signed in, opened the equipment catalogue, created a Work Laptop Kit draft, then reopened the same reference (`MD-4cddf7c42ef5071d792af7759335d759`) from the saved list. The screenshot shows the itemization, draft-only notice and creation history. |

See `qa-go.md` for Go output, `qa-api.json` for sanitized live API evidence, and `qa-reopened-draft.png` for the browser result. The scope was draft creation and reopening; no agreement or real payment was performed.
