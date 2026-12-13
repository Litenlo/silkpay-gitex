# SP-10 QA — Simulated bank decision and possession

**Result: Passed.** Tested `a413a9939f8e8d7477c98a67c3cc462683c2f812` from an exact Git archive, not the working checkout. The isolated app’s `/health` returned the full tested SHA. Checks used the real local Go app and disposable SQLite data on `demo-host`; no real financial actions were performed.

## Commands and outcomes

| Command | Outcome |
| --- | --- |
| `go test -mod=readonly -count=1 -v ./...` | Passed, including workflow, rollback and concurrent submission tests. |
| `go vet -mod=readonly ./...` | Passed. |
| `go mod verify` | Passed; all modules verified. |
| `go build -mod=readonly -buildvcs=false -o <isolated-run>/silkpay.exe .` | Passed. |
| `node .local/sp10-qa-4cd4bfe9/qa-api.mjs` | Passed 34 live checks. |

The live API rejected out-of-order and duplicate transitions, denied unauthenticated access, and recorded only one submission event for competing requests (HTTP 200 and 409). All four ordered transitions persisted. Balances and posted activity were unchanged. See `qa-go.md` and `qa-api.json` for detailed evidence.

## QA browser walkthrough

Created a fresh Work Laptop Kit draft (`MD-545ee74f8bfdcfdcc702fe0c9dbc94c8`). The draft initially showed only the customer’s **Submit application** button, with all three bank stages pending. Submission unlocked simulated verification; verification unlocked simulated supplier purchase; supplier purchase unlocked simulated possession. After possession, all three bank stages were recorded and no action remained. The page stated that no agreement was created, and the history identified the customer submission separately from the three simulated bank events. A reload showed the same final status and ordered history.

`qa-possession-history.png` shows the separate customer and simulated bank sections and the completed history. The capture came from a browser assertion that expected the wrong literal history label; the action had already completed. A separate assertion after reload passed against the actual label, “Simulated bank · Possession recorded,” without replaying the action. An earlier sign-in assertion likewise expected a capitalized “Equipment”; the signed-in home showed “Explore equipment financing,” and the walkthrough continued from that link. Neither mismatch was a product defect.
