package database

import (
	"time"
)

type Expense struct {
	Amount  float32   `json:"amount"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}
