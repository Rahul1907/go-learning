package main

// TODO: Import necessary packages (e.g., "errors")

// TODO: Define the BankAccount struct with Owner (string) and Balance (float64) fields.

// NewBankAccount creates a new bank account with the given owner and initial balance.
// It should return a pointer to the created BankAccount.
func NewBankAccount(owner string, initialBalance float64) *BankAccount {
	// TODO: Implement NewBankAccount
	return nil
}

// Deposit adds the given amount to the bank account's balance.
func Deposit(account *BankAccount, amount float64) {
	// TODO: Implement Deposit
}

// Withdraw deducts the given amount from the bank account's balance.
// If the account has insufficient funds (balance is less than the amount to withdraw),
// it should return an error with the message "insufficient funds" and not modify the balance.
func Withdraw(account *BankAccount, amount float64) error {
	// TODO: Implement Withdraw
	return nil
}
