package main

import (
	"context"
	"errors"
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	web "github.com/SinKingCloud/sinking-go/sinking-web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18080", "监听地址")
	flag.Parse()

	r := web.New()
	r.Use(web.Logger(), web.Recovery())
	r.GET("/health", func(c *web.Context) {
		c.JSON(http.StatusOK, web.H{"ok": true})
	})

	api := r.Group("/api").Group("/v1")
	api.Use(func(c *web.Context) {
		id := c.Request.Header.Get("X-Request-ID")
		if id == "" {
			id = "local"
		}
		c.Set("request_id", id)
		c.SetHeader("X-Request-ID", id)
		c.Next()
	})
	api.GET("/books", listBooks)
	api.GET("/books/:id", getBook)
	api.POST("/preview", preview)
	api.POST("/form", form)
	api.GET("/paths/*path", func(c *web.Context) {
		c.JSON(http.StatusOK, web.H{"path": c.Param("path")})
	})

	quota := r.Group("/quota")
	limiter := web.NewLimitRate(2, 2)
	quota.Use(func(c *web.Context) {
		if limiter.Check(1) {
			c.Fail(http.StatusTooManyRequests, "请求过于频繁")
			return
		}
		c.Next()
	})
	quota.GET("/ping", func(c *web.Context) {
		c.String(http.StatusOK, "pong\n")
	})

	r.SetFuncMap(template.FuncMap{"upper": strings.ToUpper})
	r.LoadHtmlGlob("views/*.tmpl")
	r.GET("/welcome", func(c *web.Context) {
		c.HTML(http.StatusOK, "welcome.tmpl", web.H{"name": c.DefaultQuery("name", "Go")})
	})
	r.Static("/assets", "./assets")
	r.GET("/download", func(c *web.Context) {
		c.SetHeader("Content-Disposition", `attachment; filename="guide.txt"`)
		http.ServeFile(c.Writer, c.Request, "assets/guide.txt")
	})
	r.MaxMultipartMemory = 1 << 20
	r.POST("/upload", upload)
	r.POST("/uploads", uploads)

	if err := serve(*addr, r); err != nil {
		log.Fatal(err)
	}
}

func serve(addr string, handler http.Handler) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	result := make(chan error, 1)
	go func() {
		log.Println("监听", addr)
		result <- server.ListenAndServe()
	}()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-result; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
