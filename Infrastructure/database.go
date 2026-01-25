package infrastructure

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConnectDB() *mongo.Client {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// err = client.Connect(ctx) // mongo.Connect already connects
	// if err != nil {
	// 	log.Fatal(err)
	// }

	//ping the database
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to MongoDB!")
	return client
}

//Client Instance
var DB *mongo.Client = ConnectDB()

//GetCollection
func GetCollection(client *mongo.Client, collectionName string) *mongo.Collection {
	collection := client.Database("fmsdb").Collection(collectionName)
	return collection
}
