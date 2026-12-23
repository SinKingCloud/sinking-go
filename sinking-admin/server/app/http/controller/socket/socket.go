package socket

import (
	"server/app/service"
	"server/app/util/context"
)

func Socket(c *context.Context) {
	token := c.Request.Header.Get("Sec-Websocket-Protocol")
	if token == "" {
		c.Error("token验证失败")
		return
	}
	server, err := service.Socket.Server(token)
	if err != nil {
		c.Error(err.Error())
		return
	}
	server.ServeHTTP(c.Writer, c.Request)
}
