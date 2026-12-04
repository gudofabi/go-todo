package main

import (
	"fmt"
	"log"

	"go-todo/config"
	"go-todo/services"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	db, err := config.ConnectDatabase()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	todoService := &services.TodoService{}

	// Create
	description := "My first Go application"

	todo, err := todoService.Create(
		"Learn Golang",
		&description,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Created:", todo)

	// Find all
	todos, err := todoService.FindAll()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("All todos:", todos)

	// Find by ID
	found, err := todoService.FindByID(todo.ID)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Found:", found)
}
