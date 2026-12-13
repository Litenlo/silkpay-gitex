# SP-12 — Equipment financing design handoff

Editable frames are grouped on **Financing** in the existing SilkPay Personal master. The catalogue keeps the generated Work Laptop Kit raster. Pix clicks illustrate navigation and state changes only; the reference IDs, date/time values and offer version below are fixture examples, not API output.

## Pinned revisions

| State | Editable Pix revision |
| --- | --- |
| Illustrated catalogue | 390 px (ref-86975b22) · 1440 px (ref-ad512bd1) |
| Resume a saved draft | List (ref-a5f59e15) · Estimate (ref-b486918b) |
| Demo bank checkpoints | Submitted (ref-18c3ea03) · Verified (ref-94602140) · Purchased (ref-37829b39) |
| Possession and recovery | Offer ready (ref-a3fd5089) · Offer unavailable (ref-06665b82) |
| Firm offer and explicit acceptance | 390 px (ref-20b17604) · 1440 px (ref-312197b1) |
| Agreement | Accepted state (ref-a15099b2) · SP-16 A4 design reference (ref-459d50bf) |

The mobile catalogue is the end-to-end click-through entry. Desktop illustrations show the wide layouts of the catalogue and offer; intermediate states reuse mobile content blocks at desktop widths. The unavailable frame is a separate reference for server-driven errors. The SP-16 frame is a design reference, not evidence of a tested printer or of SP-16 advancing. SP-13 owns detailed Activity and receipt screens.

## Server-driven state and actions

| Server condition | Visible behavior |
| --- | --- |
| `GET /api/equipment` | Render the returned eligible items, acquisition cost and local generated raster. The saved-drafts link never creates a record. Create a draft with `POST /api/murabaha/drafts` and `{itemId}`; open only the returned reference. |
| `GET /api/murabaha/drafts` and `GET /api/murabaha/drafts/{reference}` | List and reopen owner-scoped records. Render estimate from `item.costFils`, `item.profitFils`, `totalFils`, `feeFils`, `upfrontFils` and `installmentsFils`; do not show firm dates at this stage. |
| `draft` | Customer action: Submit application. `POST /api/murabaha/drafts/{reference}/actions` with `{action: "submitted"}`. |
| `submitted` / `verified` / `supplier_purchased` | No advancing customer action. In the separate Demo-only Simulated bank actions section, show only the allowed action: `verified` / `supplier_purchased` / `possession_recorded`, respectively. Render ordered saved events and actor labels (Customer for creation/submission; Simulated bank for the three bank events), in UAE time. |
| `possession_recorded` + usable firm offer | Show Review firm offer; no bank actions. Read a persisted firm offer; opening it or going back creates no agreement. Show asset, exact version, acquisition cost, permitted expense, fixed markup, total, upfront, start, expiry and all due dates and amounts. No interest language. |
| Version-bound acceptance | POST only `offerVersion` of the displayed offer, not browser-computed terms. Keep the button disabled pending response. On success, use the returned stable reference and approved version to load the immutable owner-scoped agreement. Reopen it from Agreements or Activity. The associated single sale event is not a deposit transaction. |
| Unavailable, expired, superseded or uncertain | Hide or disable acceptance pending a fresh read. Restore status from the API; if acceptance already persisted, open the existing agreement. If a replacement is available, require review and explicit acceptance of that version. Never silently retry with a new version or expose reissue unless the service supports it. |

**Implementation boundary:** source inspection confirmed checkout routes for catalogue, drafts and ordered actions in `equipment.go`, plus current UI behavior in `equipment_views.js`. The offer and agreement routes and their payloads are the upstream SP-11 target contract from `requirements.md`, not verified in this checkout. Use the merged service names and fields when available (`GET …/offer`, `POST …/offer/accept`, `GET /api/murabaha/agreements[/{reference}]` or actual equivalents). Do not implement browser-side deal state, demo debit, mock endpoints, or direct database edits. Treat foreign and missing records alike. On `401`, clear protected UI and ask the customer to sign in again. On a stale mutation or lost response, reload persisted state before another mutation; for a possibly saved draft, inspect the saved list before creating another.

## Responsive, accessible behavior

- At 390 CSS px use 24 px gutters and a single scrollable reading order. Put dates, all costs, all installments and the consent notice before acceptance. At 1440 CSS px use a centered content area up to 1248 px, with artwork/terms on the left and product/schedule on the right. Collapse when columns cannot fit their content without overflow (approximately 960 CSS px). The single-column status and recovery blocks can sit in a readable centered column on desktop.
- Preserve the 3:2 left artwork region and show the laptop, charger and cable. Use alt text “Work laptop with its charger and cable.” An unavailable asset falls back to product text, with the action still available. Use Ink, Mint for the customer’s primary action, and an amber heading plus neutral surface for demo bank actions; never rely on color alone.
- Render costs as label/value pairs and installment dates/amounts as semantic rows, not space-padded text. Format integer fils to two AED decimals. Preserve date-only values without timezone shifting; use UAE time for event, acceptance and expiry timestamps. Wrap long references without losing the full value or requiring horizontal scroll. Aim for at least 44 px interactive targets and a visible keyboard focus ring.
- Loading: show a status message, no actionable stale terms. Empty catalogue and empty drafts are distinct from errors. On a read failure offer Retry/Back and use a live announcement; on navigation or a successful state change focus the new heading. For pending mutations label the action, suppress repeats, announce success or failure and never optimistically advance.
- QA owns browser verification, keyboard traversal, print checks, both live framing policies, the tested SHA and the visible Center walkthrough. The preview configuration allows only the exact Center origin ``; otherwise keep `frame-ancestors 'none'`. No CORS exception. See `qa-scenario-plan.md` for the cases.

## Design checks

Inspected saved Pix renders for catalogue, draft, simulator checkpoints, offer-ready, offer-unavailable, firm offer at both reference widths, and accepted status. Corrected clipped button backgrounds and checked the resulting renders. Pix reported font substitution; the PNGs are design evidence, not browser screenshots. No product code, live API, print, header, Center iframe or Desktop walkthrough check was performed in this designer stage.
