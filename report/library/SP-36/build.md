# SP-36 — Early-settlement estimate development build

**Tested commit:** `5fdf2d01164758dcad1642899bccce941190022b`
**Author and committer:** Project author. Local commit only; no push.

The Financing payments screen links to a read-only synthetic estimate for the selected accepted agreement. It uses real Go/SQLite agreement detail, reconciles the paid and outstanding figures against the settlement summary, displays the accepted asset and offer version and the server calculation time in Asia/Dubai, and does not initiate a payment. The schedule and printable agreement remain available. The estimate uses shared English, Arabic, and French copy and stable selectors.

## Checks on the tested build

| Check | Outcome |
| --- | --- |
| Uncached `go test -count=1 ./...` and `go vet ./...` | Passed. Go coverage includes a nonuniform accepted schedule, a clock distinct from acceptance, missing and foreign references, unauthenticated reads, rejected writes, and unchanged account/settlement data on reads. |
| `node --check` for application scripts and the regression harness; Git commit diff whitespace check | Passed. |
| `go build -buildvcs=false` and both live `/health` responses | Passed. The tracked tree matched HEAD, and each instance reported the exact tested SHA supplied through `SILKPAY_SHA`. Automatic Go VCS discovery was disabled because plain Git rejects this checkout's different owner; no global Git settings were changed. |
| Live framing headers | Passed: the exact `` opt-in was emitted on the preview instance; the default instance emitted `frame-ancestors 'none'`. |
| Chromium replay against fresh synthetic Go/SQLite data | Passed. Empty schedule omits the link; keyboard opens the estimate and focuses its heading; Back restores the same schedule and link focus; reload preserves the estimate route. API values, accepted version and Dubai calculation timestamp match the rendered estimate. English, Arabic RTL and French update in place. No horizontal overflow at 1440 and 390 CSS px. Missing references show no amounts. Repeated reads leave the accepted offer and settlement state unchanged. |
| Desktop browser | Signed in as the synthetic customer, opened Financing payments, clicked the visible estimate link, and inspected the complete unpaid view at 390 CSS px. |

| Synthetic state | Paid | Outstanding |
| --- | ---: | ---: |
| No payments recorded (0 of 4) | AED 0.00 | AED 4,400.00 |
| Partially settled (1 of 4) | AED 1,100.00 | AED 3,300.00 |
| All instalments settled (4 of 4) | AED 4,400.00 | AED 0.00 |

Evidence: `developer-runtime.json` records amounts, timestamp, headers and checks; `developer-browser.js` is the repeatable regression against a fresh isolated fixture; the PNGs capture Desktop and localized responsive states. The [development preview](/) is loopback-only and ends in the fully settled state after the replay. The pinned design is indexed in `design-handoff.md`.

Independent QA owns the visible Center walkthrough, the post-submission iframe exercise, and further transient failure/retry and sign-out race rehearsal. Those were not run in this development stage.
