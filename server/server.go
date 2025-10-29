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

	answer, err := s.handleMessage(upd.Message.From.UserName, upd.Message.Text)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	respBody, err := json.Marshal(&answer)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	_, err = w.Write(respBody)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
