package main

import (
	"bufio"
	"fmt"
	"go-bank-cli/models"
	"os"
	"strconv"
	"strings"
)

var scanner = bufio.NewScanner(os.Stdin)
var currentUser models.User
var currentWallet models.Wallet

func main() {
	for {
		clearScreen()

		if currentUser.Id != 0 {
			displayActionMenu()
			displayExitMenu()
		} else {
			displayMenu()
			displayExitMenu()
		}

		option := readInt()

		if option == 1 && currentUser.Id == 0 {
			createAccount()
		} else if option == 1 && currentWallet.Id != 0 {
			withdraw()
		} else if option == 2 && currentUser.Id == 0 {
			login()
		} else if option == 2 && currentWallet.Id != 0 {
			deposit()
		} else if option == 3 && currentWallet.Id != 0 {
			checkBalance()
		} else if option == 4 && currentWallet.Id != 0 {
			transactionHistory()
		} else if option == 9 {
			fmt.Println("Thank you for using Go Bank")
			return
		} else {
			fmt.Println("Please choose a valid option.")
		}

		pause()
	}
}

func createAccount() {
	fmt.Println("To create an account, enter the following:")

	fmt.Print("First name:")
	firstName := readString()

	fmt.Print("Last name:")
	lastName := readString()

	fmt.Print("Email:")
	email := readString()

	fmt.Print("Phone no:")
	phone := readString()

	user := models.User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Phone:     phone,
	}

	user.Create()
	user = user.GetUserByEmail(email)

	if user.Id == 0 {
		fmt.Println("Account doesn't exist!")
		return
	}

	currentUser = user
	wallet := models.Wallet{
		UserId:  user.Id,
		Balance: 0,
	}
	wallet.Create()

	fmt.Printf("Account: %s created successfully\n Your account number is: %s \n", (user.FirstName + user.LastName), wallet.AccountNumber)

	chooseWallet()
}

func pause() {
	fmt.Println("Press Enter to continue.")
	scanner.Scan()
}

func login() {
	fmt.Println("Login into your Go bank")

	fmt.Print("Email:")
	email := readString()

	var user models.User
	user = user.GetUserByEmail(email)

	if user.Id == 0 {
		fmt.Println("Account doesn't exist!")
		return
	}

	currentUser = user

	fmt.Println("Logged in successfully")

	chooseWallet()
}

func chooseWallet() {
	fmt.Println("Select Account")
	var wallet models.Wallet
	userWallets := wallet.GetWalletByUser(currentUser.Id)

	for i, val := range userWallets {
		fmt.Printf("%d. %s \n", i+1, val.AccountNumber)
	}

	option := readInt()

	for option > len(userWallets) || option < 1 {
		fmt.Println("Enter a valid option")
		option = readInt()
	}

	currentWallet = userWallets[option-1]
}

func withdraw() {
	fmt.Println("Enter amount to withdraw")

	fmt.Print("Amount:")
	amount := readFloat()
	amountInKobo := convertToKobo(amount)

	if currentWallet.Balance < amountInKobo {
		fmt.Println("Insufficient wallet balance")
		return
	}

	walletAction("debit", amountInKobo)
	fmt.Printf("Your withdrawal of %f was successful \n", convertToNaira(amountInKobo))
}

func walletAction(action string, amount int64) {
	openingBalance := currentWallet.Balance

	var finalBalance int64
	if action == "credit" {
		finalBalance = openingBalance + amount
	} else if action == "debit" {
		finalBalance = openingBalance - amount
	} else {
		fmt.Println("Invalid wallet action")
		return
	}

	var walletTransaction = models.WalletTransaction{
		WalletId:       currentWallet.Id,
		Amount:         amount,
		Type:           action,
		OpeningBalance: openingBalance,
		ClosingBalance: finalBalance,
	}

	walletTransaction.Create()

	currentWallet.Balance = finalBalance
	currentWallet.Save(currentWallet)
}

func convertToKobo(amount float64) int64 {
	return (int64(amount * 100))
}

func convertToNaira(amount int64) float64 {
	return (float64(amount / 100))
}

func deposit() {
	fmt.Println("Enter amount to deposit")

	fmt.Print("Amount:")
	amount := readFloat()
	amountInKobo := convertToKobo(amount)

	walletAction("credit", amountInKobo)
	fmt.Printf("Your deposit of %f was successful \n", convertToNaira(amountInKobo))
}

func checkBalance() {
	fmt.Printf("Your account balance is: %f \n", convertToNaira(currentWallet.Balance))
}

func transactionHistory() {
	var walletTransaction models.WalletTransaction
	walletTransactions := walletTransaction.GetWalletTransactions(currentWallet)

	if len(walletTransactions) < 1 {
		fmt.Println("No transactions yet on this account")
	}

	fmt.Println("S/N | Type | Amount | Opening Balance | Closing Balance")

	for i, val := range walletTransactions {
		fmt.Printf("%d | %s | %f | %f | %f \n", i+1, val.Type, convertToNaira(val.Amount), convertToNaira(val.OpeningBalance), convertToNaira(val.ClosingBalance))
	}
}

func readString() string {
	for {
		scanner.Scan()
		str := strings.TrimSpace(scanner.Text())

		if str == "" {
			fmt.Println("Enter a valid input")
			continue
		}

		return str
	}
}

func readFloat() float64 {
	for {
		scanner.Scan()
		optionText := scanner.Text()
		option, err := strconv.ParseFloat(optionText, 64)

		if err != nil {
			fmt.Println("Please enter a valid input.")
			continue
		}

		return option
	}
}

func readInt() int {
	for {
		scanner.Scan()
		optionText := scanner.Text()
		option, err := strconv.Atoi(optionText)

		if err != nil {
			fmt.Println("Please enter a valid input.")
			continue
		}

		return option
	}
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func displayActionMenu() {
	fmt.Println("1. Withdraw")
	fmt.Println("2. Deposit Cash")
	fmt.Println("3. Check Account Balance")
	fmt.Println("4. Transaction History")
}

func displayMenu() {
	fmt.Println("=== WELCOME TO GO BANK ATM ===")
	fmt.Println("1. Create an Account")
	fmt.Println("2. Login to Account")
}

func displayExitMenu() {
	fmt.Println("9. Exit")
}
