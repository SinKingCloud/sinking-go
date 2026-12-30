package route

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"server/app/util/daemon"
	"server/global"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Server 监听端口和处理中的请求由同一实例管理。
type Server struct {
	listener net.Listener
	engine   *sinking_web.Engine
	server   *http.Server
	done     chan struct{}
	serveErr error
	requests sync.RWMutex
	stopped  bool
}

// Close 仅在启动中断、监听器尚未交给 Serve 时释放端口。
func (s *Server) Close() {
	if s.listener != nil {
		_ = s.listener.Close()
		s.listener = nil
	}
}

// ServeHTTP 连接被强制关闭后，正在提交事务的处理函数仍需运行到结束。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requests.RLock()
	if s.stopped {
		s.requests.RUnlock()
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	defer s.requests.RUnlock()
	s.engine.ServeHTTP(w, r)
}

// Run 等待停止通知或监听异常。
func (s *Server) Run(lifecycle daemon.Lifecycle) error {
	select {
	case <-lifecycle.Stop:
		return nil
	default:
	}
	s.start()
	var err error
	if lifecycle.Ready != nil {
		err = lifecycle.Ready()
	}
	if err == nil {
		select {
		case <-lifecycle.Stop:
		case <-s.done:
		}
	}
	return errors.Join(err, s.stop())
}

// start 接管已绑定的端口，开始处理请求。
func (s *Server) start() {
	listener := s.listener
	s.listener = nil
	s.server = &http.Server{
		ErrorLog:          global.App.Log,
		Addr:              listener.Addr().String(),
		Handler:           s,
		ReadTimeout:       time.Minute,
		ReadHeaderTimeout: time.Minute,
		WriteTimeout:      time.Minute,
		IdleTimeout:       time.Minute,
	}
	sinking_web.Author(s.engine, s.server.Addr)
	s.done = make(chan struct{})
	go func() {
		defer close(s.done)
		if err := s.server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			s.serveErr = err
		}
	}()
}

// stop 停止接收请求，强制断开超时连接后仍要等待处理函数返回。
func (s *Server) stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := s.server.Shutdown(ctx)
	if err != nil {
		global.App.Log.Println("HTTP 服务关闭异常", err)
		err = s.server.Close()
	}
	<-s.done
	s.requests.Lock()
	s.stopped = true
	s.requests.Unlock()
	return errors.Join(s.serveErr, err)
}
