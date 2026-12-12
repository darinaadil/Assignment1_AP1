package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(accountNumber, holderName string, initialBalance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: strings.TrimSpace(accountNumber),
		HolderName:    strings.TrimSpace(holderName),
		Balance:       initialBalance,
		transactions:  make([]string, 0),
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if a == nil {
		return fmt.Errorf("account is not initialized")
	}
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}

	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("DEPOSIT +%.2f | Balance: %.2f", amount, a.Balance))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if a == nil {
		return fmt.Errorf("account is not initialized")
	}
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}

	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("WITHDRAW -%.2f | Balance: %.2f", amount, a.Balance))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	if a == nil {
		return 0
	}
	return a.Balance
}

func (a *BankAccount) GetTransactions() []string {
	if a == nil {
		return nil
	}
	history := make([]string, len(a.transactions))
	copy(history, a.transactions)
	return history
}

func readLine(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func readPositiveFloat(reader *bufio.Reader, prompt string) (float64, error) {
	raw, err := readLine(reader, prompt)
	if err != nil {
		return 0, err
	}
	normalized := strings.ReplaceAll(raw, ",", ".")
	val, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", raw)
	}
	return val, nil
}

func RunMenu() {
	account := NewBankAccount("KZ001", "Darina Sagiyeva", 0)
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("\n--- Bank (%s - %s) ---\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		choice, err := readLine(reader, "> ")
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}

		switch choice {
		case "1":
			amount, err := readPositiveFloat(reader, "Amount to deposit: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f successfully.\n", amount)
			}

		case "2":
			amount, err := readPositiveFloat(reader, "Amount to withdraw: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f successfully.\n", amount)
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case "4":
			txs := account.GetTransactions()
			if len(txs) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			fmt.Println("--- Transaction History ---")
			for _, tx := range txs {
				fmt.Println("-", tx)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}
