# SP-23 — Account nicknames

Tested commit: `abbf89a99aa6e3cb94f78905b05c8ccd304b63d2`. Local only; author and committer: Project author.

An authenticated owner can save or explicitly reset a nickname. SQLite stores a nullable override separately from the original label; Home, Accounts and detail show the current label and stable account ID. Financial records and official labels are unchanged. The editor follows the existing SilkPay shell and SP-23 [Pix handoff](design-handoff.md).

- PASS: `go test -count=1 ./...`, `go vet ./...`, `node --check` on both changed scripts, staged `git diff --check`, and service build. The first compile exposed positional fixture literals after the account model gained a field; named literals fixed it.
- PASS: HTTP/SQLite tests cover 1, 32 and 33 Unicode code points, Unicode whitespace, forbidden controls, strict request shape, auth and owner isolation, cross-origin rejection, reset replay, unchanged balances, and saved nickname after reopening the database and signing in again.
- PASS: live `/health` reported the exact commit. The configured preview returned `frame-ancestors `; automated Go tests covered default and near-match settings.
- PASS: Desktop browser at 390 × 844 CSS px: keyboard opening placed focus in the field; whitespace-only and 33-code-point input were rejected; Enter saved the trimmed label; Home and Accounts showed the saved label with ID `SP-A-CUR`; Home retained it after browser reload. Keyboard reset restored `Everyday Current` and the visible focus ring returned to Edit nickname. See the two attached screenshots.

Formal Center walkthrough and physical-device soft keyboard were not run in this development stage. Browser checks did not simulate a write outage.
