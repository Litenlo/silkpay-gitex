# SP-23 · Account nicknames — design handoff

Use the existing SilkPay Personal account detail and Home shells. The editable frames are state examples, not replacements for Home navigation, statements, or activity. Place **Edit nickname** below the account heading and its separately labeled stable account ID. Display the committed nickname when set, otherwise the original account label. Apply this consistently on Home, Accounts, and detail; show the ID with either label, and resolve routes and writes by ID. Keep balance, account activity, transfer selection and history, and saved receipts unchanged. The synthetic example changes Everyday Current to Daily spending for SP-A-CUR; Savings stays unchanged.

## Editor states

| State | Behavior |
| --- | --- |
| Open | Inline single-field editor. Focus Nickname. Use the current override or an empty value; the populated first-edit frame shows a draft already typed. Show the original account label as separate reference text and the 32-character hint. |
| Save | Enter or Save commits the validated draft. Preserve the committed heading until the service confirms success. On success use the returned canonical nickname, update account data on every scoped view, announce “Nickname saved.” and return focus to Edit nickname. |
| Cancel | Discard the draft without a write and return focus to Edit nickname. |
| Reset | Show the separate “Reset to original label” action only when a committed nickname exists. It restores the original label and does not confirm or submit draft text. On success announce “Original label restored.” and return focus to Edit nickname. Reset is explicit and reversible by editing again; no modal is needed. |
| Validation | Keep the draft; use a field-level message and focus Nickname. Associate the hint and error with the input and mark invalid state. Copy: “Enter a nickname before saving.” / “Use 32 characters or fewer.” / “Use a single line without control characters.” Blank Save is not Reset. |
| Pending or failed | Announce “Saving nickname…” or “Restoring original label…” and prevent duplicate changes. On failure keep the committed label, preserve the unapplied draft, explain that the write could not be confirmed, and offer Retry for the same action. Re-read on an ambiguous outcome as needed. Clear protected UI and return to sign-in for expired sessions; ignore obsolete responses. |

## Integration and accessibility

- Use the real authenticated Go/SQLite application. Proposed write: `PATCH /api/accounts/{id}/nickname` with exactly `{nickname: string}` to save or `{nickname: null}` to reset. Keep `name` as the original label; expose nullable `nickname` in list/detail and use the server response as the source of truth. Resolve ownership in the server and keep preference writes separate from financial records. See [requirements.md](requirements.md) for errors, read semantics and persistence.
- Validate 1–32 Unicode code points after trimming Unicode whitespace, including NBSP. Preserve internal spaces, case, diacritics, and ordinary RTL letters. Reject pasted tabs/newlines, line/paragraph separators and forbidden controls, including explicit bidi formatting controls, rather than silently truncating or normalizing them away. Do not rely on UTF-16 `maxlength`; keep the server authoritative. Render as plain text, preserving intended internal spacing on the visible label, and isolate dynamic RTL text from adjacent UI.
- At 390 px use 24 px page insets, a full-width inline form and 44 px minimum hit targets. At 1440 px use the existing shell and a left-aligned editor up to 552 px wide. Keep field → Save → Cancel → Reset order; allow the Save/Cancel row to stack where it no longer fits. Keep the page scrollable when the soft keyboard is open; avoid fixed overlays and fixed editor heights. Reflow long labels independently of the ID and balance. Use a visible focus outline and polite save/reset status. The states without surrounding activity in Pix are focused examples; preserve it in the application.

## Verification boundaries

All seven pinned Pix states were visually reviewed for text, hierarchy and focus styling. The first-edit layout was read back with its named nested Auto Layout frames and controls. No Pix overflow, clipping, alignment, or rendering findings were reported in the final renders. The connected mobile prototype uses hard-coded states; validation is a separately pinned reference, not actual input processing. The PNGs are Pix renders, not application screenshots.

QA owns the live checks in [acceptance-scenarios.md](acceptance-scenarios.md), including the 1/32/33-code-point cases, whitespace, account ownership, reload/re-login/restart on SQLite, mobile keyboard focus, and exact Center framing headers. Use synthetic data only, record the tested SHA, and distinguish desktop keyboard evidence from a real soft-keyboard check. No application, persistence, keyboard interaction, or header checks ran in this design stage.
