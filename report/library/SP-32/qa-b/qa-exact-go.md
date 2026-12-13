# SP-32 Go verification
Archived commit: 942e9b433db4f8d44e2e43222ad91e1c7c1afd39
First attempt: VCS stamping could not read the enclosing checkout; the candidate is an archive.
test -count=1 ./...: exit 0
ok  	silkpay-personal	12.811s
vet ./...: exit 0
mod verify: exit 0
all modules verified
build -o ../silkpay.exe .: exit 0
