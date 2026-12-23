package main

import (
	_ "embed"
	"log"
	"net/http"
	"time"

	ws "github.com/SinKingCloud/sinking-go/sinking-websocket"
)

//go:embed index.html
var page []byte

func main() {
	socket := ws.NewServer(
		ws.WithReadLimit(64<<10),
		ws.WithOriginValidator(func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "" || origin == "http://"+r.Host
		}),
		ws.WithMessageHandler(func(c *ws.Connection, m ws.Message) error {
			return c.Send(m.Type, m.Payload)
		}),
	)

	mux := http.NewServeMux()
	mux.Handle("GET /ws", socket)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	server := &http.Server{
		Addr:              "127.0.0.1:18082",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("回显示例 http://%s/", server.Addr)
	log.Fatal(server.ListenAndServe())
}
