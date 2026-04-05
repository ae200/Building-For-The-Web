package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gorilla/mux"
)

var dictionary = map[string]string{
	"Go":     "A programming language created by Google.",
	"Gopher": "A software engineer who builds with Go.",
	"Golang": "Another name for Go.",
}

func getDictionary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(dictionary)
}

// This "create" handler function's goal is to take user input via a JSON request body (i.e., payload)
// As a response to calls made to its associated route, this function returns the new state of the recently-updated dictionary
func create(w http.ResponseWriter, r *http.Request) {
	// Set the appropriate Content-Type in the response header
	w.Header().Set("Content-Type", "application/json")

	// Create (but not yet assign values to) for the new entry 
	var newEntry map[string]string

	// Read the HTTP request body
	reqBody, _ := io.ReadAll(r.Body)
	// Encode the request body into a Golang value so that we can work with the data
	json.Unmarshal(reqBody, &newEntry)

	// Iterate over the "newEntry" map
	for k, v := range newEntry {
		if _, ok := dictionary[k]; ok {
			// If the key already exists (i.e., "dictionary" work already exists) in the map, update the HTTP status with a "407 Conflict" message
			// In such a case, we do not update the original "dictionay" map at all
			w.WriteHeader(http.StatusConflict)
		} else {
			// If the key doesn't exist, add it to the "dictionary" map and return a "201 Created" in the header
			dictionary[k] = v
			w.WriteHeader(http.StatusCreated)
		}
	}
	
	// Regardless of successful resource creation or not, return the current state of the "dictionary" map
	json.NewEncoder(w).Encode(dictionary)
}

func main() {
	// Instantiate a new router
	router := mux.NewRouter()
	// Register handler functions to the same path -- but with different methods
	// E.g., only a GET request to /dictionary can invoke the "getDictionary" handler function
	router.HandleFunc("/dictionary", getDictionary).Methods("GET")
	router.HandleFunc("/dictionary", create).Methods("POST")

	fmt.Println("Server is starting on port 3000...")
	// Pass the customer router into ListenAndServe
	http.ListenAndServe(":3000", router)
}