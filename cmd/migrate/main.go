package main

import (
	"forum/db"
	"forum/log"
)

func main() {

	if err := db.Init(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
}
