package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
)

// Variables here are for the input side of the house
/*
var id_Reader int
var priority_Reader int
var title_Reader string
var description_Reader string

*/

// struct that holds our json task.
type Task struct {
	ID          int    `json:"ID"`          // Should auto ascend,  and this will be fun to work on...
	Priority    int    `json:"Priority"`    // 1,2,3
	Title       string `json:"Title"`       // self explanatory
	Description string `json:"Description"` // self explanatory

}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var id int
	var t Task // variable of type task

	fmt.Println("Welcome to tasks")
	fmt.Print("Enter task ID: ")
	scanner.Scan()

	idtext := scanner.Text()

	// convert idtext to int.
	// Atoi returns the integer value and an error
	idtext, err := strconv.Atoi(id)

	if err != nil {
		fmt.Println("Error during conversion of ID input to integer:", err)
		return
	}

	fmt.Print("Enter priority (1-3): ")
	fmt.Scanln(t.Priority)

	fmt.Print("Enter task title: ")
	fmt.Scanln(t.Title)

	// this will need to be bufio I think down the road.
	fmt.Print("Enter task description: ")
	fmt.Scanln(t.Description)

	fmt.Printf("Scanned User: %+v\n", t) // The %+v format verb includes field names

	// MarshalIndent converts the struct to a []byte slice
	// The parameters set an empty prefix and a single space for indentation
	/*
		b, err := json.MarshalIndent(Task, "", " ")
		if err != nil {
			log.Fatalf("marshaling error: %s", err)
	*/

}

func dummy() {
	fmt.Println("Starting app")
	log.Println("Logging enabled")
	fmt.Println("Executable:", os.Args[0])

	data := map[string]string{
		"status": "ok",
	}

	b, _ := json.Marshal(data)
	fmt.Println(string(b))
}
