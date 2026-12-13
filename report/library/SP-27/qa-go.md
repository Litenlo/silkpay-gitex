# SP-27 clean Go verification
Commit: 6eb9c5d0838c0ece8edc6934e3fcbc5cb7b6e77a
Source: git archive of product HEAD; no working-tree files included.

Go test -count=1 ./...
ok  	silkpay-personal	11.116s
Exit: 0

Go vet ./...
Exit: 0

Go mod verify
all modules verified
Exit: 0

Go build -trimpath -o [local file] .
Exit: 1

Initial build could not obtain VCS status because the archive directory has no .git and is nested in the parent checkout. Rebuild uses -buildvcs=false; executable identity is independently checked through /health.

Go build -buildvcs=false -trimpath
Exit: 0
