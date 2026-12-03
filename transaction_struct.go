package main

import (
     "time"
)

type Transaction struct {
	Id uint32 `json:"id"`
	Amount uint32 `json:"amount"`
	Description string `json:"description"`
	Category string `json:"category"`
	PaidBy string `json:"paid_by"`
	PaidSplit uint8 `json:"paid_split"`
	PaidDate time.Time `json:"paid_date"`
}

type TransactionArr struct {
	Items []Transaction `json:"items"`
}

type CreateTransactionRequest struct {
	Amount uint32 `json:"amount"`
	Description string `json:"description"`
	Category string `json:"category"`
	PaidBy string `json:"paid_by"`
	PaidSplit uint8 `json:"paid_split"`
	PaidDate string `json:"paid_date"`
}
