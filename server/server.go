package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"

	tgbotapi "github.com/skinass/telegram-bot-api/v5"
)

type BotServer struct {
	Server   http.Server
	Storage  Storage
	BotToken string
}

const Port = ":8081"

func (s *BotServer) SetWebhook(webhookURL string) error {
	apiURL := fmt.Sprintf(tgbotapi.APIEndpoint, s.BotToken, "setWebhook")

	values := url.Values{}
	values.Set("url", webhookURL)

	resp, err := http.PostForm(apiURL, values)
	if err != nil {
		return fmt.Errorf("failed to set webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook setup failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func NewBotServer(storage Storage, botToken string) *BotServer {
	s := &BotServer{
		Server: http.Server{
			Addr: Port,
		},
		Storage:  storage,
		BotToken: botToken,
	}

	s.Server.Handler = http.HandlerFunc(s.handleRequests)

	return s
}

func (s *BotServer) handleRequests(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	log.Printf("Received %s request from %s\n", r.Method, r.RemoteAddr)

	if r.Method != http.MethodPost {
		log.Printf("Wrong method: %s\n", r.Method)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read body: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Printf("Received update: %s\n", string(data))

	upd := &tgbotapi.Update{}
	err = json.Unmarshal(data, upd)
	if err != nil {
		log.Printf("Failed to parse update: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if upd.Message == nil {
		log.Println("Update contains no message")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	s.handleMessage(upd.Message)
}

func (s *BotServer) sendMessage(chatID int64, text string) {
	apiURL := fmt.Sprintf(tgbotapi.APIEndpoint, s.BotToken, "sendMessage")

	values := url.Values{}
	values.Set("chat_id", strconv.FormatInt(chatID, 10))
	values.Set("text", text)

	resp, _ := http.PostForm(apiURL, values)
	if resp != nil {
		defer resp.Body.Close()
	}
}
