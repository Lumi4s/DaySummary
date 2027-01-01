package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/Lumi4s/DaySummary/internal/winapi"
)

func main() {
	apiwin := winapi.CreateWinapi()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go startWindowPolling(ctx, *apiwin)
	go startSender(ctx)

	<-ctx.Done()
	time.Sleep(1 * time.Second)
	log.Printf("Shutting off...")
}

func startWindowPolling(ctx context.Context, api winapi.Winapi) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Print("startWindowPolling: ctx.Done()")
			return
		case <-ticker.C:
			app, title, ok := api.GetActiveWindow()
			log.Printf("%v\n%v\n%v", app, title, ok)
		}
	}

}

func startSender(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Print("startSender: ctx.Done()")
			return
		case <-ticker.C:
			log.Print("sender tick")
		}
	}
}
