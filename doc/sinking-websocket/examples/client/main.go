package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	url := flag.String("url", "ws://127.0.0.1:18082/ws", "服务地址")
	send := flag.String("send", "hello", "连接后发送的文本，传空字符串只接收")
	count := flag.Int("count", 1, "收到多少条消息后退出，0 表示持续接收")
	flag.Parse()

	client, response, err := websocket.DefaultDialer.Dial(*url, nil)
	if err != nil {
		if response != nil {
			log.Printf("握手失败 %s", response.Status)
		}
		log.Fatal(err)
	}
	defer client.Close()

	if *send != "" {
		if err := client.WriteMessage(websocket.TextMessage, []byte(*send)); err != nil {
			log.Fatal(err)
		}
	}
	for i := 0; *count == 0 || i < *count; i++ {
		_, data, err := client.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				return
			}
			log.Fatal(err)
		}
		fmt.Println(string(data))
	}

	payload := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
	_ = client.WriteControl(websocket.CloseMessage, payload, time.Now().Add(time.Second))
}
