# SP-35 exact revision checks

Commit: 22fb2066090842c161f6f937ee78b9a028fc81f0

Built from git archive, not the working checkout.

go test -count=1 ./...
ok  	silkpay-personal	10.455s

Exit: 0

go vet ./...

Exit: 0

go mod verify
all modules verified

Exit: 0

go build -buildvcs=false -o [local file] .

Exit: 0
