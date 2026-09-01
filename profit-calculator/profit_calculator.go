package main

import (
	"fmt"
)

func main() {
	// Profit calculator asking user for revenue, expenses, and tax rate to
	// calculate EBT, EAT, and ratio (EBT/EAT)

	var revenue, expenses, taxRate float64

	fmt.Print("Enter your revenue: ")
	fmt.Scan(&revenue)

	fmt.Print("Enter your expenses: ")
	fmt.Scan(&expenses)

	fmt.Print("Enter your tax Rate: ")
	fmt.Scan(&taxRate)

	EBT := revenue - expenses
	profit := EBT * (1 - taxRate/100)
	ratio := EBT / profit

	fmt.Print("Earnings Before tax: ")
	fmt.Println(EBT)
	fmt.Print("Earnings After tax: ")
	fmt.Println(profit)
	fmt.Print("Ratio of both: ")
	fmt.Println(ratio)
}
