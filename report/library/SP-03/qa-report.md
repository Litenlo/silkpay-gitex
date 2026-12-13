# SP-03 — QA report: Go service and synthetic SQLite bootstrap

**Verdict: PASS for the automated QA stage.** Tested commit: `e47d60ac4da8bf0ca7f9b482956ad9eceef7d6e1`. Tracked worktree was clean when verification began. No product files were changed and no Git push was performed.

| Command or check | Observed outcome |
| --- | --- |
| `git -c safe.directory=<current-checkout> rev-parse HEAD` and `status --porcelain --untracked-files=no` with the same scoped override | Exact commit matched; no tracked changes. The initial unscoped Git commands failed on the Windows ownership check; the override applied only to the Git invocations. |
| `.local/go.cmd version` and `.local/go.cmd mod verify` | Go 1.27.4 on Windows/amd64; all modules verified. `go.mod` declares Go 1.27.0 and `modernc.org/sqlite` v1.64.0. |
| `.local/go.cmd test -mod=readonly -count=1 -v ./...` | All three top-level tests passed. Real SQLite checks covered one synthetic customer, two AED accounts at 750000 and 200000 fils, integer balance storage and rejection of fractional fils, bank-owned laptop equipment at 400000 fils cost and 40000 fils profit over four installments, foreign-key enforcement, salted password hash, and persistence across reopen. HTTP integration covered JSON health, 503 with a closed DB, and the static allowlist. |
| `.local/go.cmd vet -mod=readonly ./...`; `.local/go.cmd build -mod=readonly -buildvcs=false -o .local/sp03-qa-e47d60a.exe .`; `node --check ui.js` | All exited 0. See `qa-commands.md` for raw command output. |
| `Start-Process` on the built executable with a fresh disposable `SILKPAY_DB`, an ephemeral loopback `PORT`, and `SILKPAY_SHA` set to the verified commit; `Invoke-WebRequest` on `/health` | HTTP 200 with JSON `status: ok`, the exact SHA and `Cache-Control: no-store` on first start and on restart with the same DB. The file had the SQLite signature after first shutdown. |
| `curl.exe --noproxy '*' --silent --show-error --max-time 5 --output <local-file> --write-out '%{http_code} %{content_type}' <loopback-url>` | `/`, `/style.css`, `/ui.js` and the equipment PNG returned HTTP 200 with the expected MIME types. The PNG matched the tracked file byte for byte. `/silkpay.sqlite` returned 404. See `qa-api.json` for the actual responses. |
| Desktop browser navigation and screenshot | The restarted build loaded at `/`, showed the synthetic-demo disclaimer, and rendered **Local service status: Ready** at 719×986 CSS px (DPR 1.75). See `qa-bootstrap-ready.png`. The temporary service was stopped after capture. |

Two initial loopback harness runs did not complete: Windows denied opening the live SQLite file with the reader's default sharing mode, and the installed shell lacked `Get-FileHash`. The successful rerun read the header after stopping the first process and used an exact byte comparison. Neither interrupted run was counted as a pass.

This ticket covers bootstrap only. Sign-in, transfers, murabaha and the end-to-end demo walkthrough were not exercised in this stage. All runtime checks used synthetic data and loopback only.
