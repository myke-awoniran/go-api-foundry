package models

var ModelRegistry = []any{
	&WaitlistEntry{},
	&Account{},
	&Transaction{},
	&LedgerEntry{},
	&IdempotencyRecord{},
}
