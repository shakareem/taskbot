package server

import "net/http"

type BotServer struct {
	Server  http.Server
	Storage Storage
}

const PORT = ":8081"

var mux = http.DefaultServeMux

func NewBotServer(storage Storage) *BotServer {
	return &BotServer{
		Server:  http.Server{Addr: PORT, Handler: mux},
		Storage: storage,
	}
}
