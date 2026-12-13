# SP-12 — Full equipment financing journey

## Scope and baseline

A signed-in SilkPay Personal customer can choose the illustrated Work Laptop Kit, save and resume a murabaha draft, follow its status, review and explicitly accept a firm offer after recorded bank possession, then reopen and print the resulting demo agreement. Use the real local Go API and SQLite throughout; neither the browser nor the Center walkthrough may fabricate financial records or change their state directly. Build on SP-01 AC-06–09, the SP-08 local-stand and Desktop walkthrough pattern, SP-09 drafts and generated art, SP-10 ordered simulation, and SP-11 version-bound offer and agreement requirements. Treat the latter as the target contract until its implementation is confirmed. Keep authentication, accounts, transfers and statements working. No real procurement, credit decision, signature, payment, collections, account debit, approval claim or external service. The UI is English, AED-only and clearly marked as a demo.

## Journey and valid actions

| Server state | Customer-facing next step | Separate demo simulator |
| --- | --- | --- |
| Catalogue | Select an available item and create a draft estimate, or reopen an existing draft. Show the generated `assets/work-laptop-kit.png` for the Work Laptop Kit; serve it from the application with useful alt text and a responsive crop that preserves the kit. | None. |
| Draft | See the saved item, reference and estimated terms; only Submit application advances this draft. Leaving is safe. | None. |
| Submitted | See verification pending; no customer action advances the application. | Simulate bank verification. |
| Verified | See supplier purchase pending; no customer action advances the application. | Simulate supplier purchase. |
| Supplier purchase recorded | See possession pending; no firm offer or acceptance yet. | Simulate bank possession. |
| Possession recorded, active offer available | Review firm offer; only explicit acceptance from the complete review can advance the sale. | No prior step remains actionable. |
| Possession recorded, no usable offer | Explain unavailable, expired or replaced state; refresh or return to status. If a replacement is available, open a new review without reusing confirmation. | Reissue only if provided by the upstream service and authorized for the demo. |
| Agreement accepted | Show stable agreement reference; open agreement and print. No further application submission or acceptance. | None. |

Render saved status and ordered history from the server, with a clear Customer or Simulated bank actor label and UAE times. A visible demo-only simulator may share the screen in a separately titled section; never present its button as a customer's banking action. Show no future or completed workflow actions as actionable. Normal navigation, cancel, refresh and help are not workflow mutations. Use one primary advance control per view, in the correct actor section. Provide loading, empty, failing and retry states; announce important feedback and move keyboard focus to the newly loaded or updated heading. Disable a mutation while pending; do not optimistically advance. On a conflict or uncertain network outcome, refresh persisted state before allowing a retry, and never replace a confirmed version silently. An expired session offers sign-in; never render an old customer's content after sign-out or account switch.

## Offer and agreement UI

Distinguish estimate, firm offer and accepted agreement. Show identified asset, offer version, bank acquisition cost, permitted expense, fixed markup, total sale price, upfront amount, start date, expiry and every installment date and amount from the server before acceptance. Use integer fils at the API boundary and format to two AED decimals. The canonical fixture is AED 4,000.00 acquisition + AED 0.00 permitted expense + AED 400.00 markup = AED 4,400.00, no upfront or extra fee, and four AED 1,100.00 installments. Display saved due dates without time-zone shifting date-only values. Do not call markup interest.

On acceptance, open the agreement with the same reviewed version, itemized terms and dated schedule, stable reference, Active demo status and UAE accepted timestamp. Reopen from Agreements and Activity; show the sale separately from deposit transactions, with no balance change. Provide browser-print styling from the exact owner-scoped accepted record: terms and dates legible, demo/non-binding notice present, no irrelevant navigation or controls, and no clipped amounts or rows. A missing or unavailable image must not block the workflow. Use the existing design system; design work stays in one editable Pix file with grouped frames and generated raster art. Verify narrow and wide layouts, keyboard navigation, status announcements and that acceptance is never hidden behind clipped content.

## Expected service contract

Route names for SP-11 operations are illustrative; existing upstream names take precedence once verified. Use authenticated same-origin reads and writes. The client reflects persistence and does not need access to SQLite or a separate simulator database.

| Operation | Required behavior |
| --- | --- |
| `GET /api/equipment` | Returns available eligible items with stable ID, display name, acquisition cost and approved local image path. An empty catalogue is not a request failure. Catalogue eligibility does not prove possession for a particular draft. |
| `GET/POST /api/murabaha/drafts`; `GET /api/murabaha/drafts/{reference}` | List/read owned drafts; create with `itemId` only. Return persisted reference, item, estimate, status and ordered events on detail. Unknown or foreign reference yields non-disclosing `404`. |
| `POST /api/murabaha/drafts/{reference}/actions` | Existing customer submission and labeled demo actions transition only in order: `submitted`, `verified`, `supplier_purchased`, `possession_recorded`. Store actor and timestamp semantics. Reject illegal or repeated transitions without duplicate events; reload detail after conflict rather than inferring progress. |
| `GET /api/murabaha/drafts/{reference}/offer` | Return current persisted firm snapshot including version, exact terms, dates and availability, only after possession. Before that, or when unavailable, do not expose an actionable version. Read is not consent or automatic repricing. |
| `POST /api/murabaha/drafts/{reference}/offer/accept` | Send only the version that was reviewed (`offerVersion`); server revalidates owner, possession, expiry, status and version. First success creates one agreement; same-owner repeat returns the same result, with one sale Activity record. Stale or unavailable version is a conflict; foreign resource or version gets the same response as missing; no session gives `401`. UI must not auto-submit a replacement version. |
| Agreements, detail/print and Activity | Owner-scoped list and detail (`GET /api/murabaha/agreements[/{reference}]` or equivalent), with immutable accepted snapshot and stable reference. Print reads that same record. Existing Activity shows one sale event; existing Accounts confirms no deposit movement. |

## Center preview and QA evidence

Run the local tested build on loopback. Only the exact value `SILKPAY_FRAME_ANCESTOR=` may produce `Content-Security-Policy: …; frame-ancestors ; …`. Unset, empty, and non-exact values (including a trailing slash or a different port) must emit `frame-ancestors 'none'`. No wildcard, reflected request origin or broader framing relaxation. Preserve the other CSP directives and same-origin request protections. Capture actual top-level document response headers in both modes on the same tested commit; also record `X-Content-Type-Options: nosniff` and any `X-Frame-Options` emitted (the current app does not emit it; an opt-in response must not carry a conflicting deny/same-origin directive). This opt-in is only for the Center parent, not an API CORS exception. Center opens the actual iframe after submission; a direct Desktop browser pass is not evidence that the Center iframe was opened.

QA owns the visible walkthrough. Exercise the steps in the Desktop browser on the tested build using a fresh synthetic fixture and the authorized local test credentials without publishing secrets. Capture key states and the actual `/health` SHA, header values per configuration, viewport dimensions and observed outcomes. Attach the Desktop-tested walkthrough using selectors from the build and the current Center format; the analyst's separate scenario document is not a runnable or tested walkthrough.

## Acceptance scenarios

| ID | Check | Expected outcome |
| --- | --- | --- |
| SP12-01 | Open catalogue at desktop and mobile widths, create a Work Laptop Kit draft, navigate away, then reopen. | Generated image renders with appropriate alt text; the same draft reference and estimate survive reload with no agreement. Empty and load-failure states are distinct. |
| SP12-02 | Submit and record each simulator action in order; refresh at each stage and separately test out-of-order and repeated actions. | One valid advancing control in its proper actor section; pending history is truthful, invalid requests do not mutate, and supplier purchase alone does not unlock a firm offer. |
| SP12-03 | After possession, open review, compare its disclosures and dated installments to the real response, back out, reopen and accept. | Review is itemized and versioned; cancel creates no sale. Acceptance uses exactly that review and shows one Active agreement with a stable reference. |
| SP12-04 | Test expired, superseded and replayed acceptance, a lost response, foreign records and sign-out. | No silent acceptance or duplicate sale; recovery reloads owner-scoped state and requires explicit review of a new version; foreign or signed-out users see no protected content. |
| SP12-05 | Reopen from Agreements and Activity; inspect print preview, compare balances, and restart without reseeding. | Same reference, version, terms and dates; print fits; one Activity event and no debit; data survives restart. |
| SP12-06 | Walk the path at 390 and 1440 CSS px, including keyboard controls, feedback and error recovery; check existing transfers and statements. | Controls and terms remain readable and reachable, focus and announcements work, and banking regressions are absent on the tested build. |
| SP12-07 | Inspect live document headers for exact opt-in, unset and non-exact settings; exercise the walkthrough in Desktop. | Only the exact Center parent is allowed by CSP in opt-in mode; all other configurations deny framing. Evidence records both policy responses, the actual walkthrough and tested SHA. |

## Open questions and defaults

- Confirm the finalized SP-11 payload and recovery reasons, especially whether reissue is available; until then, use a non-actionable status and refresh rather than inventing a pricing or reissue control.
- Confirm the simulator placement in the existing application/Pix flow. Default: a separately labeled demo section only when its next step is available, with no customer-styled banking control.
- Confirm current Center walkthrough selectors and fixture delivery at QA time; use app-served generated art and the canonical laptop fixture unless Center explicitly supplies a different synthetic fixture.

This is an analyst handoff. Product, browser, print and live header checks are specified, not executed.
