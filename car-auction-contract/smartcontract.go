package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing a car auction
type SmartContract struct {
	contractapi.Contract
}

// Vehicle asset
type Vehicle struct {
	DocType string `json:"docType"` // "vehicle"
	VIN     string `json:"vin"`
	Make    string `json:"make"`
	Model   string `json:"model"`
	Color   string `json:"color"`
	Owner   string `json:"owner"` // e.g., "MEMBER001"
}

// Auction asset
type Auction struct {
	DocType       string `json:"docType"` // "auction"
	AuctionID     string `json:"auctionID"`
	VehicleVIN    string `json:"vehicleVIN"`
	Status        string `json:"status"` // "OPEN", "CLOSED"
	ReservePrice  int    `json:"reservePrice"`
	HighestBid    int    `json:"highestBid"`
	HighestBidder string `json:"highestBidder"` // e.g., "MEMBER002"
}

// InitLedger is called when the chaincode is instantiated
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	log.Println("CarAuction Contract Initialized")
	// You could prepopulate vehicles or members here if needed
	return nil
}

// CreateVehicle adds a new vehicle to the ledger
func (s *SmartContract) CreateVehicle(ctx contractapi.TransactionContextInterface, vin string, make string, model string, color string, owner string) error {
	log.Printf("CreateVehicle called for VIN: %s", vin)

	exists, err := s.AssetExists(ctx, vin)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("vehicle %s already exists", vin)
	}

	vehicle := Vehicle{
		DocType: "vehicle",
		VIN:     vin,
		Make:    make,
		Model:   model,
		Color:   color,
		Owner:   owner,
	}

	vehicleJSON, err := json.Marshal(vehicle)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(vin, vehicleJSON)
}

// CreateAuction creates a new auction for a vehicle
func (s *SmartContract) CreateAuction(ctx contractapi.TransactionContextInterface, auctionID string, vin string, reservePriceStr string) error {
	log.Printf("CreateAuction called for ID: %s, VIN: %s", auctionID, vin)

	// Check if auction already exists
	exists, err := s.AssetExists(ctx, auctionID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("auction %s already exists", auctionID)
	}

	// Check if vehicle exists
	vehicle, err := s.GetVehicle(ctx, vin)
	if err != nil {
		return fmt.Errorf("vehicle %s does not exist, cannot create auction", vin)
	}

	reservePrice, err := strconv.Atoi(reservePriceStr)
	if err != nil {
		return fmt.Errorf("reserve price must be a numeric value")
	}

	auction := Auction{
		DocType:       "auction",
		AuctionID:     auctionID,
		VehicleVIN:    vehicle.VIN,
		Status:        "OPEN",
		ReservePrice:  reservePrice,
		HighestBid:    0,
		HighestBidder: "NONE",
	}

	auctionJSON, err := json.Marshal(auction)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(auctionID, auctionJSON)
}

// MakeBid submits a bid for an open auction
func (s *SmartContract) MakeBid(ctx contractapi.TransactionContextInterface, auctionID string, bidAmountStr string, bidderID string) error {
	log.Printf("MakeBid called for Auction: %s by Bidder: %s", auctionID, bidderID)

	bidAmount, err := strconv.Atoi(bidAmountStr)
	if err != nil {
		return fmt.Errorf("bid amount must be a numeric value")
	}

	auction, err := s.GetAuction(ctx, auctionID)
	if err != nil {
		return err
	}

	// Check if auction is open
	if auction.Status != "OPEN" {
		return fmt.Errorf("auction %s is not open", auctionID)
	}

	// Check if bid is the highest
	if bidAmount <= auction.HighestBid {
		return fmt.Errorf("bid of %d is not higher than current highest bid of %d", bidAmount, auction.HighestBid)
	}

	// Update auction with new highest bid
	auction.HighestBid = bidAmount
	auction.HighestBidder = bidderID
	
	auctionJSON, err := json.Marshal(auction)
	if err != nil {
		return err
	}

	log.Printf("New highest bid for %s: %d by %s", auctionID, bidAmount, bidderID)
	return ctx.GetStub().PutState(auctionID, auctionJSON)
}

// CloseAuction closes the auction and transfers ownership if reserve is met
func (s *SmartContract) CloseAuction(ctx contractapi.TransactionContextInterface, auctionID string) error {
	log.Printf("CloseAuction called for: %s", auctionID)

	auction, err := s.GetAuction(ctx, auctionID)
	if err != nil {
		return err
	}

	if auction.Status != "OPEN" {
		return fmt.Errorf("auction %s is already closed", auctionID)
	}

	// Close the auction
	auction.Status = "CLOSED"
	
	// Transfer ownership if reserve price is met and there's a bidder
	if auction.HighestBid >= auction.ReservePrice && auction.HighestBidder != "NONE" {
		log.Printf("Reserve met. Transferring vehicle %s to %s", auction.VehicleVIN, auction.HighestBidder)

		vehicle, err := s.GetVehicle(ctx, auction.VehicleVIN)
		if err != nil {
			return err
		}

		// Update owner
		vehicle.Owner = auction.HighestBidder

		vehicleJSON, err := json.Marshal(vehicle)
		if err != nil {
			return err
		}
		
		// Save the updated vehicle state
		err = ctx.GetStub().PutState(vehicle.VIN, vehicleJSON)
		if err != nil {
			return err
		}
	} else {
		log.Printf("Auction closed for %s. Reserve not met or no bids.", auctionID)
	}

	// Save the closed auction state
	auctionJSON, err := json.Marshal(auction)
	if err != nil {
		return err
	}
	
	return ctx.GetStub().PutState(auctionID, auctionJSON)
}


// --- Query Functions ---

// QueryVehicle returns the vehicle for a given VIN
func (s *SmartContract) QueryVehicle(ctx contractapi.TransactionContextInterface, vin string) (*Vehicle, error) {
	log.Printf("QueryVehicle called for VIN: %s", vin)
	return s.GetVehicle(ctx, vin)
}

// QueryAuction returns the auction for a given ID
func (s *SmartContract) QueryAuction(ctx contractapi.TransactionContextInterface, auctionID string) (*Auction, error) {
	log.Printf("QueryAuction called for ID: %s", auctionID)
	return s.GetAuction(ctx, auctionID)
}

// --- Helper Functions ---

// GetVehicle is an internal helper to retrieve a vehicle
func (s *SmartContract) GetVehicle(ctx contractapi.TransactionContextInterface, vin string) (*Vehicle, error) {
	vehicleJSON, err := ctx.GetStub().GetState(vin)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if vehicleJSON == nil {
		return nil, fmt.Errorf("vehicle %s does not exist", vin)
	}

	var vehicle Vehicle
	err = json.Unmarshal(vehicleJSON, &vehicle)
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

// GetAuction is an internal helper to retrieve an auction
func (s *SmartContract) GetAuction(ctx contractapi.TransactionContextInterface, auctionID string) (*Auction, error) {
	auctionJSON, err := ctx.GetStub().GetState(auctionID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if auctionJSON == nil {
		return nil, fmt.Errorf("auction %s does not exist", auctionID)
	}

	var auction Auction
	err = json.Unmarshal(auctionJSON, &auction)
	if err != nil {
		return nil, err
	}
	return &auction, nil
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
		log.Panicf("Error creating car-auction chaincode: %v", err)
	}

	if err := chaincode.Start(); err != nil {
		log.Panicf("Error starting car-auction chaincode: %v", err)
	}
}
