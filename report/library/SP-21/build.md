# SP-21 — Monthly account insights

**Tested commit:** `3e63d8e5394b174eaa7fd1b764d590c1af4f22d0`
**Author and committer:** Project author. Local commit only; no push.

The signed-in account statement links to **Monthly insights**, where customers can choose a UAE calendar month and see incoming, outgoing, and signed net AED amounts. `GET /api/accounts/{id}/insights?month=YYYY-MM` returns `accountId`, `accountName`, `currency: AED`, `month`, and `incomingFils`, `outgoingFils`, and `netFils` as JSON integers. Omitting `month` selects the current UAE month. Invalid or repeated months return 400 for an owned account, anonymous requests return 401, and unknown or cross-owner accounts return 404.

The read-only query counts posted transfer legs from SQLite using the inclusive UAE month start and exclusive next UAE month start. An own-account transfer contributes an outgoing leg to the source and an incoming leg to the destination, not both to either account. Opening balances, unconfirmed quotes, and non-cash agreements are excluded. No schema migration is needed.

| Check | Observed result |
| --- | --- |
| Full Go integration and regression suite from the archived commit | Passed: leap-February UAE midnight boundaries, December-to-January default month selection, debit and credit, owned-account transfer legs, empty months, missing and unposted movements, input validation, and Amina/Omar isolation. See `go-tests.md`. |
| Source and binary checks | Go formatting, vet, module verification, changed JavaScript syntax checks, staged whitespace check, and Go build passed. The first focused test invocation failed before running because the Windows wrapper split the regex at a pipe; the corrected invocation and the full archived suite passed. |
| Live health and posting check | The initial startup probe did not return the expected SHA; follow-up requests on both loopback hostnames returned `ok` and the exact SHA. An unconfirmed AED 125.50 quote left monthly totals at zero. After confirmation, Current showed 12550 outgoing and -12550 net fils; Savings showed 12550 incoming and 12550 net fils. The empty month returned three zeros. See `insights-api.json`. |
| Desktop browser at 719 × 986 CSS px, DPR 1.75 | Amina signed in, opened Everyday Current’s monthly insights from the statement, saw AED 0.00 incoming, AED 125.50 outgoing, and −AED 125.50 net, then selected 2000-01 and saw three zero totals and the empty-state message. Sign-out passed. See `sp21-monthly-insights.png`. |

All financial actions were confined to the disposable synthetic local app. The service, database, and credential fixture were removed. The full demo walkthrough remains with QA.
