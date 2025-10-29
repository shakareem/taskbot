package server

import (
	"encoding/json"
	"io"
	"net/http"

	tgbotapi "github.com/skinass/telegram-bot-api/v5"
)

type BotServer struct {
	Server  http.Server
	Storage Storage
}

const PORT = ":8081"

func NewBotServer(storage Storage) *BotServer {
	s := &BotServer{
		Server: http.Server{
			Addr: PORT,
		},
		Storage: storage,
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

	err = s.handleMessage(upd.Message)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// надо отправлять POST с двумя form value: chat_id и text
	// w.Write([]byte(answer))
}

func (s *BotServer) sendMessage(chatID int64, text string) {
	// TODO
}
