# SP-32 clean Go verification
Commit: 5dfb0f4793e4258d4f32c423520253cd052a4b8b
Source: exact Git archive.

Go test -count=1 ./...
Exit: 0
ok  	silkpay-personal	11.046s

Go vet ./...
Exit: 0

Go mod verify
Exit: 0
all modules verified

Go build -buildvcs=false -trimpath -o [local file] .
Exit: 0
