package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(number string, name string, balance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    name,
		Balance:       balance,
		Transactions:  []string{},
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit must be more than 0")
	}

	b.Balance += amount

	transaction := fmt.Sprintf("Deposited: %.2f", amount)
	b.Transactions = append(b.Transactions, transaction)

	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount need to be more than 0")
	}

	if amount > b.Balance {
		return fmt.Errorf("not enough balance")
	}

	b.Balance -= amount

	transaction := fmt.Sprintf("Withdrawn: %.2f", amount)
	b.Transactions = append(b.Transactions, transaction)

	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) ListTransactions() {
	fmt.Println("History:")

	if len(b.Transactions) == 0 {
		fmt.Println("No transactions")
		return
	}

	for i, transaction := range b.Transactions {
		fmt.Printf("%d. %s\n", i+1, transaction)
	}
}
