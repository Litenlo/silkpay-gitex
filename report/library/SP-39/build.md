# SP-39 — Development rework: saved draft and plan selectors

- Tested commit: `aec79cad013ce83caadcfd47b742a02157cdb22f`, authored and committed locally by Project author. No push.
- [Fresh synthetic QA preview](/) · [health](/health). Developer replay used a separate SQLite database.

## Fixes

- The draft heading uses the shared French and Arabic catalogue entries. French now displays `Brouillon d’estimation de mourabaha`, including after opening the saved draft and reloading. English remains `Murabaha draft estimate`.
- Native radios keep the same group and behavior. The `data-testid` values are now `equipment-plan-select-standard` and `equipment-plan-select-extended`. Use the latter for six instalments in the ID-only Center walkthrough; no positional selector is needed.
- Calculation, draft persistence and database behavior are unchanged. The existing [design handoff](design-handoff.md) and [acceptance scenarios](acceptance-scenarios.md) still apply.

## Checks on this revision

- Go test suite (uncached), vet, module verification, build, JavaScript syntax and Git whitespace checks passed.
- [Chromium assertions](rework-developer-runtime.json) verified one match per selector, selected `extended` through its ID alone, preserved the selection while switching to Arabic and French, and observed no draft POST before explicit save. One save created one draft and one `created` event. The six instalments totalled 440,000 fils, with no account balance change. The replay reopened the same reference from Saved drafts using Enter, reloaded, verified the French heading and plan, and checked Arabic and English heading copy. An initial replay's pointer click did not reopen the row; the keyboard rerun verified reopening and reload. The Center walkthrough is still QA-owned.
- Visually inspected the reloaded French draft at [390 CSS px](rework-developer-fr-draft-390.png) and [1440 CSS px](rework-developer-fr-draft-1440.png), DPR 1. The full heading, draft reference and six-instalment label were visible without clipping.
- [Live framing headers](rework-developer-frames.json) showed `frame-ancestors 'none'` without opt-in and with a trailing-slash near miss, and only `` with exact opt-in. Every checked instance reported the tested SHA. The post-submission Center iframe was not exercised in this development stage.
