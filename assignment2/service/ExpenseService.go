package service

import (
	"expenseTracker.com/database"
)

type ExpenseRepo interface {
	AddExpense(expense database.Expense) (bool, error)
	GetAllExpenses() ([]database.Expense, error)
	GetAllExpensesWithinTimeFrame(from string, to string) ([]database.Expense, error)
}

type ExpenseService struct {
	repo ExpenseRepo
}

func (es *ExpenseService) AddExpense(exp database.Expense) (bool, error) {
	return es.repo.AddExpense(exp)
}

func (es *ExpenseService) GetAllExpenses() ([]database.Expense, float32, error) {
	exp, err := es.repo.GetAllExpenses()

	var total float32

	for _, value := range exp {
		total += value.Amount
	}

	return exp, total, err
}

func (es *ExpenseService) GetAllExpensesWithinTimeFrame(from string, to string) ([]database.Expense, float32, error) {
	exp, err := es.repo.GetAllExpensesWithinTimeFrame(from, to)

	var total float32

	for _, value := range exp {
		total += value.Amount
	}

	return exp, total, err
}

func NewExpenseService(repo ExpenseRepo) *ExpenseService {
	return &ExpenseService{repo: repo}
}
