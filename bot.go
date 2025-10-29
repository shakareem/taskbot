package main

import (
	"context"
	"log"

	"gitlab.vk-golang.ru/vk-golang/lectures/04_net2/99_hw/taskbot/server" //TODO: change to hw4/server
)

var (
	BotToken   = "XXX"
	WebhookURL = "https://525f2cb5.ngrok.io"
)

func startTaskBot(ctx context.Context) error {
	storage := server.NewInMemoryStorage()
	server := server.NewBotServer(storage, BotToken)

	errChan := make(chan error)

	go func(errChan chan<- error) {
		log.Println("Starting server")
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
