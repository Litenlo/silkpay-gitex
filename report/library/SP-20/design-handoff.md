# SP-20 · Saved recipients — design handoff

**Scope:** SilkPay Personal → Home → Saved recipients. Directory management only; entries are not transfer destinations. Keep the existing own-account transfer flow and ledger unchanged. Use synthetic examples only: `Omar Saleh` → `Omar · Demo supplier`, reference `DEMO-OMAR01`.

## Behavior and API

| State or action | Implementation |
| --- | --- |
| Open or reload | `GET /api/recipients` for the signed-in user. Use returned active `{id,name,reference}` records as the source of truth. Show loading, populated, confirmed-empty, or unavailable with Retry; failure is not empty. Reopen the directory route on reload; a fresh GET should reproduce the persisted state without replaying the success announcement. |
| Add | `POST /api/recipients` with `{name,reference}`. On success, show the saved row with normalized reference and announce “Recipient saved.” |
| Edit name | `PATCH /api/recipients/{id}` with `{name}` only. Show the reference as read-only text. On success, show the updated name and announce “Recipient name updated.” |
| Archive | Open a confirmation with name and reference; explain that removal from the directory moves no money. Cancel makes no request. Confirm uses `DELETE /api/recipients/{id}`; remove the row only after confirmed success, announce “Recipient archived,” and show empty state if it was the last row. |

Trim names, require 1–80 Unicode characters, with no line breaks or hidden formatting characters. References are normalized by the server; the canonical value is `DEMO-` followed by 1–24 ASCII letters or digits. Keep input values on validation or recoverable request errors, associate inline errors with their fields, and leave server validation authoritative. Keep mutations single-flight and preserve the last confirmed list on error. If a mutation outcome is unknown, re-read the directory before offering another write; don't blindly repeat a create. For a stale or missing row, refresh and explain that the record is no longer available. If the session expires, use the existing sign-in flow. Render name and reference as text, not markup.

## Responsive and keyboard behavior

- The 390 px layout uses a single column with 24 px side insets. Stack row identity above actions and allow actions to wrap on narrow widths. Use at least 44 px interactive targets. Wrap long names and references without horizontal scrolling; let content grow rather than clipping at the sample artboard height.
- At 1440 px, use the existing page shell and an inline name/reference/action row. Keep forms in a readable single column and center the archive dialog with a viewport-constrained width, scrollable at short heights. Treat the Pix follow-up screens as state samples: retain Home, Add, and directory explanatory copy after mutations even where a state sample omits them.
- On opening Add or Edit, focus Name. Tab follows visible order; use native controls and a visible mint focus ring. On invalid submission, focus the first invalid field. On Cancel, restore focus to the opening action. On add/edit success, focus the affected row heading and announce the outcome in a polite status region.
- In archive confirmation, focus **Cancel** first. Keep Tab and Shift+Tab inside the modal, make underlying content inert, and let Escape cancel before confirmation. On cancel, return focus to the same row's Archive trigger. After success, focus the next row (previous if it was last in the list), or Add recipient when the directory becomes empty.

## Verification and ownership

The editable screens are in the existing SilkPay Personal master, on **Home and Accounts**. See `pix-revisions.md` for the pinned frames. The prototype uses sample values and simulated state transitions; it does not call the API. Visually reviewed the 390 px states and 1440 px directory, and checked nested Auto Layout in the add form. Corrected and rechecked the Cancel label alignment on the initial archive confirmation. No overflow, clipping, collision, or alignment findings remained in the reviewed renders. Pix reported font substitution; use the existing application typography in development. The two PNGs are Pix renders, not runtime screenshots. No new illustration was needed for this directory.

SP-18 supplied prior API/SQLite evidence; it does not verify this UI. Development must integrate the real local Go/SQLite application. QA owns the runtime walkthrough: add → reload → rename → reload → cancel archive (no change) → confirm archive → reload (still absent), using synthetic data, including keyboard focus/restoration at 390 and 1440 px. Confirm the own-account transfer flow stays unchanged. On the tested build, verify that `SILKPAY_FRAME_ANCESTOR` permits `` only for that exact value and that the default response keeps `frame-ancestors 'none'`. No SP-20 runtime or header checks were run by design.
