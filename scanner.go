package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// Define a struct with JSON tags to control field names in the output
type Flight struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Price       int    `json:"price"`
}

func main() {
	flight := Flight{
		Origin:      "GLA",
		Destination: "JFK",
		Price:       2000,
	}

	// MarshalIndent converts the struct to a []byte slice
	// The parameters set an empty prefix and a single space for indentation
	b, err := json.MarshalIndent(flight, "", " ")
	if err != nil {
		log.Fatalf("marshaling error: %s", err)
	}

	// Convert the byte slice to a string and print it
	fmt.Println(string(b))
}
