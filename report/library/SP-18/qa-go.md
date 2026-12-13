# SP-18 Go verification

Exact archived commit: 2e745e237c8afcc6f76631f3a3af9129ad52805d


## go test -mod=readonly -count=1 -v ./...
Exit: 0
```text
=== RUN   TestSessionLifecycle
--- PASS: TestSessionLifecycle (0.71s)
=== RUN   TestDashboardOwnershipAndAED
--- PASS: TestDashboardOwnershipAndAED (0.40s)
=== RUN   TestEquipmentDraftLifecycle
2026/12/09 11:51:33 save draft and event: constraint failed: draft audit rollback test (1811)
--- PASS: TestEquipmentDraftLifecycle (0.43s)
=== RUN   TestEquipmentEstimateRemainderAndLimits
--- PASS: TestEquipmentEstimateRemainderAndLimits (0.00s)
=== RUN   TestAccountStatement
=== RUN   TestAccountStatement/#00
=== RUN   TestAccountStatement/from=2026-12-08&to=2026-12-08
=== RUN   TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=debit
=== RUN   TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=credit
=== RUN   TestAccountStatement/from=2026-12-09
=== RUN   TestAccountStatement/to=2026-12-07
=== RUN   TestAccountStatement/from=2026-12-10
--- PASS: TestAccountStatement (0.40s)
    --- PASS: TestAccountStatement/#00 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=debit (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=credit (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-09 (0.00s)
    --- PASS: TestAccountStatement/to=2026-12-07 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-10 (0.00s)
=== RUN   TestSeedAndRestart
--- PASS: TestSeedAndRestart (0.28s)
=== RUN   TestUpgradeFromBootstrap
--- PASS: TestUpgradeFromBootstrap (0.28s)
=== RUN   TestHealthAndStaticRoutes
=== RUN   TestHealthAndStaticRoutes//
=== RUN   TestHealthAndStaticRoutes//style.css
=== RUN   TestHealthAndStaticRoutes//ui.js
=== RUN   TestHealthAndStaticRoutes//recipient_views.js
=== RUN   TestHealthAndStaticRoutes//assets/work-laptop-kit.png
=== RUN   TestHealthAndStaticRoutes//assets/
=== RUN   TestHealthAndStaticRoutes//main.go
=== RUN   TestHealthAndStaticRoutes//[private fixture]
=== RUN   TestHealthAndStaticRoutes//silkpay.sqlite
--- PASS: TestHealthAndStaticRoutes (0.21s)
    --- PASS: TestHealthAndStaticRoutes// (0.03s)
    --- PASS: TestHealthAndStaticRoutes//style.css (0.00s)
    --- PASS: TestHealthAndStaticRoutes//ui.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//recipient_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//assets/work-laptop-kit.png (0.00s)
    --- PASS: TestHealthAndStaticRoutes//assets/ (0.00s)
    --- PASS: TestHealthAndStaticRoutes//main.go (0.00s)
    --- PASS: TestHealthAndStaticRoutes//[private fixture] (0.00s)
    --- PASS: TestHealthAndStaticRoutes//silkpay.sqlite (0.00s)
=== RUN   TestConfig
--- PASS: TestConfig (0.00s)
=== RUN   TestMurabahaWorkflow
2026/12/09 11:51:35 record murabaha action: constraint failed: workflow action rollback test (1811)
--- PASS: TestMurabahaWorkflow (0.45s)
=== RUN   TestMurabahaConcurrentSubmission
--- PASS: TestMurabahaConcurrentSubmission (0.29s)
=== RUN   TestSavedRecipientsPersistenceAndIsolation
--- PASS: TestSavedRecipientsPersistenceAndIsolation (0.42s)
=== RUN   TestSavedRecipientValidation
--- PASS: TestSavedRecipientValidation (0.78s)
=== RUN   TestShellFramePolicy
=== RUN   TestShellFramePolicy/default
=== RUN   TestShellFramePolicy/center
=== RUN   TestShellFramePolicy/different-host
=== RUN   TestShellFramePolicy/different-port
=== RUN   TestShellFramePolicy/not-exact
--- PASS: TestShellFramePolicy (0.00s)
    --- PASS: TestShellFramePolicy/default (0.00s)
    --- PASS: TestShellFramePolicy/center (0.00s)
    --- PASS: TestShellFramePolicy/different-host (0.00s)
    --- PASS: TestShellFramePolicy/different-port (0.00s)
    --- PASS: TestShellFramePolicy/not-exact (0.00s)
=== RUN   TestEquipmentPreviewRequiresSession
--- PASS: TestEquipmentPreviewRequiresSession (0.00s)
=== RUN   TestTransferPostingAndReplay
--- PASS: TestTransferPostingAndReplay (0.39s)
=== RUN   TestTransferRejectionsAndRollback
2026/12/09 11:51:37 confirm transfer: constraint failed: integration test rollback (1811)
--- PASS: TestTransferRejectionsAndRollback (0.38s)
PASS
ok  	silkpay-personal	5.639s
```

## go vet -mod=readonly ./...
Exit: 0
```text
```

## go mod verify
Exit: 0
```text
all modules verified
```

## go build -mod=readonly -buildvcs=false -o [local file] .
Exit: 0
```text
```
