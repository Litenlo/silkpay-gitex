# SP-04 automated QA output

Commit: `5c23b1f324a4f6bddc38ea9a10574307cfa030e4`

```text
> .local/go.cmd test -mod=readonly -count=1 -v ./...
=== RUN   TestSessionLifecycle
--- PASS: TestSessionLifecycle (0.67s)
=== RUN   TestDashboardOwnershipAndAED
--- PASS: TestDashboardOwnershipAndAED (0.39s)
=== RUN   TestSeedAndRestart
--- PASS: TestSeedAndRestart (0.28s)
=== RUN   TestUpgradeFromBootstrap
--- PASS: TestUpgradeFromBootstrap (0.28s)
=== RUN   TestHealthAndStaticRoutes
=== RUN   TestHealthAndStaticRoutes//
=== RUN   TestHealthAndStaticRoutes//style.css
=== RUN   TestHealthAndStaticRoutes//ui.js
=== RUN   TestHealthAndStaticRoutes//assets/work-laptop-kit.png
=== RUN   TestHealthAndStaticRoutes//assets/
=== RUN   TestHealthAndStaticRoutes//main.go
=== RUN   TestHealthAndStaticRoutes//[private fixture]
=== RUN   TestHealthAndStaticRoutes//silkpay.sqlite
--- PASS: TestHealthAndStaticRoutes (0.21s)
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
ok  	silkpay-personal	2.143s
Exit: 0
> .local/go.cmd vet -mod=readonly ./...
Exit: 0
> .local/go.cmd mod verify
all modules verified
Exit: 0
> node --check ui.js
Exit: 0
> .local/go.cmd build -mod=readonly -buildvcs=false -o <isolated-run>/silkpay.exe .
Exit: 0
```
