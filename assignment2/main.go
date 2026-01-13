package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"expenseTracker.com/database"
	"expenseTracker.com/handler"
	"expenseTracker.com/service"
	_ "github.com/lib/pq"
)

func main() {
	dbURL := "postgres://postgres:postgres@localhost:5432/ExpenseTracker"

	DB, err := sql.Open("postgres", dbURL)

	if err != nil {
		fmt.Println(fmt.Errorf("%w", err))
	}

	defer DB.Close()

	err = DB.Ping()

	if err != nil {
		fmt.Println(fmt.Errorf("%w", err))
		return
	}

	createTab := "CREATE TABLE IF NOT EXISTS expenses (id SERIAL PRIMARY KEY, amount FLOAT, message TEXT, time TIMESTAMP)"

	DB.Exec(createTab)

	repo := database.NewExpenseRepo(DB)
	service := service.NewExpenseService(repo)
	handler := handler.NewExpenseHandler(service)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/expense/create", handler.AddExpense)
	mux.HandleFunc("GET /api/expense/get", handler.GetAllExpenses)

	fmt.Println("Server Opened. Listening on port :8080")
	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println(fmt.Errorf("%s", err.Error()))
		return
	}

}
