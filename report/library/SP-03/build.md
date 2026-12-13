# SP-03 — Go service and synthetic SQLite bootstrap

**Tested local commit:** `e47d60ac4da8bf0ca7f9b482956ad9eceef7d6e1`
**Author and committer:** Project author
**Toolchain:** Go 1.27.4 on Windows; `modernc.org/sqlite` v1.64.0. No push was performed.

The service listens on IPv4 loopback only. It reads `PORT` (default `8080`), `SILKPAY_DB` (default `silkpay.sqlite`), and `SILKPAY_SHA` (default `development`); `GET /health` returns `status` and `sha`. The executable embeds the same-origin HTML, CSS, JavaScript, and supplied Work Laptop Kit image. It does not serve the checkout, the SQLite file, or private Center files.

A fresh database seeds Amina Noor (`amina@example.test`), Everyday Current (`SP-A-CUR`, 750000 fils), Savings (`SP-A-SAV`, 200000 fils), and the bank-owned Work Laptop Kit (400000 fils cost, 40000 fils profit, four installments). A normal restart does not reseed. To prepare a fresh database for later sign-in work, supply the private demo-only password via `SILKPAY_DEMO_PASSWORD` on first boot. Only a salted PBKDF2-SHA256 hash is stored. Without a supplied password, the health-only bootstrap uses a randomly generated, undisclosed password. No plaintext fixture password is checked in or attached.

## Checks performed

| Check | Result |
|---|---|
| `go fmt ./...`, `go mod tidy`, `go mod verify` | Formatting and lockfile written; module verification reported `all modules verified`. |
| `go test -mod=readonly -count=1 -v ./...` | Passed. Real SQLite tests checked seed counts and values, integer storage, foreign-key enforcement, salted credential hash, and persistence after reopen. HTTP tests checked MIME types, the static allowlist, HTTP 200 health and HTTP 503 when the DB was closed. Config test checked all three required environment variables and rejected an invalid port. |
| `go vet -mod=readonly ./...`, `node --check ui.js`, and staged `git diff --cached --check` | Passed. |
| `go build -mod=readonly -buildvcs=false` and real loopback smoke | Passed. A fresh file was identified as SQLite, and `/health` returned HTTP 200 with the exact commit SHA both before and after a process restart. HTML, CSS, JS, and artwork returned HTTP 200 with expected content types; the served artwork matched the supplied PNG byte-for-byte. The disposable process and database were removed after the check. |

The smoke evidence is in `loopback-smoke.json`. The accompanying JS harness was run via standard input with `node --input-type=commonjs - .local/sp03-smoke.exe` so it would not inherit the parent directory's ES module setting. The initial direct invocation failed before starting the service; the explicit CommonJS invocation completed all assertions.

No browser rendering or full banking walkthrough was performed. Sign-in, transfers, murabaha acceptance, agreements, and the second customer are outside this bootstrap ticket; QA owns the later walkthrough.
