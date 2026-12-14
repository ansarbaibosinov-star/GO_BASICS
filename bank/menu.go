package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func RunMenu(scanner *bufio.Scanner) {
	var account *BankAccount

	for {
		fmt.Println("\nBANK MENU")
		fmt.Println("1.Create Account")
		fmt.Println("2.Deposit")
		fmt.Println("3.Withdraw")
		fmt.Println("4.Check Balance")
		fmt.Println("5.Transaction History")
		fmt.Println("0.Back")
		fmt.Print("Choose: ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			if account != nil {
				fmt.Println("Account already exists.")
				continue
			}

			fmt.Print("Enter account ID: ")
			if !scanner.Scan() {
				return
			}

			id, err := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)
			if err != nil {
				fmt.Println("Invalid account ID.")
				continue
			}

			fmt.Print("Enter owner name: ")
			if !scanner.Scan() {
				return
			}

			owner := strings.TrimSpace(scanner.Text())

			newAccount, err := NewBankAccount(id, owner)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			account = newAccount
			fmt.Println("Account created successfully.")

		case "2":
			if account == nil {
				fmt.Println("Create an account first.")
				continue
			}

			fmt.Print("Enter deposit amount: ")
			if !scanner.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}

		case "3":
			if account == nil {
				fmt.Println("Create an account first.")
				continue
			}

			fmt.Print("Enter withdrawal amount: ")
			if !scanner.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}

		case "4":
			if account == nil {
				fmt.Println("Create an account first.")
				continue
			}

			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case "5":
			if account == nil {
				fmt.Println("Create an account first.")
				continue
			}

			account.ListTransactions()

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
