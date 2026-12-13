# SP-26 archived candidate 174bfd0505a14c28b5cd4b3f113b09e634b599c8

Go test -count=1 ./... (exit 0)
ok  	silkpay-personal	15.815s

Go vet ./... (exit 0)

Go mod verify (exit 0)
all modules verified

Go build -buildvcs=false -o ../silkpay.exe . (exit 0)
