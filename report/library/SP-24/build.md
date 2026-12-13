# SP-24 — Accepted agreement archive

**Tested commit:** `55b29d7ca65ef3349d8c34333410f6533036ab59`. Authored and committed locally by Project author; not pushed.

[Fresh synthetic QA preview](/) · [Build identity](/health) · [Pinned Pix designs and print reference](design-handoff.md)

Financing now links to an owner-scoped Agreement archive. Each accepted row shows the asset, exact reference, saved offer version and UAE acceptance date. The archive opens the saved snapshot by reference, reuses the existing A4 renderer, and restores focus to the selected row on return. The separate payments chooser and Activity routes remain available. No financial write is initiated by archive or print navigation.

| Check | Observed result |
| --- | --- |
| Go tests (`test -count=1 ./...`), vet, JavaScript syntax, staged whitespace | Passed. The existing Go lifecycle test also covers owner filtering, foreign-reference rejection and unchanged saved terms after reopening SQLite. |
| Chromium 390 × 844 and 1440 × 900 at DPR 1 | Empty state before acceptance; populated archive showed the saved reference, version and acceptance timestamp. The mobile action was at least 48 CSS px high; the desktop row had three columns. Neither viewport showed horizontal page overflow. |
| Keyboard and exact saved print | Enter on the row moved focus to the agreement heading; returning from the print route and then from the agreement restored focus to the same row. Chromium produced a PDF with an A4 MediaBox using the existing stylesheet. |
| Later offer on a separate draft | The new offer was issued later and stayed out of the archive while unaccepted. The first agreement API response and rendered printable text were identical before and after. |
| Live framing policy | `/health` matched the tested SHA on each instance. Default and `` returned `frame-ancestors 'none'`; the exact opt-in returned only ``. |

[Browser assertions](developer-runtime.json) · [Framing headers](developer-preview.json) · [Empty at 390 px](developer-empty-390.png) · [Archive at 390 px](developer-archive-390.png) · [Archive at 1440 px](developer-archive-1440.png) · [Print route at 390 px](developer-print-390.png)

The browser run used a disposable synthetic SQLite database separate from the fresh handoff preview. The interactive OS print dialog and the Center iframe walkthrough were not exercised in this development run; QA owns those checks.
