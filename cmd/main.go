package main

import (
	"log"

	"plata_go_engineer_test_assignment/internal/restapi"
)

func main() {
	if err := restapi.SetupRouter().Run(); err != nil {
		log.Fatalf("HTTP server: %v", err)
	}
}
