package routes

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"zendx.io/P2P-Drive/models"
	"zendx.io/P2P-Drive/sec"
)

const (
	databaseName    = "P2P"
	usersCollection = "Users"
	filesCollection = "User_Files"
	dateLayout      = time.RFC3339
)

// MongoDb stores the MongoDB client used by route handlers.
type MongoDb struct {
	Client *mongo.Client
}

// Connection opens a MongoDB connection using MONGO_URI.
func Connection() (*MongoDb, error) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		return nil, errors.New("MONGO_URI is not set")
	}

	serverAPIOptions := options.ServerAPI(options.ServerAPIVersion1)
	clientOptions := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPIOptions)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}

	return &MongoDb{Client: client}, nil
}

// DBregister inserts a new user record.
func (connection *MongoDb) DBregister(userInfo *models.RegisterRequest) error {
	coll := connection.Client.Database(databaseName).Collection(usersCollection)

	userInfo.Token = uuid.NewString()
	userInfo.LastLogin = time.Now().UTC().Format(dateLayout)
	userInfo.UserPassword = sec.EncryptPass(userInfo.UserPassword)

	doc := bson.M{
		"_id":          userInfo.Email,
		"Username":     userInfo.Username,
		"UserPassword": userInfo.UserPassword,
		"Number":       userInfo.Number,
		"Email":        userInfo.Email,
		"Fname":        userInfo.FirstName,
		"Lname":        userInfo.LastName,
		"Token":        userInfo.Token,
		"LastLogin":    userInfo.LastLogin,
	}

	_, err := coll.InsertOne(context.Background(), doc)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

// DBemailExists checks whether a user email is already registered.
func (connection *MongoDb) DBemailExists(email string) (bool, error) {
	coll := connection.Client.Database(databaseName).Collection(usersCollection)

	var result struct {
		Email string `bson:"Email"`
	}
	err := coll.FindOne(context.Background(), bson.M{"_id": email}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check email: %w", err)
	}
	return true, nil
}

// Login verifies credentials and returns the user's owner token.
func (connection *MongoDb) Login(user *models.LoginRequest) (string, error) {
	coll := connection.Client.Database(databaseName).Collection(usersCollection)

	var result models.RegisterRequest
	err := coll.FindOne(context.Background(), bson.M{"Email": user.Username}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", errors.New("invalid username or password")
	}
	if err != nil {
		return "", fmt.Errorf("find user: %w", err)
	}

	if result.UserPassword != sec.EncryptPass(user.UserPassword) {
		return "", errors.New("invalid username or password")
	}

	_, err = coll.UpdateOne(
		context.Background(),
		bson.M{"_id": result.Email},
		bson.M{"$set": bson.M{"LastLogin": time.Now().UTC().Format(dateLayout)}},
	)
	if err != nil {
		return "", fmt.Errorf("update last login: %w", err)
	}

	return result.Token, nil
}

// GetUserFiles returns files associated with an owner token.
func (connection *MongoDb) GetUserFiles(owner string) ([]models.AddResponse, error) {
	coll := connection.Client.Database(databaseName).Collection(filesCollection)

	cursor, err := coll.Find(context.Background(), bson.M{"Owner": owner})
	if err != nil {
		return nil, fmt.Errorf("find user files: %w", err)
	}
	defer cursor.Close(context.Background())

	files := make([]models.AddResponse, 0)
	for cursor.Next(context.Background()) {
		var result models.AddResponse
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("decode user file: %w", err)
		}
		files = append(files, result)
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor user files: %w", err)
	}

	return files, nil
}

// DBupload stores file metadata returned by IPFS.
func (connection *MongoDb) DBupload(file models.AddResponse) error {
	coll := connection.Client.Database(databaseName).Collection(filesCollection)

	doc := bson.M{
		"Hash":  file.Hash,
		"Name":  file.Name,
		"Size":  file.Size,
		"Link":  file.Link,
		"Owner": file.Owner,
	}
	_, err := coll.InsertOne(context.Background(), doc)
	if err != nil {
		return fmt.Errorf("insert file metadata: %w", err)
	}
	return nil
}

// CloseClientDB closes the MongoDB client.
func (connection *MongoDb) CloseClientDB() {
	if connection == nil || connection.Client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = connection.Client.Disconnect(ctx)
}

// CheckLastLogin rotates tokens for users whose LastLogin is older than four days.
func (connection *MongoDb) CheckLastLogin() error {
	coll := connection.Client.Database(databaseName).Collection(usersCollection)

	cutoff := time.Now().UTC().Add(-4 * 24 * time.Hour).Format(dateLayout)
	cursor, err := coll.Find(context.Background(), bson.M{"LastLogin": bson.M{"$lt": cutoff}})
	if err != nil {
		return fmt.Errorf("find stale logins: %w", err)
	}
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var result bson.M
		if err := cursor.Decode(&result); err != nil {
			return fmt.Errorf("decode stale login: %w", err)
		}
		_, err := coll.UpdateOne(
			context.Background(),
			bson.M{"_id": result["_id"]},
			bson.M{"$set": bson.M{"Token": uuid.NewString()}},
		)
		if err != nil {
			return fmt.Errorf("update stale login token: %w", err)
		}
	}
	return cursor.Err()
}
