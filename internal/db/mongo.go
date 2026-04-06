package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client *mongo.Client
	DB     *mongo.Database
	once   sync.Once
)

// Init establishes the MongoDB connection once per container lifetime.
// Safe to call on every invocation — sync.Once guarantees single execution.
func Init() {
	once.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		uri := os.Getenv("MONGO_URI")
		if uri == "" {
			log.Fatal("MONGO_URI environment variable not set")
		}

		dbName := os.Getenv("MONGO_DB")
		if dbName == "" {
			dbName = "company"
		}

		c, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
		if err != nil {
			log.Fatalf("MongoDB connect error: %v", err)
		}

		if err := c.Ping(ctx, nil); err != nil {
			log.Fatalf("MongoDB ping failed: %v", err)
		}

		client = c
		DB = client.Database(dbName)
		log.Printf("MongoDB connected (cold start) — db: %s", dbName)
	})
}

// GetCollection returns a handle to the named collection.
func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}

// HealthCheck performs a basic health check on the database connection
func HealthCheck(ctx context.Context) error {
	if client == nil || DB == nil {
		return fmt.Errorf("database not initialized")
	}

	// Ping the database
	err := client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Try a simple query to verify collections exist
	col := DB.Collection("employees")
	count, err := col.CountDocuments(ctx, bson.M{}, nil)
	if err != nil {
		return fmt.Errorf("collection query failed: %w", err)
	}

	log.Printf("Database health check passed: %d employees found", count)
	return nil
}
