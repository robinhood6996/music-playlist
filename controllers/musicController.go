package musicController

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"main.go/models"
)

var collection *mongo.Collection
var client *mongo.Client

// Connect with mongo
func Connect(collectionName string) *mongo.Collection {
	// Get connection string from environment variable
	connectionString := os.Getenv("MONGODB_URI")
	if connectionString == "" {
		connectionString = "mongodb://localhost:27017" // Default fallback
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "go-practice" // Default fallback
	}

	// 1. Create client options and apply the URI
	clientOptions := options.Client().ApplyURI(connectionString)

	// 2. Connect to MongoDB (This returns two values: *mongo.Client and error)
	var err error
	client, err = mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	// 3. Ping the database to ensure connection is successful
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to MongoDB!")

	// Using the passed collectionName to select the collection
	collection = client.Database(dbName).Collection(collectionName)
	return collection
}

// Disconnect from MongoDB
func Disconnect() {
	if client != nil {
		if err := client.Disconnect(context.TODO()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		} else {
			log.Println("Disconnected from MongoDB")
		}
	}
}

// --- Internal CRUD Functions ---

func insertMusic(music models.Music) {
	inserted, err := collection.InsertOne(context.Background(), music)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Inserted music with ID:", inserted.InsertedID)
}

func updateOneMusic(musicId string) {
	id, err := primitive.ObjectIDFromHex(musicId)
	if err != nil {
		log.Printf("Invalid ObjectID: %v", err)
		return
	}
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"played": true}}

	result, err := collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Matched %v documents and updated %v documents.\n", result.MatchedCount, result.ModifiedCount)
}

func deleteOneMusic(musicId string) {
	id, err := primitive.ObjectIDFromHex(musicId)
	if err != nil {
		log.Printf("Invalid ObjectID: %v", err)
		return
	}
	filter := bson.M{"_id": id}

	result, err := collection.DeleteOne(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Deleted %v documents in the music collection\n", result.DeletedCount)
}

// Get all musics from the DB
func getAllMusic() []primitive.M {
	// bson.D{{}} finds all documents
	cur, err := collection.Find(context.Background(), bson.D{{}})
	if err != nil {
		log.Fatal(err)
	}
	defer cur.Close(context.Background())

	var musics []primitive.M
	for cur.Next(context.Background()) {
		var music primitive.M
		if err := cur.Decode(&music); err != nil {
			log.Fatal(err)
		}
		musics = append(musics, music)
	}

	if err := cur.Err(); err != nil {
		log.Fatal(err)
	}

	log.Printf("Retrieved %v musics from the database\n", len(musics))
	return musics
}

// --- HTTP Controllers ---

func GetMusicList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	musics := getAllMusic()
	json.NewEncoder(w).Encode(musics)
}

// Create a new music entry with file upload
func CreateMusic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Parse multipart form with 10 MB max memory
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Unable to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get the uploaded file
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type (optional - add more types as needed)
	allowedExtensions := map[string]bool{
		".mp3":  true,
		".wav":  true,
		".flac": true,
		".m4a":  true,
		".ogg":  true,
	}

	fileExt := filepath.Ext(handler.Filename)
	if !allowedExtensions[fileExt] {
		http.Error(w, "Invalid file type. Only audio files are allowed", http.StatusBadRequest)
		return
	}

	// Create uploads directory if it doesn't exist
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		http.Error(w, "Unable to create upload directory", http.StatusInternalServerError)
		return
	}

	// Generate unique filename with timestamp
	timestamp := time.Now().Unix()
	fileName := fmt.Sprintf("%d_%s", timestamp, handler.Filename)
	filePath := filepath.Join(uploadDir, fileName)

	// Create the file on server
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Unable to create file on server", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy uploaded file to destination
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}

	// Get form values
	title := r.FormValue("title")
	artist := r.FormValue("artist")
	album := r.FormValue("album")
	genre := r.FormValue("genre")
	yearStr := r.FormValue("year")
	lengthStr := r.FormValue("length")

	// Validate required fields
	if title == "" || artist == "" {
		// Delete the uploaded file if validation fails
		os.Remove(filePath)
		http.Error(w, "Title and Artist are required fields", http.StatusBadRequest)
		return
	}

	// Parse year and length
	year, _ := strconv.Atoi(yearStr)
	length, _ := strconv.Atoi(lengthStr)

	// Create music object
	music := models.Music{
		Title:    title,
		Artist:   artist,
		Album:    album,
		Genre:    genre,
		Year:     year,
		Length:   length,
		Played:   false,
		Likes:    0,
		Dislikes: 0,
		Path:     filePath,
	}

	// Insert into database
	insertMusic(music)

	// Return response
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Music uploaded successfully",
		"music":   music,
	})
}

// Mark a music as played
func MarkMusicAsPlayed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get ID from URL path parameters
	vars := mux.Vars(r)
	musicId := vars["id"]

	if musicId == "" {
		http.Error(w, "Missing 'id' parameter", http.StatusBadRequest)
		return
	}

	// Validate ObjectID
	if _, err := primitive.ObjectIDFromHex(musicId); err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	updateOneMusic(musicId)
	json.NewEncoder(w).Encode(map[string]string{"message": "Music marked as played"})
}

// Delete a music entry
func DeleteMusic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get ID from URL path parameters
	vars := mux.Vars(r)
	musicId := vars["id"]

	if musicId == "" {
		http.Error(w, "Missing 'id' parameter", http.StatusBadRequest)
		return
	}

	// Validate ObjectID
	if _, err := primitive.ObjectIDFromHex(musicId); err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	deleteOneMusic(musicId)
	json.NewEncoder(w).Encode(map[string]string{"message": "Music deleted successfully"})
}
