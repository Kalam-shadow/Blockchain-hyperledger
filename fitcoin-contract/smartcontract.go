package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing a FitCoin
type SmartContract struct {
	contractapi.Contract
}

// Member asset described on the ledger
type Member struct {
	DocType  string `json:"docType"` // "member"
	MemberID string `json:"memberID"`
	Name     string `json:"name"`
	Status   string `json:"status"` // "ACTIVE" or "INACTIVE"
}

// Wallet asset described on the ledger
type Wallet struct {
	DocType string `json:"docType"` // "wallet"
	WalletID string `json:"walletID"`
	Owner    string `json:"owner"` // Links to MemberID
	Balance  int    `json:"balance"`
}

// InitLedger adds a base set of members and wallets to the ledger
// For testing, we'll just create the ClubAdmin's wallet
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	log.Println("FitCoin Contract Initialized")
	
	// Create a "wallet" for the club itself, e.g., to hold redeemed points
	clubWallet := Wallet{
		DocType: "wallet",
		WalletID: "CLUB_WALLET",
		Owner:    "ClubAdmin",
		Balance:  999999, // Admin has a large balance to distribute
	}

	walletJSON, err := json.Marshal(clubWallet)
	if err != nil {
		return fmt.Errorf("failed to marshal club wallet: %v", err)
	}

	err = ctx.GetStub().PutState(clubWallet.WalletID, walletJSON)
	if err != nil {
		return fmt.Errorf("failed to put club wallet to world state: %v", err)
	}

	log.Printf("Successfully initialized ledger with ClubAdmin wallet")
	return nil
}

// CreateMember adds a new member to the system and creates their wallet
// Only accessible by the ClubAdmin
func (s *SmartContract) CreateMember(ctx contractapi.TransactionContextInterface, memberID string, name string) error {
	// --- Access Control (Simplified) ---
	// In a real app, you'd check the client's certificate (CID)
	// Here, we'll just assume if you can call this, you're an admin.
	// We'll add better access control later if we have time.
	log.Printf("CreateMember called for ID: %s, Name: %s", memberID, name)

	// --- Check if member already exists ---
	memberExists, err := s.AssetExists(ctx, memberID)
	if err != nil {
		return err
	}
	if memberExists {
		return fmt.Errorf("member %s already exists", memberID)
	}
	
	// --- Create Member Asset ---
	member := Member{
		DocType:  "member",
		MemberID: memberID,
		Name:     name,
		Status:   "ACTIVE",
	}
	memberJSON, err := json.Marshal(member)
	if err != nil {
		return err
	}
	err = ctx.GetStub().PutState(memberID, memberJSON)
	if err != nil {
		return err
	}

	// --- Create Wallet Asset ---
	walletID := fmt.Sprintf("W_%s", memberID) // e.g., W_MEMBER001
	walletExists, err := s.AssetExists(ctx, walletID)
	if err != nil {
		return err
	}
	if walletExists {
		return fmt.Errorf("wallet %s already exists", walletID)
	}

	wallet := Wallet{
		DocType: "wallet",
		WalletID: walletID,
		Owner:    memberID,
		Balance:  100, // Welcome bonus of 100 FitCoins
	}
	walletJSON, err := json.Marshal(wallet)
	if err != nil {
		return err
	}
	
	log.Printf("Creating wallet %s for member %s with 100 points", walletID, memberID)
	return ctx.GetStub().PutState(walletID, walletJSON)
}

// AwardPoints adds FitCoins to a member's wallet
// Only accessible by the ClubAdmin
func (s *SmartContract) AwardPoints(ctx contractapi.TransactionContextInterface, memberID string, pointsToAdd int) error {
	log.Printf("AwardPoints called for member %s, points: %d", memberID, pointsToAdd)

	if pointsToAdd <= 0 {
		return fmt.Errorf("points to add must be positive")
	}

	walletID := fmt.Sprintf("W_%s", memberID)
	wallet, err := s.GetWallet(ctx, walletID)
	if err != nil {
		return err
	}

	// Add points
	wallet.Balance += pointsToAdd
	
	walletJSON, err := json.Marshal(wallet)
	if err != nil {
		return err
	}
	
	log.Printf("Awarding %d points. New balance for %s: %d", pointsToAdd, memberID, wallet.Balance)
	return ctx.GetStub().PutState(walletID, walletJSON)
}

// RedeemPoints removes FitCoins from a member's wallet
// Accessible by the Member
func (s *SmartContract) RedeemPoints(ctx contractapi.TransactionContextInterface, memberID string, pointsToRedeem int) error {
	log.Printf("RedeemPoints called for member %s, points: %d", memberID, pointsToRedeem)

	if pointsToRedeem <= 0 {
		return fmt.Errorf("points to redeem must be positive")
	}

	walletID := fmt.Sprintf("W_%s", memberID)
	wallet, err := s.GetWallet(ctx, walletID)
	if err != nil {
		return err
	}

	// Check for sufficient funds
	if wallet.Balance < pointsToRedeem {
		return fmt.Errorf("insufficient funds for member %s. Has %d, needs %d", memberID, wallet.Balance, pointsToRedeem)
	}

	// Subtract points
	wallet.Balance -= pointsToRedeem

	walletJSON, err := json.Marshal(wallet)
	if err != nil {
		return err
	}
	
	log.Printf("Redeeming %d points. New balance for %s: %d", pointsToRedeem, memberID, wallet.Balance)
	return ctx.GetStub().PutState(walletID, walletJSON)
}

// QueryWallet returns the state of a member's wallet
func (s *SmartContract) QueryWallet(ctx contractapi.TransactionContextInterface, memberID string) (*Wallet, error) {
	walletID := fmt.Sprintf("W_%s", memberID)
	log.Printf("QueryWallet called for member %s (Wallet ID: %s)", memberID, walletID)
	
	return s.GetWallet(ctx, walletID)
}

// QueryHistory returns the transaction history for a wallet
func (s *SmartContract) QueryHistory(ctx contractapi.TransactionContextInterface, memberID string) (string, error) {
	walletID := fmt.Sprintf("W_%s", memberID)
	log.Printf("QueryHistory called for Wallet ID: %s", walletID)

	resultsIterator, err := ctx.GetStub().GetHistoryForKey(walletID)
	if err != nil {
		return "", fmt.Errorf("failed to get asset history: %v", err)
	}
	defer resultsIterator.Close()

	// This is a simple (and inefficient) way to build a JSON array
	// A real app would handle this more gracefully
	var history string = "["
	first := true

	for resultsIterator.HasNext() {
		response, err := resultsIterator.Next()
		if err != nil {
			return "", err
		}

		if !first {
			history += ","
		}
		first = false

		history += fmt.Sprintf(
			`{"txId": "%s", "value": %s, "timestamp": "%s"}`,
			response.TxId,
			string(response.Value),
			response.Timestamp.String(),
		)
	}
	history += "]"

	return history, nil
}


// --- Helper Functions ---

// GetWallet is an internal helper to retrieve a wallet by its ID
func (s *SmartContract) GetWallet(ctx contractapi.TransactionContextInterface, walletID string) (*Wallet, error) {
	walletJSON, err := ctx.GetStub().GetState(walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if walletJSON == nil {
		return nil, fmt.Errorf("wallet %s does not exist", walletID)
	}

	var wallet Wallet
	err = json.Unmarshal(walletJSON, &wallet)
	if err != nil {
		return nil, err
	}

	return &wallet, nil
}

// AssetExists returns true when asset with given ID exists in world state
func (s *SmartContract) AssetExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	assetJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}

	return assetJSON != nil, nil
}


// Main function
func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		log.Panicf("Error creating fitcoin chaincode: %v", err)
	}

	if err := chaincode.Start(); err != nil {
		log.Panicf("Error starting fitcoin chaincode: %v", err)
	}
}
