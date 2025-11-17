package main

import (
	"log"

	"shipsnpacks/internal/app"
)

// @title Ships n Packs UI
// @version 1.0
// @description Web UI for managing pack sizes and running calculations.
// @BasePath /
func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
