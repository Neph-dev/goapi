package tools

import (
	"time"
)

type mockDB struct {}

var mockLoginDetails = map[string]LoginDetails{
	"alice": {
		AuthToken: "token_alice_123",
		Username:  "alice",
	},
	"bob": {
		AuthToken: "token_bob_456",
		Username:  "bob",
	},
	"charlie": {
		AuthToken: "token_charlie_789",
		Username:  "charlie",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"alice": {
		Coins:    1500,
		Username: "alice",
	},
	"bob": {
		Coins:    3000,
		Username: "bob",
	},
	"charlie": {
		Coins:    4500,
		Username: "charlie",
	},
}

func (db *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	time.Sleep(time.Second * 1)

	clientData := LoginDetails{}
	clientData, ok := mockLoginDetails[username]

	if !ok {
		return nil
	}
	return &clientData
}

func (db *mockDB) GetUserCoins(username string) *CoinDetails {
	time.Sleep(time.Second * 1)

	coinData := CoinDetails{}
	coinData, ok := mockCoinDetails[username]

	if !ok {
		return nil
	}
	return &coinData
}

func (db *mockDB) SetupDatabase() error {
	return nil
}