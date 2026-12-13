# SP-11 QA — Versioned offer and agreement

**Automated QA stage: passed.** Tested Git commit `d5161e03dfdb9b8870c6242b3a8b66c6ce3d4cf5`. Built a clean Git archive of that commit, without switching or pushing the stand checkout. All requests and database changes used synthetic, disposable loopback instances.

| Command | Observed result |
| --- | --- |
| `go test -mod=readonly -count=1 -v ./...` | Exit 0. Full uncached suite passed, including `TestFirmOfferTerms` and `TestVersionedOfferLifecycle`. |
| `go vet -mod=readonly ./...` | Exit 0. |
| `go mod verify` | Exit 0. |
| `go build -mod=readonly -buildvcs=false -o <QA directory>/silkpay.exe .` | Exit 0. |
| `python -u .local/sp11-qa-d5161e0/qa-api.py` | Exit 0. 59/59 fixture and live assertions passed; health returned the pinned SHA. |

The Go commands used the project Go wrapper and ran from the extracted source tree. The Go suite covered month-end dates and integer-fils remainders, exact expiry, supersession, withdrawal, concurrent and late replay, and transaction rollback.

The independent live run observed the possession gate after supplier purchase, stable review, exact cost/expense/markup/total and installments, anonymous and wrong-owner rejection, stale withdrawal rejection, and exact-version v2 acceptance. Replay returned the identical agreement and did not duplicate Activity. SQLite contained one agreement and zero account ledger entries; balances were unchanged. Reopening the same database after changing catalog pricing and restarting returned the identical accepted snapshot. Earlier runner attempts used an unsupported JSON body for reissue and expected an explicitly withdrawn record to lose its withdrawal reason. Both assumptions were corrected against the archived contract; a separate interrupted restart attempt was recovered with closed test connections and a fresh loopback port.

## Desktop walkthrough

At 719 × 986 CSS px (DPR 1.75), the seeded draft showed only estimated terms before simulated possession. Recording possession exposed the firm review. The customer accepted v1 with an AED 4,400.00 total and four AED 1,100.00 installments. Agreement `MA-15ac7b013e0ee8010d5e809b0d4ad28a` displayed the same terms and dates in the printable view, with the non-binding notice and accepted timestamp. All four rows were visible in the capture. One sale event appeared in Activity and its detail link reopened the same agreement, which was also listed in Agreements.

The Print agreement control was invoked. Desktop did not expose native page preview, so physical print, PDF generation, and paper pagination are **not verified**. The screenshot verifies the application’s printable view, not paper layout.

- [Go command output](qa-go.md)
- [Live API and SQLite assertions](qa-api.json)
- [Desktop printable agreement capture](qa-printable-agreement.png)
