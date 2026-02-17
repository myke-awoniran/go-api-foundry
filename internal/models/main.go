package models

var ModelRegistry = []any{
	&WaitlistEntry{},
	&Account{},
	&Transaction{},
	&Asset{},
	&AccountAsset{},
	&LedgerEntry{},
	&IdempotencyRecord{},
}
