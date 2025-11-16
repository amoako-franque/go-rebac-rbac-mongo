package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("To seed the database, run from the project root:")
	fmt.Println("  go run . -seed")
	fmt.Println("")
	fmt.Println("Or use the API endpoint after starting the server:")
	fmt.Println("  curl -X POST http://localhost:4000/seed")
	os.Exit(0)
}
