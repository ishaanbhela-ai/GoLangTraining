package database

import (
	"database/sql"
)

type ExpenseRepo struct {
	db *sql.DB
}

func (er *ExpenseRepo) AddExpense(expense Expense) (bool, error) {
	query := "INSERT INTO expenses(amount, message, time) VALUES ($1, $2, $3)"

	_, err := er.db.Exec(query, expense.Amount, expense.Message, expense.Time)

	if err != nil {
		return false, err
	}
	return true, nil
}

func (er *ExpenseRepo) GetAllExpenses() ([]Expense, error) {
	query := "SELECT * FROM expenses"

	result, err := er.db.Query(query)

	if err != nil {
		return nil, err
	}

	expenses, err := convertRowToExpense(result)

	if err != nil {
		return nil, err
	}

	return expenses, nil
}

func (er *ExpenseRepo) GetAllExpensesWithinTimeFrame(from string, to string) ([]Expense, error) {
	query := "SELECT * FROM expenses WHERE time BETWEEN $1 and $2"

	result, err := er.db.Query(query, from, to)
	if err != nil {
		return nil, err
	}

	expenses, err := convertRowToExpense(result)

	if err != nil {
		return nil, err
	}

	return expenses, nil
}

func NewExpenseRepo(db *sql.DB) *ExpenseRepo {
	return &ExpenseRepo{db: db}
}

func convertRowToExpense(rows *sql.Rows) ([]Expense, error) {
	expenses := []Expense{}

	for rows.Next() {
		var exp Expense
		var id int

		err := rows.Scan(&id, &exp.Amount, &exp.Message, &exp.Time)
		if err != nil {
			return nil, err
		}

		expenses = append(expenses, exp)
	}

	return expenses, nil
}
