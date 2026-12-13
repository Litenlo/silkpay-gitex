# SP-04 — Sessions and customer dashboard API

**Tested local commit:** `5c23b1f324a4f6bddc38ea9a10574307cfa030e4`
**Author and committer:** Project author. No push was performed.

## Delivered

- `POST /api/sign-in` accepts JSON `{email,password}` and starts an eight-hour session. `GET /api/session` returns the signed-in profile. `POST /api/sign-out` revokes the session in SQLite and expires the browser cookie. Random session tokens are stored only as hashes, and the host-only cookie is HTTP-only with SameSite=Strict. The application is intentionally HTTP on IPv4 loopback; do not expose this demo on a network.
- `GET /api/accounts` returns the owner's `currency`, `totalFils`, and `accounts`; `GET /api/accounts/{id}` returns the account and its `activity` legs. `GET /api/activity` and `GET /api/activity/{reference}` read only the signed-in customer's events. Money fields are integer fils, time is emitted with the UAE offset, and feed ties are ordered by reference. Unauthenticated reads return 401; missing and cross-owner details return the same 404.
- The database upgrades from SP-03 in place without overwriting existing balances or credentials. Seed the private demo-only password with `SILKPAY_DEMO_PASSWORD` for `amina@example.test` on first boot of a fresh SQLite file and `SILKPAY_SECOND_DEMO_PASSWORD` for `omar@example.test` when the second customer is first created. No plaintext password is committed or attached; the browser check used a temporary generated fixture. An omitted password on initial creation is randomized and not disclosed. Changing these variables does not reset an existing credential.
- Same-origin UI supports sign-in, sign-out, Accounts, individual account details, and Activity. No activity is seeded in the normal demo. Transfer and murabaha posting, agreement terms, and the full demo walkthrough are not part of SP-04.

## Checks performed

| Check | Result |
| --- | --- |
| `.local/go.cmd fmt ./...`; `.local/go.cmd test -mod=readonly -count=1 -v ./...` | All six top-level tests passed. Real SQLite and HTTP exercised generic credential errors, protected reads, cookie attributes, token rotation, session persistence and expiry, sign-out revocation, cross-origin rejection, owner isolation, UAE timestamps, activity ordering and account legs. Amina had two accounts totaling 950000 fils; Omar had only his 100000-fils account. Tests inserted synthetic activity only in a disposable database. |
| SP-03 regression coverage | Existing static allowlist, equipment and bootstrap health tests passed. A version-one database migration preserved Amina's original credential and adjusted opening data; normal restart preserved the stored data. |
| `.local/go.cmd vet -mod=readonly ./...`; `.local/go.cmd mod verify`; `node --check ui.js`; staged `git diff --cached --check` | Passed; all modules verified. |
| `.local/go.cmd build -mod=readonly -buildvcs=false` and loopback `/health` | Built from the clean tracked commit. The live binary returned `status: ok` and the exact SHA at `demo-host`. |
| Desktop browser at 719 × 986 CSS px, DPR 1.75 | Confirmed sign-in with the private fixture, Amina's AED 9,500.00 total and account rows of AED 7,500.00 and AED 2,000.00, the Everyday Current detail and empty activity, the empty overall feed, and return to Sign in after Sign out. Screenshot attached. The temporary process and fixture were removed. |

The development check did not perform the QA-owned transfers-and-murabaha walkthrough. The tested loopback URL is not a running preview.
