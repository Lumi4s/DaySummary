package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/Lumi4s/DaySummary/internal/protocol"
	"github.com/Lumi4s/DaySummary/internal/store"
	"github.com/Lumi4s/DaySummary/internal/telegram"
	"github.com/joho/godotenv"
)

type Server struct {
	store *store.Store
}

func main() {
	srv := &Server{store: &store.Store{Dir: "storage_directory"}}

	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load .env file")
	}

	tgBot, err := telegram.CreateBot(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if err != nil {
		log.Printf("%v. Bot features won't be available.", err)
	} else {
		go tgBot.StartBot()
	}

	log.Println(os.Getenv("SERVER_PORT"))

	mux := http.NewServeMux()

	mux.HandleFunc("/events", srv.eventsHandler)

	if err := http.ListenAndServe(":"+os.Getenv("SERVER_PORT"), mux); err != nil && errors.Is(err, http.ErrServerClosed) {
		log.Fatal("server failed: %v", err)
	}
}

func (s *Server) eventsHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var data protocol.BatchRequest
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// TODO: delete later ================
	log.Printf("Device: %s", data.Device)

	for _, event := range data.Events {
		log.Printf("App: %s | Title: %s | Duration: %s",
			event.App,
			event.Title,
			event.Duration(),
		)
	}
	// ==================================

	storage := store.Store{Dir: "storage_directory/"}

	storage.Append(data.Events)

	w.WriteHeader(http.StatusAccepted)
}
