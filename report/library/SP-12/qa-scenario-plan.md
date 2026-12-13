# SP-12 — Desktop walkthrough and evidence plan

This is an analyst checklist, not a runnable Center walkthrough or a record of passing checks. QA supplies the tested selectors, exact commit and observed results. Use a fresh synthetic local database, the authorized local credential fixture and the real Go application. Record the build SHA from `/health` and the actual CSS width and DPR for each browser run. Do not put passwords or session material into evidence.

| Checkpoint | QA action | Expected visible state and evidence |
| --- | --- | --- |
| Catalogue (SP12-01) | Sign in as Amina and open Equipment; record starting balances. | Work Laptop Kit generated art loads; item is named and the draft action is reachable. Capture the catalogue. |
| Draft (SP12-01) | Create a draft, note its reference, leave and reopen it. | Same reference and estimate; only Submit application advances the draft. No firm offer, sale or agreement. |
| Progress (SP12-02) | Submit, simulate verification, simulate supplier purchase, then simulate possession. Reload after each transition. | Exactly one valid workflow action in the correct actor section per actionable view. Capture purchase pending possession, then possession recorded; no offer before possession. |
| Review (SP12-03) | Open the firm offer, note version and schedule, leave without accepting, then reopen it. | Cost AED 4,000.00, expense AED 0.00, markup AED 400.00, total AED 4,400.00 and four dated AED 1,100.00 installments; no agreement before explicit acceptance. Capture the complete review. |
| Agreement (SP12-03, SP12-05) | Accept, note the reference, reopen through Agreements and Activity, preview print, compare the original balances and sign out. | One Active demo agreement and one Activity record, no debit; review and print show the same version and schedule. Capture agreement and print evidence without credentials. |

Run the visible path at 390 and 1440 CSS px with separate evidence. Include keyboard confirmation and focus/feedback after transitions. Use disposable fixtures for expired and superseded offers, repeat acceptance, uncertain network outcome, out-of-order steps, owner isolation and persistence after restart (SP12-02, SP12-04, SP12-05). Use a separate regression fixture for transfers and statements so the main walkthrough's balance comparison is unaffected (SP12-06).

## Live framing checks (SP12-07)

Capture the top-level document status and raw framing-related response headers from the same tested build under these configurations. Capture `X-Content-Type-Options` and any `X-Frame-Options` alongside CSP.

| `SILKPAY_FRAME_ANCESTOR` | Expected CSP `frame-ancestors` value |
| --- | --- |
| Unset or empty | `'none'` |
| `` | `` only |
| `/` or a different origin | `'none'` |

The opt-in must not introduce CORS changes or a conflicting frame-denial header. Record pass, fail or not run with evidence for each check. The Desktop walkthrough and header checks are required before QA submission; Center opens the actual iframe after submission.
