# SP-22 — Reconciliation and acceptance scenarios

These checks are planned, not executed. Use the real local Go HTTP API and a disposable SQLite database with synthetic customers. Record the tested local commit and verify the running SHA via `/health`. Do not include credentials or session material in evidence.

## Reference reconciliation

Control the service clock so November and December 2026 are selectable, for example 9 December 2026 Dubai time. In November, use the production posting path where available (or seed equivalent posted rows for service tests and disclose that limitation). Start from the SP-01 opening balances. Record the actual stable references returned by the service; the labels below are aliases.

| UAE posting date | Alias | Transfer | Amina Current | Amina Savings | Omar Current |
| --- | --- | --- | ---: | ---: | ---: |
| 1 Nov | T1 | Amina Current → Amina Savings, AED 250.00 | −25,000 fils | +25,000 fils | — |
| 10 Nov | T2 | Amina Current → Omar Current, AED 125.50 | −12,550 fils | — | +12,550 fils |
| 30 Nov | T3 | Omar Current → Amina Current, AED 75.25 | +7,525 fils | — | −7,525 fils |

Filter both of Amina's statements to 1–30 November with direction and search cleared. Exclude the matching T1 debit and credit from the gross totals; the external credit T3 and debit T2 reconcile to **Income AED 75.25, Outgoings AED 125.50, Net movement −AED 50.25, count 2**. The sum of all signed legs, including T1, is also −5,025 fils. Omar's separate statement reconciles to **Income AED 125.50, Outgoings AED 75.25, Net movement +AED 50.25, count 2**. Keep October empty for the visible walkthrough.

| ID | Exercise | Verification |
| --- | --- | --- |
| M01 | Select November as Amina and compare API payload, visible totals and both filtered statements. Repeat separately as Omar; replay T2 confirmation. | Values and counts match the fixture exactly; statement legs and transfer references remain correct. No T1 inflation, duplicate counts, or data from the other customer's unrelated accounts. Record the reconciliation and references. |
| M02 | Use timestamps immediately before, at and after Dubai month boundaries, including a Dubai midnight that is 20:00 UTC the previous day. Test a February with 29 days, and default month when Dubai has crossed midnight but UTC has not. | The first instant of the month is included; first instant of the next month is excluded and counted in that next month only. Inclusive response date bounds match statement filters. Default is the service's Dubai month. |
| M03 | Test no posted records, only an internal transfer, and a month with equal nonzero external credit and debit. Include opening balances, unposted transfers and accepted murabaha in independent fixtures. | Truly empty and internal-only months have zero totals/count and a meaningful empty message with the exclusion explanation. Equal external flows have zero net but neither zero count nor empty copy. Non-deposit/unposted events are excluded. |
| M04 | Request missing, invalid, duplicate and future `month`; try unauthenticated access, simulated storage failure and an out-of-range aggregation. Rapidly switch months with delayed responses, then retry a failed month. | Validation returns 400, unauthenticated read returns 401, and failures do not display zeros or rounded totals as success. Late responses do not replace the selected month; retry preserves the selection. |
| M05 | In Desktop Chromium at 390 × 844 and 1440 × 900 CSS px, open November, switch to empty October and back. Use pointer/touch and keyboard, and round-trip to a filtered statement. | Inspect both widths for totals, explanatory text, genuine empty state, visible focus and no horizontal page scroll. Selection and correct amounts survive return. Capture separate populated and empty evidence at each width with actual viewport/DPR. |
| M06 | On the exact tested build, capture the live shell `Content-Security-Policy` header with `SILKPAY_FRAME_ANCESTOR` unset, set exactly to ``, and set to a near miss (for example `` or a trailing slash). | Unset and non-exact settings return `frame-ancestors 'none'`; only the exact setting returns `frame-ancestors `, with no extra ancestor or conflicting framing policy. Save both required header values and the tested SHA. |

**QA-owned Desktop walkthrough:** Sign in as Amina in the controlled synthetic fixture → open Monthly insights → select November and show the three totals and own-account exclusion → open Current and Savings statements for the same dates, showing T1's matching legs and the external totals → return to November → select empty October and show zeros plus the empty message → sign out. Rehearse on the running build in Desktop, include the actual preview URL and evidence in the QA result, and distinguish passed, failed, blocked and not-run checks. Center opens its actual iframe after submission; do not report a direct preview rehearsal as a verified Center iframe run.
