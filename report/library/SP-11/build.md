# SP-11 — Versioned murabaha offer and agreement

**Tested local commit:** `d5161e03dfdb9b8870c6242b3a8b66c6ce3d4cf5`
**Author and committer:** Project author. No push.

## Delivered

- Possession recorded against a draft issues version 1 in the same transaction. `GET /api/murabaha/drafts/{reference}/offer` reads without reissuing. `POST .../offer/issue` uses server-only terms and issues a version for an eligible legacy draft or replaces an unavailable offer; an available version is returned unchanged. Offers expire after 24 hours. Nonzero permitted expense is disabled in this demo.
- SQLite schema v6 saves immutable offer terms, referenced possession, installment dates and exact integer fils. Month-end due dates clamp using the original UAE start day; remainder fils go to the earliest installments. The snapshot is independent of later catalogue prices.
- `POST .../offer/accept` accepts only `{offerVersion}`. It records one Active agreement and one customer Activity event in a transaction. A successful replay returns the original reference, timestamp and exact snapshot, even after expiry. Stale known versions receive a reason; anonymous access is denied and another owner's records are not disclosed. No deposit balance or account ledger leg is written.
- `GET /api/murabaha/agreements` and `GET /api/murabaha/agreements/{reference}` are owner-only. The Agreements screen, Activity link and printable view use the accepted snapshot. No caller-supplied terms or version are used for print.

## Verification

| Check | Observed outcome |
| --- | --- |
| Full Go suite on product files matching the commit | Passed: possession gate, stable review, expired/superseded/withdrawn versions, invalid terms and caller overrides, concurrent and late replay, owner isolation, rollback, and snapshot persistence after catalogue change and restart. Both month-end vectors and exact remainder amounts passed. See `go-tests.md`. |
| Source and build checks | Go formatting, vet, module verification, JavaScript syntax checks, staged whitespace check and Go build passed. The loopback `/health` returned `ok` and the exact configured commit SHA. |
| Live synthetic API | Before possession, offer state was `awaiting_possession`; after review and before acceptance, the raw Activity response was `[]`. After browser acceptance, replay returned 200 with the same reference and one AED 4,400.00 Activity event with no debit direction; Amina’s total remained AED 9,500.00. See `agreement-api.json`. The initial script miscounted the PowerShell representation of an empty array; the raw response check corrected the assertion. |
| Desktop browser: 719 × 986 CSS px, DPR 1.75 | Amina reviewed v1 and its four dated installments, accepted it, and saw the same reference and terms in the agreement and printable view. Activity showed one sale event with a matching agreement link. The first Activity-detail attempt returned to sign-in; the link check passed after signing in again. See `sp11-agreement-view.png`. |

The printable page was inspected on-screen and its print button was invoked; the embedded browser did not expose a native print preview, so paper pagination was not verified. No physical print or PDF was produced. The disposable service, database and credential fixture were removed. The full demo walkthrough stays with QA.
