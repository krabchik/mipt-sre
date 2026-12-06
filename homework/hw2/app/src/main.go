package main

import (
	"log"
	"time"

	"github.com/joho/godotenv"
)

var cfg *Config

func main() {
	godotenv.Load()

	var err error

	cfg, err = NewConfig()
	if err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	log.Println("Initial delay 1s")
	time.Sleep(1 * time.Second)

	err = serve()

	if err != nil {
		log.Fatalf("Error shutting down server: %v", err)
	}

	log.Println("Shutting down delay 1s")
	time.Sleep(1 * time.Second)
}
