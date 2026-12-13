# SP-38 · Help with a financing agreement

**Master:** SilkPay Personal (SP-02), page **Agreement and Activity**. The handoff uses editable text, shapes and nested Auto Layout frames in the existing file. These are task-focused banking screens; no new illustration is needed. SP-16 retains ownership of the printable agreement, and SP-13 retains activity and receipt scope. A servicing reference is not a payment receipt.

## Pinned editable frames

| Frame | State |
| --- | --- |
| Accepted agreement · EN · 390 (ref-bdf9ecb1) | Entry from the signed-in customer’s accepted agreement, without replacing the print action. |
| Financing payments · EN · 1440 (ref-9a87548f) | Entry from the same agreement’s instalment schedule, distinct from payment actions. |
| Choose a topic · EN · 1440 (ref-3486250c) | Agreement context, topic selector and empty history. |
| Required topic and keyboard focus · EN · 390 (ref-142c4ce9) | Blank submit: focus ring, inline error and unchanged history. |
| Reopened saved request · FR · 390 (ref-4292d124) | Stable reference, accepted version, Submitted and Replied events, and the synthetic reply. |

An optional editable Arabic composition (ref-9cfd0275) shows the intended RTL structure but is **not** a rendering reference: the hosted Pix renderer did not render the Arabic glyphs correctly and the edit tool rejected the project Arabic font name. Use the Arabic copy in `servicing-strings.md` and the logical layout rules below, not rasterized text from that draft.

## Interaction and state rules

- **Entry and return:** Place the same “Financing help” action on both the accepted agreement and the payments screen. Both open `#agreements/{agreementReference}/servicing`, scoped to the signed-in owner and the accepted version. Carry a known entry point for Back; on a direct visit with no origin, fall back to the accepted agreement. Reload the servicing route from the server, not from client-only history. For a session expiry, return to sign-in; show no request data for an unavailable agreement. Never persist another customer’s data in browser storage.
- **Ready / empty:** Show agreement reference and version above the form. Use a native required select with a visible label and an empty placeholder. The three allowed values are `statement`, `schedule` and `agreement`. No free-text or attachment input. Show the synthetic-only notice before the field. Use the empty message only after a successful history read that returns zero rows; do not use it as a substitute for loading or error feedback.
- **Invalid:** Block sending, show a localized inline error under the select, associate it with the field and mark the field invalid. Focus the select without forcing the mobile picker to open or scrolling it under a sticky region. Clear the error on a valid choice. Use both the error text and a visible focus outline, not color alone.
- **Sending / retry:** Disable duplicate sends and announce the pending status without shifting layout. On a definitive rejection, keep the topic and give the customer a clear recovery path. If the server result cannot be confirmed, offer Retry and reuse the exact topic, accepted version and submission key; do not create a second request. Do not show success until the server confirms the saved record.
- **Saved / reopened:** Announce the confirmed save once, reset the form, and show the returned record at the top of history. Display topic, copyable reference, accepted offer version, and the ordered Submitted → Replied timeline with Dubai dates and times. Label the reply as synthetic; no payment, schedule or agreement terms change. After reload, recover the same record and events from SP-37’s persisted history. The history-state mock isolates a saved record for review; it does not require a separate persistence model or an extra POST. If using an in-page “New request” shortcut, move focus to the topic select without losing existing history.
- **Responsive and keyboard:** At desktop width keep the form and history side by side when space permits; align tops and keep visual and DOM reading order consistent (form first). Stack at mobile widths with 24 px gutters at 390 px and shrink gutters on narrower screens. Keep at least 44 px controls, allow longer FR/AR text to wrap, and let panels grow vertically. Tab through Back → topic → Send/Retry → any history action. Keep focus visible after validation, progress and retry. Use logical start/end alignment in RTL and isolate machine references and UTC offsets LTR; avoid clipping long identifiers or splitting them in copied text. Native picker behavior, live announcements and persistence are implementation and QA checks, not Pix capabilities.

## Evidence and remaining checks

The pinned desktop form, both entry frames, mobile validation and French history were reviewed as Pix renders. `validation-focus-390.png` and `history-fr-390.png` record the two mobile states. The French render reported font substitution, but the visible headings, reference, timeline and reply fit the 390 px frame. The Arabic draft is excluded from visual sign-off; the EN/AR/FR copy is supplied independently. Prototype navigation illustrates transitions; it does not submit requests or demonstrate reload behavior.

Development should reuse the existing SP-37 Go/SQLite servicing endpoint and SP-30 translations rather than introducing mock data or a second path. QA owns live checks and the Center walkthrough: both entries, blank submit with mobile keyboard focus, one synthetic request and its unchanged reference after reload, safe retry, ownership, all locales, and framing headers on the exact tested build. The Center origin `` is permitted only when `SILKPAY_FRAME_ANCESTOR` exactly matches it; otherwise retain `frame-ancestors 'none'`. No live application, browser keyboard, database, headers or walkthrough checks were run in this designer stage.
