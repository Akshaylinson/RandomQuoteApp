package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author,omitempty"`
}

var quotes = []Quote{
	{"Do what you can, with what you have, where you are.", "Theodore Roosevelt"},
	{"The best way to predict the future is to invent it.", "Alan Kay"},
	{"Stay hungry, stay foolish.", "Steve Jobs"},
	{"Code is like humor. When you have to explain it, it's bad.", "Cory House"},
	{"Don't watch the clock; do what it does. Keep going.", "Sam Levenson"},
	{"Simplicity is the soul of efficiency.", "Austin Freeman"},
	{"Dream big. Start small. Act now.", "Robin Sharma"},
	{"The only way to do great work is to love what you do.", "Steve Jobs"},
	{"Innovation distinguishes between a leader and a follower.", "Steve Jobs"},
	{"Your time is limited, don't waste it living someone else's life.", "Steve Jobs"},
}

func randomQuoteHandler(w http.ResponseWriter, r *http.Request) {
	rand.Seed(time.Now().UnixNano())
	quote := quotes[rand.Intn(len(quotes))]

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	
	if err := json.NewEncoder(w).Encode(quote); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ok"}`)
}

func main() {
	// Serve static files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	// API endpoints
	http.HandleFunc("/api/quote", randomQuoteHandler)
	http.HandleFunc("/health", healthCheckHandler)

	// Server configuration
	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}