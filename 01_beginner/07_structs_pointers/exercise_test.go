package main

import (
	"testing"
)

func TestNewBankAccount(t *testing.T) {
	acc := NewBankAccount("Alice", 100.0)
	if acc == nil {
		t.Fatal("NewBankAccount returned nil")
	}
	if acc.Owner != "Alice" {
		t.Errorf("Owner = %q; want %q", acc.Owner, "Alice")
	}
	if acc.Balance != 100.0 {
		t.Errorf("Balance = %v; want 100.0", acc.Balance)
	}
}

func TestDeposit(t *testing.T) {
	acc := NewBankAccount("Bob", 50.0)
	Deposit(acc, 25.5)
	if acc.Balance != 75.5 {
		t.Errorf("Balance after deposit = %v; want 75.5", acc.Balance)
	}
}

func TestWithdraw(t *testing.T) {
	acc := NewBankAccount("Charlie", 50.0)

	// Successful withdraw
	err := Withdraw(acc, 20.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.Balance != 30.0 {
		t.Errorf("Balance after withdraw = %v; want 30.0", acc.Balance)
	}

	// Insufficient funds
	err = Withdraw(acc, 100.0)
	if err == nil {
		t.Fatal("expected insufficient funds error, got nil")
	}
	if err.Error() != "insufficient funds" {
		t.Errorf("error message = %q; want \"insufficient funds\"", err.Error())
	}
	if acc.Balance != 30.0 {
		t.Errorf("Balance changed despite failed withdraw = %v; want 30.0", acc.Balance)
	}
}
