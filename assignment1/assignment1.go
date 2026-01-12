package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Expense Calculator")

	type expense struct {
		amount  float32
		message string
		time    time.Time
	}

	var expenses []expense

	for {
		fmt.Println("Enter what operation to perform")
		fmt.Println(" (1) Add Expense ")
		fmt.Println(" (2) See All Exenses ")
		fmt.Println(" (3) See Expenses within a time range")
		fmt.Println(" (4) exit ")

		var choice int

		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Println("Enter the Amount spent")
			var amount float32
			fmt.Scan(&amount)

			fmt.Println("Enter message")
			var message string
			fmt.Scan(&message)

			var newExpense expense

			newExpense.amount = amount
			newExpense.message = message
			newExpense.time = time.Now()

			expenses = append(expenses, newExpense)

		case 2:
			fmt.Println("*****  ALL EXPENSES *****")
			var total float32
			for index, value := range expenses {
				fmt.Println("EXPENSE ", index)
				fmt.Println("\tAMOUNT: ", value.amount)
				fmt.Println("\tMESSAGE: ", value.message)
				fmt.Println("\tTIME: ", value.time)

				total += value.amount

			}

			fmt.Println("Total Spent: ", total)

		case 3:
			fmt.Println("Enter start date (YYYY-MM-DD):")
			var startDateStr string
			fmt.Scan(&startDateStr)

			fmt.Println("Enter end date (YYYY-MM-DD):")
			var endDateStr string
			fmt.Scan(&endDateStr)

			startDate, err1 := time.Parse("2006-01-02", startDateStr)
			endDate, err2 := time.Parse("2006-01-02", endDateStr)

			if err1 != nil || err2 != nil {
				fmt.Println("Invalid date input")
			}

			endDate = endDate.Add(24*time.Hour - time.Second)

			var total float32
			var count int

			for index, value := range expenses {
				if (value.time.After(startDate) || value.time.Equal(startDate)) &&
					value.time.Before(endDate) {
					fmt.Println("EXPENSE ", index)
					fmt.Println("\tAMOUNT:", value.amount)
					fmt.Println("\tMESSAGE:", value.message)
					fmt.Println("\tTIME:", value.time.Format("2006-01-02 15:04:05"))

					total += value.amount
					count++
				}
			}

			fmt.Println("TOTAL: ", total)

		case 4:
			return
		}

	}
}
