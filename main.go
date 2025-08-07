package main

import (
	"log"
	"net/http"

	"RSSAggregator/aggregator"
	"RSSAggregator/db"
	"RSSAggregator/handlers"
)

// Simple CORS middleware that actually works
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")
}

// rootHandler handles the root endpoint
func rootHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(405)
		w.Write([]byte(`{"status": 405, "message": "Method not allowed"}`))
		return
	}

	aggregator.AggregateRefresher()

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("Welcome to the RSS Aggregator!"))
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

// main function sets up the HTTP server and routes
func main() {

	db.InitializeDatabase()

	// Register handlers directly
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/articles", handlers.ArticlesHandler)
	http.HandleFunc("/articles/{articleId}", handlers.ArticlesHandlerById)
	http.HandleFunc("/sources", handlers.SourcesHandler)

	log.Println("Server starting on port 8080...")
	log.Println("Simple CORS enabled")

	http.ListenAndServe(":8080", nil)
}
