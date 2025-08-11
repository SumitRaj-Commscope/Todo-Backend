package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Todo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

var client *mongo.Client
var collection *mongo.Collection
var ctx context.Context

func connectDB() {
	uri := "mongodb://admin:admin123@mongo:27017"
	clientOptions := options.Client().ApplyURI(uri)

	ctx, _ = context.WithTimeout(context.Background(), 10*time.Second)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}
	collection = client.Database("todo_app").Collection("todos")
	fmt.Println("Connected to MongoDB")
}

func disconnectDB() {
	if client != nil {
		if err := client.Disconnect(ctx); err != nil {
			log.Printf("Failed to disconnect MongoDB client: %v", err)
		} else {
			fmt.Println("Disconnected from MongoDB")
		}
	}
}

// CORS middleware function
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Allow all origins (for development - customize for production)
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Allow specific methods
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// Allow specific headers
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Call the next handler
		next(w, r)
	}
}

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "The Go server for Todo App is running")
}
func addTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var todo Todo
	err := json.NewDecoder(r.Body).Decode(&todo)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Print to terminal
	fmt.Printf("Received Todo:\n")
	fmt.Printf("Title: %s\n", todo.Title)
	fmt.Printf("Description: %s\n", todo.Description)
	fmt.Printf("-------------------\n")
	if addTodoToDB(todo) {
		fetchDataFromDB()
		response := map[string]interface{}{
			"status":  "success",
			"message": "Todo received successfully",
			"todo":    todo,
		}
		json.NewEncoder(w).Encode(response)
	} else {
		response := map[string]interface{}{
			"status":  "error",
			"message": "Failed to insert todo",
		}
		json.NewEncoder(w).Encode(response)
	}
}
func addTodoToDB(todo Todo) bool {
	ctx, _ = context.WithTimeout(context.Background(), 10*time.Second)
	_, err := collection.InsertOne(ctx, todo)
	if err != nil {
		log.Fatalf("Failed to insert todo: %v", err)
		return false
	}
	fmt.Println("Todo inserted successfully")

	return true
}
func fetchDataFromDB() []Todo {
	ctx, _ = context.WithTimeout(context.Background(), 10*time.Second)

	cursor, err := collection.Find(ctx, bson.D{})
	if err != nil {
		log.Fatalf("Failed to fetch data from MongoDB: %v", err)
		fmt.Println("Failed to fetch data from MongoDB")
		return []Todo{}
	}
	defer cursor.Close(ctx)

	var todos []Todo
	for cursor.Next(ctx) {
		var todo Todo
		if err := cursor.Decode(&todo); err != nil {
			log.Fatalf("Failed to decode todo: %v", err)
			fmt.Println("Failed to decode todo")
			return []Todo{}
		}
		todos = append(todos, todo)
	}
	fmt.Println(todos)
	if err := cursor.Err(); err != nil {
		log.Fatalf("Error during cursor iteration: %v", err)
		return []Todo{}
	}
	fmt.Println("Todos fetched successfully")
	return todos
}

func getTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	todos := fetchDataFromDB()
	response := map[string]interface{}{
		"status":  "success",
		"message": "Todos fetched successfully",
		"todos":   todos,
	}
	json.NewEncoder(w).Encode(response)
	fmt.Println("Todos fetched successfully")
}
func main() {
	connectDB()
	defer disconnectDB()

	http.HandleFunc("/", enableCORS(homePage))
	http.HandleFunc("/add-todos", enableCORS(addTodo))
	http.HandleFunc("/get-todos", enableCORS(getTodos))

	fmt.Println("Server running on port 5000")
	if err := http.ListenAndServe(":5000", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
