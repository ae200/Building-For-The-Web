package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Customer struct {
	ID        int
	Name      string
	Role      string
	Email     string
	Phone     string
	Contacted bool
}
// 2. Mock database (slice)
var customers []Customer

// 3. Seed function (preload data)
func seedData() {
	customers = []Customer{
		{
			ID:        1,
			Name:      "Alice Johnson",
			Role:      "Manager",
			Email:     "alice@example.com",
			Phone:     "123-456-7890",
			Contacted: true,
		},
		{
			ID:        2,
			Name:      "Bob Smith",
			Role:      "Developer",
			Email:     "bob@example.com",
			Phone:     "234-567-8901",
			Contacted: false,
		},
		{
			ID:        3,
			Name:      "Charlie Brown",
			Role:      "Designer",
			Email:     "charlie@example.com",
			Phone:     "345-678-9012",
			Contacted: true,
		},
	}
}

func getCustomers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(customers)
}

func deleteCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := mux.Vars(r)["id"]

	id, err := strconv.Atoi(idParam)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	for i, c := range customers {
		if c.ID == id {
			// Remove element from slice
			customers = append(customers[:i], customers[i+1:]...)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(customers)
			return
		}
	}

	// If not found
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"message": "Customer not found"})
}

func createCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var newCustomer Customer

	// Decode request body directly into struct
	err := json.NewDecoder(r.Body).Decode(&newCustomer)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Check for duplicate ID
	for _, c := range customers {
		if c.ID == newCustomer.ID {
			w.WriteHeader(http.StatusConflict) // 409
			json.NewEncoder(w).Encode(map[string]string{"error": "Customer ID already exists"})
			return
		}
	}

	// Add new customer
	customers = append(customers, newCustomer)

	w.WriteHeader(http.StatusCreated) // 201
	json.NewEncoder(w).Encode(newCustomer)
}

func main() {
	seedData() // <-- IMPORTANT

	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/customers", getCustomers).Methods("GET")
	router.HandleFunc("/deleteCustomer/{id}", deleteCustomer).Methods("DELETE")
    router.HandleFunc("/dictionary", createCustomer).Methods("POST")

	fmt.Println("Server is starting on port 3000...")
	log.Fatal(http.ListenAndServe(":3000", router))
}