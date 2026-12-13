# SP-12 — Development build report

**Tested commit:** `7e69f663fcbccc54c85788dbf204bd6a3eb635ab`
**Local author and committer:** Project author. No push.

## Rework

Center rejected the former simulator step IDs because they contained underscores. `equipment_views.js` now uses hyphens in the rendered `data-testid` values only. API actions and persisted statuses are unchanged. The existing Go/SQLite journey still uses the generated Work Laptop Kit artwork and the customer and simulator states specified in the [Pix handoff](design-handoff.md).

| Check | Observed result |
| --- | --- |
| Syntax, tests and build | `node --check equipment_views.js`, `go test -count=1 ./...`, `go vet ./...`, and `git diff --check` passed. Built this exact commit from its archive using `-buildvcs=false`. |
| Desktop browser against synthetic Go/SQLite | Signed in, created and submitted a draft, and simulated verification. Inspected and activated `murabaha-supplier-purchased` and `murabaha-possession-recorded` in order. The first led to the possession step; the second exposed **Review firm offer** in place of the simulator. Both IDs match Center’s step ID pattern. |
| Live health and framing | Both instances returned the exact SHA from `/health`. Port 64560 allows only `` via CSP; port 64561 denies framing via `frame-ancestors 'none'`. Neither emits `X-Frame-Options`. See [selector and framing evidence](rework-developer-checks.json). |

The [390 px firm offer](developer-offer-390.png) and [1440 px printable agreement](developer-agreement-1440.png) are historical development evidence for `77ff15210d9e79bf008fc2fb0d028d3fdf1874aa`, not newly captured on the rework commit. This rework verified the affected simulator path through firm-offer readiness; it did not rerun acceptance or print.

## QA handoff

Replace the two underscore IDs in the QA-owned walkthrough when testing the new build. The actual Center iframe and formal walkthrough submission were not exercised in development. The development preview contains one synthetic draft from the browser check; use a fresh synthetic database for the formal run.
