package server

import (
	"encoding/json"
	"fmt"
	"io"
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

const PORT = ":8081"

func NewBotServer(storage Storage, botToken string) *BotServer {
	s := &BotServer{
		Server: http.Server{
			Addr: PORT,
		},
		Storage:  storage,
		BotToken: botToken,
	}

	s.Server.Handler = http.HandlerFunc(s.handleRequests)

	return s
}

func (s *BotServer) handleRequests(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	upd := &tgbotapi.Update{}
	err = json.Unmarshal(data, upd)
	if err != nil {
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
