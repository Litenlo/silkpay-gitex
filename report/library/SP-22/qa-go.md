# SP-22 archived Go checks
Commit: a99f38287bdee6af11a3803c9f4e2a6c8d8744d2

## go test -count=1 -v ./...
=== RUN   TestSessionLifecycle
--- PASS: TestSessionLifecycle (1.03s)
=== RUN   TestDashboardOwnershipAndAED
--- PASS: TestDashboardOwnershipAndAED (0.66s)
=== RUN   TestEquipmentDraftLifecycle
2026/12/09 15:00:20 save draft and event: constraint failed: draft audit rollback test (1811)
--- PASS: TestEquipmentDraftLifecycle (0.59s)
=== RUN   TestEquipmentEstimateRemainderAndLimits
--- PASS: TestEquipmentEstimateRemainderAndLimits (0.00s)
=== RUN   TestMonthlyInsightsLedger
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-01
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-02
=== RUN   TestMonthlyInsightsLedger/SP-A-SAV/2028-02
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-03
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-04
=== RUN   TestMonthlyInsightsLedger/SP-B-CUR/2028-02
--- PASS: TestMonthlyInsightsLedger (0.58s)
    --- PASS: TestMonthlyInsightsLedger/SP-A-CUR/2028-01 (0.00s)
    --- PASS: TestMonthlyInsightsLedger/SP-A-CUR/2028-02 (0.00s)
    --- PASS: TestMonthlyInsightsLedger/SP-A-SAV/2028-02 (0.00s)
    --- PASS: TestMonthlyInsightsLedger/SP-A-CUR/2028-03 (0.00s)
    --- PASS: TestMonthlyInsightsLedger/SP-A-CUR/2028-04 (0.00s)
    --- PASS: TestMonthlyInsightsLedger/SP-B-CUR/2028-02 (0.00s)
=== RUN   TestDefaultInsightsMonthUsesUAETime
--- PASS: TestDefaultInsightsMonthUsesUAETime (0.00s)
=== RUN   TestAccountStatement
=== RUN   TestAccountStatement/#00
=== RUN   TestAccountStatement/from=2026-12-08&to=2026-12-08
=== RUN   TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=debit
=== RUN   TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=credit
=== RUN   TestAccountStatement/from=2026-12-09
=== RUN   TestAccountStatement/to=2026-12-07
=== RUN   TestAccountStatement/from=2026-12-10
--- PASS: TestAccountStatement (0.54s)
    --- PASS: TestAccountStatement/#00 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=debit (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=credit (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-09 (0.00s)
    --- PASS: TestAccountStatement/to=2026-12-07 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-10 (0.00s)
=== RUN   TestSeedAndRestart
--- PASS: TestSeedAndRestart (0.51s)
=== RUN   TestUpgradeFromBootstrap
--- PASS: TestUpgradeFromBootstrap (0.43s)
=== RUN   TestHealthAndStaticRoutes
=== RUN   TestHealthAndStaticRoutes//
=== RUN   TestHealthAndStaticRoutes//style.css
=== RUN   TestHealthAndStaticRoutes//ui.js
=== RUN   TestHealthAndStaticRoutes//recipient_views.js
=== RUN   TestHealthAndStaticRoutes//insight_views.js
=== RUN   TestHealthAndStaticRoutes//agreement_views.js
=== RUN   TestHealthAndStaticRoutes//assets/work-laptop-kit.png
=== RUN   TestHealthAndStaticRoutes//assets/
=== RUN   TestHealthAndStaticRoutes//main.go
=== RUN   TestHealthAndStaticRoutes//[private fixture]
=== RUN   TestHealthAndStaticRoutes//silkpay.sqlite
--- PASS: TestHealthAndStaticRoutes (0.36s)
    --- PASS: TestHealthAndStaticRoutes// (0.06s)
    --- PASS: TestHealthAndStaticRoutes//style.css (0.00s)
    --- PASS: TestHealthAndStaticRoutes//ui.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//recipient_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//insight_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//agreement_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//assets/work-laptop-kit.png (0.01s)
    --- PASS: TestHealthAndStaticRoutes//assets/ (0.00s)
    --- PASS: TestHealthAndStaticRoutes//main.go (0.00s)
    --- PASS: TestHealthAndStaticRoutes//[private fixture] (0.00s)
    --- PASS: TestHealthAndStaticRoutes//silkpay.sqlite (0.00s)
=== RUN   TestConfig
--- PASS: TestConfig (0.00s)
=== RUN   TestCustomerMonthlyInsightsReconcileStatements
2026/12/09 15:00:23 sum customer monthly posted movements: invalid posting group or monthly total exceeds safe integer range
--- PASS: TestCustomerMonthlyInsightsReconcileStatements (1.05s)
=== RUN   TestFirmOfferTerms
--- PASS: TestFirmOfferTerms (0.00s)
=== RUN   TestVersionedOfferLifecycle
2026/12/09 15:00:24 record agreement acceptance: constraint failed: test rollback (1811)
--- PASS: TestVersionedOfferLifecycle (1.43s)
=== RUN   TestSyntheticSettlementLifecycle
2026/12/09 15:00:25 read installment settlements: SQL logic error: no such table: murabaha_settlements (1)
--- PASS: TestSyntheticSettlementLifecycle (0.72s)
=== RUN   TestSettlementProjectionDubaiBoundaryAndExactFils
--- PASS: TestSettlementProjectionDubaiBoundaryAndExactFils (0.00s)
=== RUN   TestMurabahaWorkflow
2026/12/09 15:00:26 record murabaha action: constraint failed: workflow action rollback test (1811)
--- PASS: TestMurabahaWorkflow (0.76s)
=== RUN   TestMurabahaConcurrentSubmission
--- PASS: TestMurabahaConcurrentSubmission (0.48s)
=== RUN   TestTransferNotifications
2026/12/09 15:00:27 confirm transfer: constraint failed: fixture rollback (1811)
--- PASS: TestTransferNotifications (0.84s)
=== RUN   TestSavedRecipientsPersistenceAndIsolation
--- PASS: TestSavedRecipientsPersistenceAndIsolation (0.69s)
=== RUN   TestSavedRecipientValidation
--- PASS: TestSavedRecipientValidation (0.94s)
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
--- PASS: TestTransferPostingAndReplay (0.60s)
=== RUN   TestTransferRejectionsAndRollback
2026/12/09 15:00:30 confirm transfer: constraint failed: integration test rollback (1811)
--- PASS: TestTransferRejectionsAndRollback (0.58s)
PASS
ok  	silkpay-personal	13.039s
Exit: 0

## go vet ./...
Exit: 0

## go mod verify
all modules verified
Exit: 0

## go build -buildvcs=false -o ../silkpay.exe .
Exit: 0
