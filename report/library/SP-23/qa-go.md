Pinned archive: abbf89a99aa6e3cb94f78905b05c8ccd304b63d2

Go test -count=1 ./... (exit 0)
ok  	silkpay-personal	9.836s

Go vet ./... (exit 0)

Go mod verify (exit 0)
all modules verified

Go build -o "[local file]" . (exit 1)

Archive reproduced byte-for-byte from pinned Git commit (SHA-256 25-AC-FB-3F-F3-8C-73-0D-4A-14-FE-D8-BF-B5-B8-7C-F4-68-46-5D-5D-4B-76-CB-A2-65-5E-F2-D4-CB-02-36).
Go build -buildvcs=false (exit 0): archive has no .git; build does not inherit parent metadata.

Named nickname HTTP/SQLite integration test (exit 0):
=== RUN   TestAccountNickname
--- PASS: TestAccountNickname (0.57s)
PASS
ok  	silkpay-personal	0.781s
