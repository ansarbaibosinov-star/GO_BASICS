package bank

import (
	"fmt"
	"time"
)

type BankAccount struct {
	AccountNumber uint64
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

type Transaction struct {
	Type      string
	Amount    float64
	Timestamp time.Time
}

func NewBankAccount(id uint64, owner string) (*BankAccount, error) {
	if id == 0 {
		return nil, fmt.Errorf("account ID cannot be zero")
	}

	if owner == "" {
		return nil, fmt.Errorf("owner name cannot be empty")
	}

	return &BankAccount{
		AccountNumber: id,
		HolderName:    owner,
		Balance:       0,
		Transactions:  []Transaction{},
	}, nil
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}

	a.Balance += amount

	a.Transactions = append(a.Transactions, Transaction{
		Type:      "Deposit",
		Amount:    amount,
		Timestamp: time.Now(),
	})

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive")
	}

	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}

	a.Balance -= amount

	a.Transactions = append(a.Transactions, Transaction{
		Type:      "Withdrawal",
		Amount:    amount,
		Timestamp: time.Now(),
	})

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) ListTransactions() {
	if len(a.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}

	for _, transaction := range a.Transactions {
		fmt.Printf(
			"%s | Amount: %.2f | Time: %s\n",
			transaction.Type,
			transaction.Amount,
			transaction.Timestamp.Format("2006-01-02 15:04:05"),
		)
	}
}
