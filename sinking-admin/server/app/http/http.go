package http

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"server/app/http/route"
	"server/app/util/daemon"
	"server/global"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Server 安装和业务共用同一个监听端口。
type Server struct {
	net.Listener
}

// NewServer 端口被占用时直接返回错误。
func NewServer() (*Server, error) {
	listener, err := net.Listen("tcp", global.App.ServerAddr())
	if err != nil {
		return nil, err
	}
	return &Server{Listener: listener}, nil
}

// Run 加载路由并启动 HTTP 服务。
func (s *Server) Run(lifecycle daemon.Lifecycle, installed bool) error {
	select {
	case <-lifecycle.Stop:
		return nil
	default:
	}
	r := route.New()
	var handler http.Handler = r
	if installed {
		route.LoadApp(r)
	} else {
		app := route.New()
		ready := make(chan struct{})
		route.LoadInstall(r, lifecycle.Stop, func() {
			route.LoadApp(app)
			close(ready)
		})
		handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			select {
			case <-ready:
				app.ServeHTTP(w, req)
			default:
				r.ServeHTTP(w, req)
			}
		})
	}
	sinking_web.Author(r, s.Addr().String())

	// 强制断开连接后仍要等请求结束，升级后的连接交给 Socket 服务。
	var connections sync.WaitGroup
	server := &http.Server{
		ErrorLog:     global.App.Log,
		Handler:      handler,
		ReadTimeout:  time.Minute,
		WriteTimeout: time.Minute,
		ConnState: func(_ net.Conn, state http.ConnState) {
			switch state {
			case http.StateNew:
				connections.Add(1)
			case http.StateClosed, http.StateHijacked:
				connections.Done()
			}
		},
	}
	done := make(chan struct{})
	var serveErr error
	go func() {
		defer close(done)
		if err := server.Serve(s.Listener); !errors.Is(err, http.ErrServerClosed) {
			serveErr = err
		}
	}()

	var err error
	if lifecycle.Ready != nil {
		err = lifecycle.Ready()
	}
	if err == nil {
		select {
		case <-lifecycle.Stop:
		case <-done:
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if shutdownErr := server.Shutdown(ctx); shutdownErr != nil {
		global.App.Log.Println("HTTP 服务关闭异常", shutdownErr)
		err = errors.Join(err, server.Close())
	}
	<-done
	connections.Wait()
	return errors.Join(err, serveErr)
}
