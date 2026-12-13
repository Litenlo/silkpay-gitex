# SP-26 — Financing payments development handoff

**Tested commit:** `174bfd0505a14c28b5cd4b3f113b09e634b599c8` (Project author, author and committer; local only).

**Fresh synthetic preview:** [SilkPay Personal](/) · [Build SHA](/health). This preview has its own fresh SQLite database; browser verification ran against a separate disposable fixture.

QA reproduced the lost payments origin on `2898b51`. The current checkout already carries `via=payments` on both the printable agreement and its Back to agreement link, so no production rewrite was needed. This commit replaces the prior regression’s direct navigation shortcut with clicks through the full customer path and assertions for the URL, selected agreement, remaining amount, and focus restoration at both widths.

| Check | Observed result |
| --- | --- |
| Go tests, vet, module verification and build | Passed. The initial build could not obtain VCS status due to Git ownership; scoping trust to this checkout for the build resolved it. The embedded build revision and live `/health` matched the commit; tracked source was clean. |
| JavaScript syntax and commit whitespace | Passed. |
| Chromium 1440 × 900 CSS px, DPR 1 | Empty state and agreement selection exercised on fresh data. Four upcoming instalments, AED 4,400.00, next due date matches API, aligned columns and no horizontal overflow. Payments → matching agreement → printable agreement → Back to agreement → Back to financing payments restored the same agreement and focused its Open agreement link. |
| Chromium 390 × 844 CSS px, DPR 1 | After one synthetic settlement and Refresh: AED 3,300.00, 1 of 4 settled, next due date matches the second API item, stacked rows and no horizontal overflow. Same print round trip restored the selection and focus. |
| Agreement and edge states | Offer payload unchanged, print excludes settlement metadata, fully settled shows AED 0.00 and no upcoming date, and missing-reference Retry stays on the requested reference. |
| Live framing response headers | Unset ancestor blocked all framing; exact Center opt-in permitted only ``. The formal Desktop walkthrough and Center iframe acceptance remain with QA. |

[Browser assertions and settlement totals](developer-runtime.json) · [Preview and header evidence](developer-preview.json) · [Upcoming at 1440 px](developer-upcoming-1440.png) · [Settled at 390 px](developer-settled-390.png) · [Editable Pix handoff](design-handoff.md)
