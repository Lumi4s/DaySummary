package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load .env file")
	}

	server_addr := os.Getenv("SERVER_IP")

	log.Println(server_addr)
}
