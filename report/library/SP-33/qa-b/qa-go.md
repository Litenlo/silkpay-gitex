# SP-33 archived candidate 6eb9c5d0838c0ece8edc6934e3fcbc5cb7b6e77a

Go test -count=1 ./... (exit 0)
ok  	silkpay-personal	11.139s

Go vet ./... (exit 0)

Go mod verify (exit 0)
all modules verified

Go build -buildvcs=false -o ../silkpay.exe . (exit 0)
All archived root JavaScript files passed node --check.
