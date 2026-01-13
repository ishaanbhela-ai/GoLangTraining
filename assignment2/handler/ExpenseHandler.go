package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"expenseTracker.com/database"
)

type ExpenseService interface {
	AddExpense(expense database.Expense) (bool, error)
	GetAllExpenses() ([]database.Expense, float32, error)
	GetAllExpensesWithinTimeFrame(from string, to string) ([]database.Expense, float32, error)
}

type ExpenseHandler struct {
	service ExpenseService
}

func (eh *ExpenseHandler) AddExpense(w http.ResponseWriter, r *http.Request) {
	fmt.Println("IN ADDEXPENSE")
	var exp database.Expense
	err := json.NewDecoder(r.Body).Decode(&exp)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"Error": fmt.Sprintf("%s", err),
		})
		return
	}

	result, err := eh.service.AddExpense(exp)

	if result == false {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"Error": fmt.Sprintf("%s", err),
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(map[string]string{
		"Result": "Expense Added Successfully",
	})

}

func (eh *ExpenseHandler) GetAllExpenses(w http.ResponseWriter, r *http.Request) {
	queryVals := r.URL.Query()

	FromStr := queryVals.Get("from")
	ToStr := queryVals.Get("to")

	if FromStr == "" && ToStr == "" {
		fmt.Println("IN ALL EXPENSES WITHOUT TIME GIVEN")
		expenses, total, err := eh.service.GetAllExpenses()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"expenses": expenses,
			"total":    total,
		})
		return
	}

	if FromStr != "" && ToStr != "" {
		layout := "2006-01-02"
		fromTime, err := time.Parse(layout, FromStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid 'from' date format. Expected YYYY-MM-DD",
			})
			return
		}

		toTime, err := time.Parse(layout, ToStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid 'from' date format. Expected YYYY-MM-DD",
			})
			return
		}

		if fromTime.After(toTime) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "'from' date must be before 'to' date",
			})
			return
		}

		expenses, total, err := eh.service.GetAllExpensesWithinTimeFrame(FromStr, ToStr)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"Message": err.Error(),
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"expenses": expenses,
			"total":    total,
		})
		return
	}

	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{
		"Message": "Provide both dates",
	})

}

func NewExpenseHandler(service ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{service: service}
}
