# SP-01 — SilkPay Personal: UAE retail banking journeys

## Product goal and boundaries

Give a UAE retail customer one clear place to see AED balances, move simulated money, and understand the full price of equipment bought through murabaha before accepting a demo agreement. After any committed action, the customer can find the same reference and details again. This is an English-language, AED-only local demonstration, not a live banking service or a legally binding sale. Keep a visible demo-data notice. Do not connect payment networks, banks, supplier procurement, credit bureaus, or identity services. Multi-currency, beneficiary onboarding, real KYC, live document signing, collections, and installment payments are out of scope. These decisions are the proposed MVP baseline for this ticket, not descriptions of existing behavior.

Use the real local Go application and SQLite for authentication, accounts, transfers, murabaha, agreements and activity. Seed synthetic fixtures explicitly in a fresh or intentionally reset demo database; a normal restart must not reset data. Later design work uses one editable Pix file with grouped frames and generated raster art; keep controls and disclosures editable. QA owns the visible walkthrough and records the tested commit and actual check outcomes.

## Canonical AED fixture

All names and IDs below are synthetic. Display AED with two decimal places and grouped thousands (for example, `AED 7,500.00`). Store and calculate money in integer fils (100 fils = AED 1); do not use floating-point arithmetic for balances or contract amounts. Keep two local test identities; obtain their credentials from a private local fixture, not from this document or screenshots. Use stable demo account identifiers, not real IBANs.

| Owner | Account ID | Display name | Opening balance (fils) | Opening balance |
| --- | --- | --- | ---: | ---: |
| Amina Noor (primary) | `SP-A-CUR` | Everyday Current | 750000 | AED 7,500.00 |
| Amina Noor (primary) | `SP-A-SAV` | Savings | 200000 | AED 2,000.00 |
| Omar Saleh (second customer) | `SP-B-CUR` | Everyday Current | 100000 | AED 1,000.00 |

Amina has one preconfigured in-app recipient: Omar Saleh (`SP-B-CUR`). Start with no transfers, agreements or activity; opening balances are seed values, not transfer events. The shared walkthrough uses one fixture reset at the beginning, then runs the successful operations in the order below. Independent checks may use their own fresh fixture.

| Walkthrough step | Amina current | Amina savings | Omar current |
| --- | ---: | ---: | ---: |
| Opening state | AED 7,500.00 | AED 2,000.00 | AED 1,000.00 |
| Move AED 250.00 current → savings | AED 7,250.00 | AED 2,250.00 | AED 1,000.00 |
| Send AED 125.50 current → Omar | AED 7,124.50 | AED 2,250.00 | AED 1,125.50 |
| Accept the equipment agreement | AED 7,124.50 | AED 2,250.00 | AED 1,125.50 |

## Customer journeys

### Sign in and view accounts

The customer enters their demo credentials. Success opens Accounts, showing only their own accounts, balances and AED total. Selecting an account shows its balance and related transfer activity; empty activity has an explicit message. Link to Transfers, Equipment finance, Agreements and Activity from protected navigation. Invalid credentials produce a generic error without disclosing account existence. Signing out invalidates the session; protected views and actions require a signed-in customer, and records are scoped to that customer on the server.

### Move money or send to a saved recipient

Select an owned source and either another owned account or the seeded local recipient. Enter a positive AED amount with at most two fractional digits. Review the source, destination, amount, zero fee and total debit before explicitly confirming. Cancel or edit without posting. On success show one stable transfer reference, refresh affected balances, and link to the receipt in Activity. On failure show why the transfer could not be completed and leave balances and activity unchanged. The server must validate ownership, permitted destination, distinct accounts, amount, and sufficient funds at confirmation; post both balance changes and the transfer record atomically. Repeating the same confirmation must not post a second transfer. The recipient may see the incoming transfer when signed in as themselves but not the sender's other records.

### Review and accept equipment murabaha

Choose the seeded `Work Laptop Kit` from the demo catalog. Murabaha means a disclosed cost-plus sale: the bank buys and owns the identified equipment before selling it to the customer at a disclosed acquisition cost plus a fixed profit. The catalog fixture represents equipment already acquired by the simulated bank; accepting records only a demo sale, not a cash loan, account credit, live purchase, or approval. Only bank-owned items may be offered for acceptance. Keep cost, fixed profit, total sale price and installment amount separate; do not label profit as interest or imply that a compliance authority has approved the demo.

| Term | Fixture value |
| --- | --- |
| Bank acquisition cost | AED 4,000.00 (400000 fils) |
| Fixed profit | AED 400.00 (40000 fils) |
| Total sale price | AED 4,400.00 (440000 fils) |
| Additional fees and upfront payment | AED 0.00 |
| Schedule | Four monthly installments of AED 1,100.00 (110000 fils) |

Show the asset, disclosed terms, and all four dates before explicit acceptance. Compute installment dates one, two, three and four calendar months after the quote's displayed agreement start date, in UAE local time (`Asia/Dubai`), clamping each date against the original day of month. Acceptance must preserve the displayed terms and dates; if the offer expires or becomes unavailable, require a new review rather than silently changing it. Dismissing review creates nothing. Confirming creates one agreement with a stable reference, accepted timestamp, status `Active` (simulated), and a saved copy of the item, amounts and schedule. Repeating the same confirmation returns the same outcome without creating duplicates. No installment is collected and no deposit balance changes on acceptance.

### Find agreements and activity

Agreements lists only the customer's accepted demo agreements. Open a row to see its stable reference, status, accepted timestamp, asset, disclosed totals and dated installment schedule. Show a clear empty state before the first agreement. Activity lists that customer's posted transfers and accepted agreements newest first, with a stable tie-breaker for equal timestamps. Show event type, timestamp in UAE local time, reference and the relevant amount: sent/received amount for a transfer, total sale price for a murabaha event. Keep agreements clearly distinct from account debits. Each row opens the corresponding receipt or agreement. Account-level activity shows only transfers involving that account (one debit or credit leg); the overall activity feed shows one event per transfer for that customer, even for an own-account transfer.

## Acceptance criteria (to run after implementation)

| ID | Given / when | Then |
| --- | --- | --- |
| AC-01 | Fresh demo database; sign in as Amina, then open each account. | Accounts shows exactly two owned accounts and an opening total of AED 9,500.00; details match the fixture; empty account activity and Agreements have clear empty states. |
| AC-02 | Try invalid credentials; then sign in, sign out, and reopen a protected detail or action. | Invalid credentials show a generic error; after sign-out, protected data and actions are unavailable until sign-in. Signing in as Omar shows only his account and his records. |
| AC-03 | Review AED 250.00 from Current to Savings; cancel once, then review and confirm. | Review shows source, destination, amount, zero fee and total debit. Cancellation changes nothing. Confirmation posts once with one reference and the first walkthrough balance row; Amina's total remains AED 9,500.00. |
| AC-04 | Review and confirm AED 125.50 from Amina Current to Omar after AC-03. | Both balances match the second walkthrough balance row. Amina sees one outgoing event; Omar sees one incoming event with the same reference after signing in. |
| AC-05 | Try zero, a negative amount, more than two decimals, insufficient funds, the same account, or a source or destination outside the customer's permitted set. Repeat a valid confirmation. | Each invalid case leaves balances and activity unchanged; a replay returns the original reference and does not post again. Test that a simulated persistence failure leaves neither a partial debit/credit nor an orphan transfer. |
| AC-06 | Open the equipment quote; dismiss once and reopen it. | The quote identifies bank-owned equipment, shows AED 4,000.00 cost + AED 400.00 profit = AED 4,400.00 sale price, zero extra fees/upfront payment and four dated installments of AED 1,100.00. Dismissal creates no record. In a date test with a 31 January 2027 start, the dates are 28 February, 31 March, 30 April and 31 May 2027. |
| AC-07 | Accept the quote after AC-04, then repeat the same confirmation. Separately attempt acceptance of an expired or no-longer-available quote. | The valid quote creates one Active demo agreement and one activity event, preserving the reviewed terms and dates under the same reference. Replay creates no duplicates. An unavailable or expired quote creates nothing and requires a fresh review. All deposit balances remain unchanged. |
| AC-08 | Open Activity after both transfers and the agreement. Open all three records. Open Current and Savings account activity. | Amina's overall feed shows exactly three events, newest first, with matching references; each opens the correct persisted record. Current has two outgoing legs, Savings one incoming leg. Agreement value is not shown as a deposit debit. |
| AC-09 | Restart the local app without reseeding; sign in again. Separately try to open another customer's agreement or unrelated receipt while signed in as Omar. | Balances, references, agreement terms and activity survive the restart in SQLite. Omar can view his own received transfer but cannot view Amina's agreement or own-account transfer. |

## QA handoff

Run the visible browser walkthrough from the fresh fixture in this order: sign in → inspect Accounts → move AED 250.00 → send AED 125.50 → review and accept Work Laptop Kit → reopen the agreement and receipts from Activity → sign out. Cover destructive or failure-injection cases separately against a disposable local database. Capture observable evidence without credentials, record the tested commit, and distinguish passed, failed and unexecuted checks. These requirements define expected outcomes; no application checks have been run in this analyst stage.
