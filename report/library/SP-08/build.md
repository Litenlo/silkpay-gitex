# SP-08 — Statements and transfer journey

**Current rework commit and tested build:** `fcd69d882f32c79bac519026a9b05cff57ca4c01`. Built from its clean archive; `/health` returned this exact SHA. Committed locally as Project author. Nothing was pushed.

The initial SP-08 implementation (`a34c8d4eec3a577d0b7995611a03701a1ecd9f06`) added searchable statements and Activity, accessible transfer review and persisted receipts. The original integrated build `2df8d262fa902b3d800067efd743241d19ed1463` is the failing baseline for this rework.

## Defect and fix

Reproduced the QA failure in Gryphon Desktop Chromium 134 at 390 × 844: entering `0` and clicking **Review transfer** produced an actual HTTP 400 from the quote API. The amount was marked invalid and focused, but the corrective paragraph did not appear. The original alert relied on `.transfer-error:empty` to toggle display after its text changed. The fix sets `hidden` explicitly together with the text for both form and confirmation alerts, without changing the server validation, focus handling, or transfer posting. The before/after test verifies the behavioral fix; it does not establish the browser engine’s internal cause.

## Verification

| Check | Observed result |
| --- | --- |
| Exact archived source | `node --check` on the modified module and `git diff --check` passed. Fresh Go test and vet passed; the archive built with `-buildvcs=false` after the initial VCS-stamping attempt failed. |
| Gryphon Desktop at 390 × 844 | Exact mobile reproduction passed on the fixed build: clicking Review with AED 0 showed the full inline correction and visible focus on Amount. See `rework-dev-before-390.png` and `rework-dev-fixed-390.png`. |
| Gryphon Desktop at 1440 × 900 | Enter on 1.001 displayed the correction and returned visible focus to Amount. After correcting to 6.25, Enter opened review; Tab then Enter confirmed a synthetic transfer and showed the posted receipt with its stable reference. See `rework-dev-fixed-1440.png` and `rework-dev-receipt-1440.png`. |
| Independent Chromium matrix, both widths | Passed: zero, negative, overprecision and insufficient funds; focus and inline association; edit and cancel; successful SQLite posting, updated balances, and reopening the receipt from reload, Activity and a filtered statement. See `rework-dev-browser-checks.json`. |
| Live frame policy | Default was `frame-ancestors 'none'`; the exact configured Center origin was allowed on the same tested SHA. See `rework-dev-preview-policy.json`. |

The actual Center iframe and formal visible walkthrough were not run in this development stage; QA owns them.
