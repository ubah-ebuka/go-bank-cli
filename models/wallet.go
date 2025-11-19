package models

import (
	"math/rand"
	"strings"
)

type Wallet struct {
	Id            int
	UserId        int
	Balance       int64
	AccountNumber string
}

var wallets []Wallet

func (w *Wallet) Create() {
	w.Id = len(wallets) + 1
	w.AccountNumber = generateAccountNumber()
	wallets = append(wallets, *w)
}

func (w *Wallet) Save(wallet Wallet) {
	for i, val := range wallets {
		if val.Id == wallet.Id {
			wallets[i] = wallet
			break
		}
	}
}

func (w *Wallet) GetWalletByAccountNumber(accountNumber string) Wallet {
	var wallet Wallet

	for _, val := range wallets {
		if val.AccountNumber == accountNumber {
			wallet = val
		}
	}

	return wallet
}

func (w *Wallet) GetWalletByUser(userId int) []Wallet {
	var userWallets []Wallet

	for _, val := range wallets {
		if val.UserId == userId {
			userWallets = append(userWallets, val)
		}
	}

	return userWallets
}

func generateAccountNumber() string {
	digits := [...]string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	var accountNumber string
	var builder strings.Builder
	builder.Grow(10)

	for i := 0; i < 10; i++ {
		builder.WriteString(digits[rand.Intn(10)])
	}

	accountNumber = builder.String()
	return accountNumber
}
