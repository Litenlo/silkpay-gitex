# Archived SP-37 candidate: 5b8b2b51047497dda70a8edbd2cf7698014832e2

Go test -count=1 -run ^TestMurabahaServicingHistory$ -v . (exit 0)
=== RUN   TestMurabahaServicingHistory
--- PASS: TestMurabahaServicingHistory (0.72s)
PASS
ok  	silkpay-personal	0.926s

Go test -count=1 ./... (exit 0)
ok  	silkpay-personal	11.046s

Go vet ./... (exit 0)

Go mod verify (exit 0)
all modules verified

Go build -buildvcs=false -o ../silkpay.exe . (exit 0)
