package models

var ModelRegistry = []any{
	&Account{},
	&LedgerEntry{},
	&Transaction{},
	&WaitlistEntry{},
}
