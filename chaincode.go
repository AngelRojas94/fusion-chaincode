package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing Fuzion Points
type SmartContract struct {
	contractapi.Contract
}

// Asset describes the wallet of a customer, now with monthly tracking.
type Asset struct {
	ID                  string `json:"ID"`
	OwnerName           string `json:"ownerName"`
	Balance             int    `json:"balance"`
	MonthlyPointsEarned int    `json:"monthlyPointsEarned"`
	LastAwardMonth      string `json:"lastAwardMonth"` // Format "YYYY-MM", e.g., "2025-08"
}

// CreateWallet issues a new wallet to the world state with given details.
func (s *SmartContract) CreateWallet(ctx contractapi.TransactionContextInterface, id string, ownerName string) error {
	exists, err := s.WalletExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("the wallet for %s already exists", id)
	}

	asset := Asset{
		ID:                  id,
		OwnerName:           ownerName,
		Balance:             0,
		MonthlyPointsEarned: 0,
		LastAwardMonth:      "",
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, assetJSON)
}

// QueryWallet returns the wallet stored in the world state with given id.
func (s *SmartContract) QueryWallet(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {
	assetJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if assetJSON == nil {
		return nil, fmt.Errorf("the wallet for %s does not exist", id)
	}

	var asset Asset
	err = json.Unmarshal(assetJSON, &asset)
	if err != nil {
		return nil, err
	}

	return &asset, nil
}

// AwardPoints adds FZNP to a wallet for a purchase, validating the monthly limit.
func (s *SmartContract) AwardPoints(ctx contractapi.TransactionContextInterface, id string, purchaseAmountGs int) error {
	asset, err := s.QueryWallet(ctx, id)
	if err != nil {
		return err
	}

	pointsToAdd := purchaseAmountGs / 5000
	if pointsToAdd == 0 {
		return nil // Not an error, just nothing to do.
	}

	const monthlyLimit = 1500
	currentMonth := time.Now().Format("2006-01") // Format YYYY-MM

	if asset.LastAwardMonth != currentMonth {
		asset.MonthlyPointsEarned = 0
		asset.LastAwardMonth = currentMonth
	}

	if asset.MonthlyPointsEarned+pointsToAdd > monthlyLimit {
		return fmt.Errorf("transaction rejected: awarding %d points would exceed the monthly limit of %d for wallet %s", pointsToAdd, monthlyLimit, id)
	}

	asset.MonthlyPointsEarned += pointsToAdd
	asset.Balance += pointsToAdd

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, assetJSON)
}

// RedeemPoints subtracts FZNP from a wallet when redeeming a product.
func (s *SmartContract) RedeemPoints(ctx contractapi.TransactionContextInterface, id string, pointsToRedeem int) error {
	asset, err := s.QueryWallet(ctx, id)
	if err != nil {
		return err
	}

	if asset.Balance < pointsToRedeem {
		return fmt.Errorf("transaction rejected: insufficient balance for wallet %s. Has %d, needs %d", id, asset.Balance, pointsToRedeem)
	}

	asset.Balance -= pointsToRedeem

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, assetJSON)
}

// WalletExists returns true when asset with given ID exists in world state.
func (s *SmartContract) WalletExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	assetJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}
	return assetJSON != nil, nil
}