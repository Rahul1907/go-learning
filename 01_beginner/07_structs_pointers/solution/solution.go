package main

import "errors"

// BankAccount represents a bank account.
type BankAccount struct {
	Owner   string
	Balance float64
}

// NewBankAccount creates a new bank account with the given owner and initial balance.
func NewBankAccount(owner string, initialBalance float64) *BankAccount {
	return &BankAccount{
		Owner:   owner,
		Balance: initialBalance,
	}
}

// Deposit adds the given amount to the bank account's balance.
func Deposit(account *BankAccount, amount float64) {
	account.Balance += amount
}

// Withdraw deducts the given amount from the bank account's balance.
func Withdraw(account *BankAccount, amount float64) error {
	if account.Balance < amount {
		return errors.New("insufficient funds")
	}
	account.Balance -= amount
	return nil
}
