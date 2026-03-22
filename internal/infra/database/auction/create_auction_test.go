package auction_test

import (
	"context"
	"os"
	"testing"
	"time"

	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/infra/database/auction"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestCreateAuction_AutoClose(t *testing.T) {
	// Setup MongoDB connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoURL := os.Getenv("MONGODB_URL")
	if mongoURL == "" {
		mongoURL = "mongodb://admin:admin@localhost:27017/auctions?authSource=admin"
	}

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURL))
	if err != nil {
		t.Skip("MongoDB is not running, skipping integration test:", err)
	}
	defer client.Disconnect(ctx)

	err = client.Ping(ctx, nil)
	if err != nil {
		t.Skip("MongoDB is not pingable, skipping integration test:", err)
	}

	database := client.Database("auctions_test")
	auctionRepo := auction.NewAuctionRepository(database)

	// Set short duration for test
	os.Setenv("AUCTION_DURATION", "2s")
	defer os.Unsetenv("AUCTION_DURATION")

	// Create Auction
	auctionEnt, entityErr := auction_entity.CreateAuction(
		"Test Product",
		"Test Category",
		"Test Description",
		auction_entity.New,
	)
	if entityErr != nil {
		t.Fatalf("expected no error creating auction entity, got %v", entityErr)
	}

	errRepo := auctionRepo.CreateAuction(context.Background(), auctionEnt)
	if errRepo != nil {
		t.Fatalf("expected no error saving auction, got %v", errRepo)
	}

	// Wait a bit to ensure the auction was created successfully and is still active
	time.Sleep(500 * time.Millisecond)

	foundAuction, errFind := auctionRepo.FindAuctionById(context.Background(), auctionEnt.Id)
	if errFind != nil {
		t.Fatalf("expected no error finding auction, got %v", errFind)
	}
	if foundAuction.Status != auction_entity.Active {
		t.Errorf("expected auction to be Active, got %v", foundAuction.Status)
	}

	// Wait for AUCTION_DURATION to pass
	time.Sleep(2 * time.Second)

	// Verify that the status changed automatically
	foundAuctionAfter, errFindAfter := auctionRepo.FindAuctionById(context.Background(), auctionEnt.Id)
	if errFindAfter != nil {
		t.Fatalf("expected no error finding auction after sleep, got %v", errFindAfter)
	}
	if foundAuctionAfter.Status != auction_entity.Completed {
		t.Errorf("expected auction to be Completed (closed), got %v", foundAuctionAfter.Status)
	}
}
