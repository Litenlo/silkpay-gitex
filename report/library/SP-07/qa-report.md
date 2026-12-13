# SP-07 QA — Quoted and confirmed AED transfers

**Result: passed on `2d9e32c798aebe5291ad15f841e7f02516cd952c`.** The binary was built from an archive of the exact handoff revision. Its loopback `/health` returned `ok` with that SHA. All transfers were synthetic and confined to a disposable local SQLite database.

| Command or check | Observed outcome |
| --- | --- |
| `git archive`, `.local/go.cmd test -mod=readonly -count=1 -v ./...`, `.local/go.cmd vet -mod=readonly ./...`, `.local/go.cmd mod verify`, `.local/go.cmd build -mod=readonly -buildvcs=false -o <run>/silkpay.exe .` | All passed; 11 top-level Go tests. Transfer tests covered concurrent replay, saved receipts after restart, expired quotes, insufficient funds at confirmation, and rollback on a failed ledger write. See `qa-commands.md`. |
| `node --input-type=module` live HTTP assertions | 25 requests passed. Five invalid amounts, the same account, a foreign account, and insufficient funds were rejected. The AED 123.45 quote charged zero fees and did not move funds. Six concurrent confirmations returned the same posted receipt. The saved receipt matched, balances changed once to 737655 and 212345 fils, and one Activity event and one debit/credit pair appeared. See `qa-api.json`. |
| Desktop browser (719 × 986 CSS px, DPR 1.75) | Signed in as Amina, reviewed AED 10.25 from Everyday Current to Savings with zero fee, and confirmed once. The receipt showed `TR-18e3f5faeb3e599846b965b5ba3ae136` and AED 10.25. The first text assertion was case-sensitive and expected `Posted`; the actual heading was `Transfer posted`. A corrected read-only assertion passed without repeating confirmation. See `qa-receipt.png`. |
| `node --disable-warning=ExperimentalWarning --input-type=module` read-only SQLite assertions | Verified exactly two intentional transfers (one HTTP, one browser), each with one event, integer fils, and a matching debit and credit leg. Final balances were 736630 and 213370 fils, totaling the original 950000 fils. See `qa-sqlite.json`. |

No product source or Git history was changed. Nothing was pushed. The full cross-feature demo was not part of this QA stage.
