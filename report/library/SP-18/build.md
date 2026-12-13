# SP-18 — Persist the customer’s saved recipients

**Tested local commit:** `2e745e237c8afcc6f76631f3a3af9129ad52805d`
**Author and committer:** Project author. No push was performed.

## Delivered

- The signed-in **Recipients** tab lists the customer’s active synthetic recipients and supports adding, renaming, and archiving with explicit confirmation. Saved recipients are directory metadata only, not transfer destinations.
- `GET /api/recipients` returns an array of active `{id,name,reference}` records. `POST /api/recipients` accepts `{name,reference}` and returns the created record (201). `PATCH /api/recipients/{id}` accepts `{name}` and returns the renamed record with the same ID and reference (200). `DELETE /api/recipients/{id}` archives the record (204); missing, archived and cross-owner records return 404. All routes require an authenticated session. Names are trimmed and limited to 80 Unicode characters without embedded line breaks or hidden formatting. Synthetic references are normalized to `DEMO-` followed by 1–24 ASCII letters or digits.
- SQLite schema version 5 adds only the owner-scoped directory and its index. Directory writes never modify accounts, activity, ledger legs or transfer quotes. The Go service embeds the recipient UI on the same origin and retains its `PORT`, `SILKPAY_DB` and `SILKPAY_SHA` configuration.

## Verification

| Check | Observed outcome |
| --- | --- |
| Full Go suite from an isolated archive of the commit | Passed. Tests exercised SQLite reopen, stable IDs, persistent archives, Amina/Omar isolation, unauthorized and cross-origin rejection, input validation, and zero ledger entries with unchanged balances. See `go-tests.md`. |
| Static checks and build | Go formatting, vet, module verification, JavaScript syntax checks, staged whitespace check and Go build passed. An unrelated working-tree edit to `views.js` was not included; committed source was exported and tested separately. |
| Live `/health` on loopback | Returned `status: ok` with the full tested SHA from the configured binary and disposable SQLite instance. |
| Desktop browser, 719 × 986 CSS px at DPR 1.75 | Amina signed in, opened the empty directory, added a synthetic recipient, renamed it with the reference unchanged, confirmed archive, saw the empty directory again and signed out. The attached screenshot shows the renamed record. |
| Read-only inspection of the browser’s SQLite database | Retained one archived recipient, zero activity, ledger or quote rows, and unchanged balances of 750000, 200000 and 100000 fils. See `sqlite-evidence.json`. |

The disposable loopback service was stopped and its database and credential fixture removed. No live preview remains. The full demo walkthrough is QA-owned and was not part of this development check.
