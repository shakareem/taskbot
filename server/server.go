package server

import "net/http"

type BotServer struct {
	Server  http.Server
	Storage Storage
}
