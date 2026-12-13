# SP-11 Go integration and regression tests

Tested commit: d5161e03dfdb9b8870c6242b3a8b66c6ce3d4cf5

```text
=== RUN   TestSessionLifecycle
--- PASS: TestSessionLifecycle (1.03s)
=== RUN   TestDashboardOwnershipAndAED
--- PASS: TestDashboardOwnershipAndAED (0.50s)
=== RUN   TestEquipmentDraftLifecycle
2026/12/09 11:49:37 save draft and event: constraint failed: draft audit rollback test (1811)
--- PASS: TestEquipmentDraftLifecycle (0.58s)
=== RUN   TestEquipmentEstimateRemainderAndLimits
--- PASS: TestEquipmentEstimateRemainderAndLimits (0.00s)
=== RUN   TestMonthlyInsightsLedger
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-01
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-02
=== RUN   TestMonthlyInsightsLedger/SP-A-SAV/2028-02
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-03
=== RUN   TestMonthlyInsightsLedger/SP-A-CUR/2028-04
=== RUN   TestMonthlyInsightsLedger/SP-B-CUR/2028-02
--- PASS: TestMonthlyInsightsLedger (0.53s)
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
--- PASS: TestAccountStatement (0.53s)
    --- PASS: TestAccountStatement/#00 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=debit (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-08&to=2026-12-08&direction=credit (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-09 (0.00s)
    --- PASS: TestAccountStatement/to=2026-12-07 (0.00s)
    --- PASS: TestAccountStatement/from=2026-12-10 (0.00s)
=== RUN   TestSeedAndRestart
--- PASS: TestSeedAndRestart (0.39s)
=== RUN   TestUpgradeFromBootstrap
--- PASS: TestUpgradeFromBootstrap (0.39s)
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
--- PASS: TestHealthAndStaticRoutes (0.41s)
    --- PASS: TestHealthAndStaticRoutes// (0.08s)
    --- PASS: TestHealthAndStaticRoutes//style.css (0.00s)
    --- PASS: TestHealthAndStaticRoutes//ui.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//recipient_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//insight_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//agreement_views.js (0.00s)
    --- PASS: TestHealthAndStaticRoutes//assets/work-laptop-kit.png (0.02s)
    --- PASS: TestHealthAndStaticRoutes//assets/ (0.00s)
    --- PASS: TestHealthAndStaticRoutes//main.go (0.00s)
    --- PASS: TestHealthAndStaticRoutes//[private fixture] (0.00s)
    --- PASS: TestHealthAndStaticRoutes//silkpay.sqlite (0.00s)
=== RUN   TestConfig
--- PASS: TestConfig (0.00s)
=== RUN   TestFirmOfferTerms
--- PASS: TestFirmOfferTerms (0.00s)
=== RUN   TestVersionedOfferLifecycle
2026/12/09 11:49:41 record agreement acceptance: constraint failed: test rollback (1811)
--- PASS: TestVersionedOfferLifecycle (1.55s)
=== RUN   TestMurabahaWorkflow
2026/12/09 11:49:42 record murabaha action: constraint failed: workflow action rollback test (1811)
--- PASS: TestMurabahaWorkflow (0.80s)
=== RUN   TestMurabahaConcurrentSubmission
--- PASS: TestMurabahaConcurrentSubmission (0.46s)
=== RUN   TestSavedRecipientsPersistenceAndIsolation
--- PASS: TestSavedRecipientsPersistenceAndIsolation (0.78s)
=== RUN   TestSavedRecipientValidation
--- PASS: TestSavedRecipientValidation (1.01s)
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
--- PASS: TestTransferPostingAndReplay (0.75s)
=== RUN   TestTransferRejectionsAndRollback
2026/12/09 11:49:46 confirm transfer: constraint failed: integration test rollback (1811)
--- PASS: TestTransferRejectionsAndRollback (0.60s)
PASS
ok  	silkpay-personal	10.541s
```
