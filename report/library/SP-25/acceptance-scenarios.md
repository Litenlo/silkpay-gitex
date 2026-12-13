# SP-25 — Settlement acceptance scenarios

Planned checks, not results. Use the real Go application and a disposable synthetic SQLite database. Record the tested local commit and match it to the running `/health` SHA. Use private synthetic login fixtures and keep credentials and session material out of evidence.

## Reconciliation fixture

Accept the SP-01 Work Laptop Kit agreement as Amina using a controlled 31 January 2027 Dubai start date. Verify four saved rows of 110,000 fils (AED 1,100.00) due 28 February, 31 March, 30 April and 31 May 2027. Before each settlement comparison, capture the accepted schedule and version, balances, statement rows and acceptance-event count. Use the local runner with distinct event references `DEMO-SET-001` through `DEMO-SET-004`.

| Step | Expected rows | Scheduled fils | Settled fils | Remaining fils |
| --- | ---: | ---: | ---: | ---: |
| Before recording any settlement | 0 | 440000 | 0 | 440000 |
| Record sequence 1 | 1 | 440000 | 110000 | 330000 |
| Replay the same event; retry with a different reference for sequence 1 | 1 | 440000 | 110000 | 330000 |
| Record sequences 2, 3 and 4 | 4 | 440000 | 440000 | 0 |

## Checks

| ID | Exercise | Expected result |
| --- | --- | --- |
| S01 | Compare the authenticated agreement UI and API before and after the fixture steps. | Per-row dates and amounts match the saved schedule, and totals match the fixture. Settlement reference/time are visible only on settled rows. Agreement version and original terms, printable terms where available, deposit balances, statement rows and acceptance-event count are unchanged. |
| S02 | Replay the first event with the same target. Send a different event for sequence 1 and reuse the first reference for another sequence or agreement. Exercise concurrent identical and competing delivery on fresh targets. | Exact replay returns the original record and timestamp; conflicts leave that record unchanged. Only one row is committed per sequence, and the reference cannot be reassigned. |
| S03 | Record against a draft, unknown reference, missing sequence, or an invalid amount/currency if supported by the runner. Force a write failure using a disposable fixture. | All rejected or failed events leave no settlement row and no amount change. An unavailable read is not reported as zero remaining. |
| S04 | Sign in as Omar; compare Amina's reference with a nonexistent agreement. Then sign out and retry. Verify the customer session has no event recording capability. | Both protected unknown/foreign reads return the same generic 404; signed-out request returns 401. Omar sees no Amina agreement, totals or settlement references and cannot record a settlement. |
| S05 | Reload and restart the same binary against the same database after one settlement, without reseeding. Replay the event after restart and then settle the remaining rows. | The same saved reference, timestamp, schedule and AED 3,300.00 remaining persist. Completion shows AED 0.00 remaining while the accepted agreement status and terms stay intact. |
| S06 | Exercise an unpaid instalment before and on its UAE due date with a browser timezone different from Dubai. In an independent fixture, verify a non-even integer-fils schedule and an out-of-order synthetic settlement. | Only the time-derived label changes at the date boundary. The original due date remains visible. Remaining amounts use the actual saved rows rather than an equal-installment estimate or the count settled. |

**QA-owned Desktop walkthrough:** Open Amina's accepted agreement and show the four upcoming instalments and AED 4,400.00 remaining. Record the first synthetic event using the local runner. Reload and show the first row settled and AED 3,300.00 remaining. Replay, reload and verify nothing changes. Capture before/after Desktop evidence and the real service/SQLite results for restart and owner scoping. Keep failed, blocked and unexecuted checks distinct from passes.
