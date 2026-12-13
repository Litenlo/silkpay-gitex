# SP-34 — Responsive SilkPay artwork

**Tested local commit:** `6c8eba3fd8282772ef5fc68dde912faad8bef41b`
**Author and committer:** Project author
**Preview:** [Synthetic Go/SQLite application](/) · [health](/health). No push.

## Implementation

The [approved SP-29 handoff and pinned Pix revisions](../SP-29/design-handoff.md) are the source for both desktop images and both mobile crops. The existing Go server embeds eight optimized, same-origin JPEG variants. Sign-in artwork is decorative (`alt=""`); the catalogue photo describes the laptop, adapter and cable in English, French and Arabic. Responsive picture slots reserve space before decode, keep controls separate from the photography and carry stable test IDs. Existing sign-in and catalogue functionality remains on the real local Go/SQLite service.

At DPR 1 the tested 390 px viewport selected 480 px files (welcome 31,895 B; catalogue 22,821 B). The 1440 px viewport selected 720 px files (welcome 82,689 B; catalogue 53,118 B). See [asset dimensions and sizes](developer-assets.json).

## Checks

- `go test -count=1 ./...`, `go vet ./...`, `go mod verify`, JavaScript syntax and staged diff checks passed. Go route tests cover the embedded image routes and frame policy. The live preview was built with `-buildvcs=false` and configured with `PORT`, `SILKPAY_DB` and `SILKPAY_SHA`; `/health` returned the full tested SHA. The live opt-in CSP returned `frame-ancestors `; the default-deny behavior is covered by Go tests. This is not a Center iframe walkthrough.
- [Chromium runtime evidence](developer-runtime.json): sign-in and authenticated catalogue loaded the expected mobile and desktop variants at 390 and 1440 CSS px. Delaying the images did not move the reserved artwork slots or the primary controls; keyboard focus remained on the controls, and no horizontal overflow was detected. Localized catalogue alt text was checked in EN, FR and AR. At 390 px and DPR 2, a deliberately failed catalogue image request left the slot and focused action in place; the synthetic draft still opened. The injected request failure was expected.
- Visual review: the welcome arch and reflection remain visible in both crops; the open laptop, adapter and cable remain legible in both catalogue crops. [Welcome 390](developer-welcome-390.png) · [Welcome 1440](developer-welcome-1440.png) · [Catalogue 390](developer-catalogue-390.png) · [Catalogue 1440](developer-catalogue-1440.png).

The QA stage owns the independent Center walkthrough. No real financial activity was performed.
