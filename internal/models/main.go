package models

var ModelRegistry = []any{
	&Transaction{},
	&Account{},
	&LedgerEntry{},
	&WaitlistEntry{},
}
