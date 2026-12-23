package main

import (
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"

	web "github.com/SinKingCloud/sinking-go/sinking-web"
)

func main() {
	// 在随机回环端口提供本地上游，便于观察转发后的请求。
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(r.Method + " " + r.URL.RequestURI() + "\n"))
	}))
	defer upstream.Close()

	r := web.Default()
	r.GET("/", func(c *web.Context) {
		c.String(http.StatusOK, "试试 /origin/books?page=2 和 WebSocket /events\n")
	})
	r.PROXY("/origin/*path", upstream.URL, nil, func(r *http.Request, _ http.ResponseWriter, _ *httputil.ReverseProxy) {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/origin")
		r.URL.RawPath = ""
	}, func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "上游暂不可用", http.StatusBadGateway)
	})
	r.GET("/events", func(c *web.Context) {
		if !strings.EqualFold(c.Request.Header.Get("Upgrade"), "websocket") {
			c.Fail(http.StatusBadRequest, "请使用 WebSocket 客户端")
			return
		}
		// 对接文档库中的 Sinking-WebSocket 回显示例，保留浏览器访问的 Host。
		err := c.WebSocketProxy("ws://127.0.0.1:18082/ws", nil, func(r *http.Request, _ http.ResponseWriter) {
			r.Host = c.Request.Host
		}, nil)
		if err != nil {
			log.Println("WebSocket 转发结束", err)
		}
	})
	if err := r.Run("127.0.0.1:18081"); err != nil {
		log.Print(err)
	}
}
