# SP-03 automated command output

```text
Commit: e47d60ac4da8bf0ca7f9b482956ad9eceef7d6e1
Tracked worktree: clean

> .local\go.cmd version
go version go1.27.4 windows/amd64
Exit: 0

> .local\go.cmd mod verify
all modules verified
Exit: 0

> .local\go.cmd test -mod=readonly -count=1 -v ./...
=== RUN   TestSeedAndRestart
--- PASS: TestSeedAndRestart (0.18s)
=== RUN   TestHealthAndStaticRoutes
=== RUN   TestHealthAndStaticRoutes//
=== RUN   TestHealthAndStaticRoutes//style.css
=== RUN   TestHealthAndStaticRoutes//ui.js
=== RUN   TestHealthAndStaticRoutes//assets/work-laptop-kit.png
=== RUN   TestHealthAndStaticRoutes//assets/
=== RUN   TestHealthAndStaticRoutes//main.go
=== RUN   TestHealthAndStaticRoutes//[private fixture]
=== RUN   TestHealthAndStaticRoutes//silkpay.sqlite
--- PASS: TestHealthAndStaticRoutes (0.13s)
    --- PASS: TestHealthAndStaticRoutes// (0.03s)
    --- PASS: TestHealthAndStaticRoutes//style.css (0.00s)
    --- PASS: TestHealthAndStaticRoutes//ui.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//assets/work-laptop-kit.png (0.00s)
    --- PASS: TestHealthAndStaticRoutes//assets/ (0.00s)
    --- PASS: TestHealthAndStaticRoutes//main.go (0.00s)
    --- PASS: TestHealthAndStaticRoutes//[private fixture] (0.00s)
    --- PASS: TestHealthAndStaticRoutes//silkpay.sqlite (0.00s)
=== RUN   TestConfig
--- PASS: TestConfig (0.00s)
PASS
ok  	silkpay-personal	0.526s
Exit: 0

> .local\go.cmd vet -mod=readonly ./...
Exit: 0

> .local\go.cmd build -mod=readonly -buildvcs=false -o .local/sp03-qa-e47d60a.exe .
Exit: 0

> node --check ui.js
Exit: 0
```
