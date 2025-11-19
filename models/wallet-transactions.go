package models

type WalletTransaction struct {
	Id             int
	WalletId       int
	Type           string
	Amount         int64
	OpeningBalance int64
	ClosingBalance int64
}

var walletTransactions []WalletTransaction

func (wt *WalletTransaction) Create() {
	wt.Id = len(walletTransactions) + 1
	walletTransactions = append(walletTransactions, *wt)
}

func (wt *WalletTransaction) Save() {}

func (wt *WalletTransaction) GetWalletTransactions(wallet Wallet) []WalletTransaction {
	var walletTrans []WalletTransaction

	for _, val := range walletTransactions {
		if val.WalletId == wallet.Id {
			walletTrans = append(walletTrans, val)
		}
	}

	return walletTrans
}
