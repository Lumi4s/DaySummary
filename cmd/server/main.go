package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load .env file")
	}

	log.Println(os.Getenv("SERVER_PORT"))

	http.ListenAndServe(":"+os.Getenv("SERVER_PORT"), nil)
}
