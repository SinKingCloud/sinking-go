package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	ws "github.com/SinKingCloud/sinking-go/sinking-websocket"
)

//go:embed index.html
var page []byte

var validID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

func localOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin == "" || origin == "http://"+r.Host
}

func main() {
	registry := ws.NewRegistry()
	socket := ws.NewServer(
		ws.WithOriginValidator(localOrigin),
		ws.WithReadLimit(4096),
		ws.WithConnectionIDResolver(func(r *http.Request) (string, error) {
			// 本机演示允许自选昵称，实际服务应从已经验证的身份中取 ID。
			id := r.URL.Query().Get("id")
			if !validID.MatchString(id) {
				return "", errors.New("invalid id")
			}
			return id, nil
		}),
		ws.WithConnectHandler(func(c *ws.Connection) error {
			registry.Store(c.ID(), c)
			return c.SendJSON(map[string]string{"type": "ready", "id": c.ID()})
		}),
		ws.WithDisconnectHandler(func(c *ws.Connection, err error) {
			registry.DeleteIfMatch(c.ID(), c)
			log.Printf("断开连接 id=%s err=%v", c.ID(), err)
		}),
	)

	mux := http.NewServeMux()
	mux.Handle("GET /ws", socket)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("POST /send/{id}", func(w http.ResponseWriter, r *http.Request) {
		message, ok := readNotification(w, r)
		if !ok {
			return
		}
		c, found := registry.Load(r.PathValue("id"))
		if !found {
			http.Error(w, "offline", http.StatusNotFound)
			return
		}
		err := c.TrySendJSON(message)
		switch {
		case errors.Is(err, ws.ErrSendQueueFull):
			http.Error(w, "queue full", http.StatusTooManyRequests)
		case errors.Is(err, ws.ErrConnectionClosed):
			registry.DeleteIfMatch(c.ID(), c)
			http.Error(w, "offline", http.StatusNotFound)
		case err != nil:
			http.Error(w, "send failed", http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusAccepted)
			_, _ = io.WriteString(w, "queued\n")
		}
	})
	mux.HandleFunc("POST /broadcast", func(w http.ResponseWriter, r *http.Request) {
		message, ok := readNotification(w, r)
		if !ok {
			return
		}
		result, err := registry.BroadcastJSON(message)
		if err != nil {
			http.Error(w, "broadcast failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	server := &http.Server{
		Addr:              "127.0.0.1:18083",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("推送示例 http://%s/?id=alice", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func readNotification(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	if !localOrigin(r) {
		http.Error(w, "origin rejected", http.StatusForbidden)
		return nil, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	text := strings.TrimSpace(string(body))
	if err != nil || !utf8.Valid(body) || text == "" {
		http.Error(w, "expected 1 to 4096 bytes of UTF-8 text", http.StatusBadRequest)
		return nil, false
	}
	return map[string]string{"type": "notice", "text": text}, true
}
