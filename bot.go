package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"gitlab.vk-golang.ru/vk-golang/lectures/04_net2/99_hw/taskbot/server"
)

var (
	BotToken   = os.Getenv("TELEGRAM_BOT_TOKEN")
	WebhookURL = "no webhook" // set manually for now
)

func startTaskBot(ctx context.Context) error {
	storage := server.NewInMemoryStorage()
	server := server.NewBotServer(storage, BotToken)

	log.Println("Setting webhook to", WebhookURL)
	if err := server.SetWebhook(WebhookURL); err != nil {
		return fmt.Errorf("failed to set webhook: %w", err)
	}
	log.Println("Webhook set successfully")

	errChan := make(chan error)

	go func(errChan chan<- error) {
		log.Println("Starting server on port 8081")
		err := server.Server.ListenAndServe()
		if err != nil {
			log.Println("Failed to start server")
			errChan <- err
		}
	}(errChan)

	select {
	case <-ctx.Done():
		return nil
	case err := <-errChan:
		return err
	}
}

func main() {
	err := startTaskBot(context.Background())
	if err != nil {
		panic(err)
	}
}
