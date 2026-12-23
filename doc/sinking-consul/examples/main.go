// 在同一进程中演示配置解析、服务注册、发现和一次 HTTP RPC 请求。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/SinKingCloud/sinking-go/sinking-consul/client"
)

const exampleYAML = `http:
  port: 8100
  timeout: 2s
  enabled: true
regions: [east, west]
ports: [8100, 8101]
`

func main() {
	servers := flag.String("servers", "", "注册中心列表，多个地址用英文逗号分隔。留空时离线解析配置")
	watch := flag.Bool("watch", false, "持续查看配置，按 Ctrl+C 退出")
	flag.Parse()

	if *servers == "" {
		parser, err := client.NewConfigParser(exampleYAML, "yaml")
		if err != nil {
			log.Fatal(err)
		}
		showConfig(parser)
		return
	}
	if err := run(strings.Split(*servers, ","), *watch); err != nil {
		log.Fatal(err)
	}
}

func showConfig(p *client.ConfigParser) {
	fmt.Printf("port=%d timeout=%s enabled=%t regions=%v ports=%v\n",
		p.GetInt("http.port"), p.GetDuration("http.timeout"),
		p.GetBool("http.enabled"), p.GetStringSlice("regions"), p.GetIntSlice("ports"))
}

func run(servers []string, watch bool) error {
	token := os.Getenv("AUTH_TOKEN")
	if token == "" {
		return errors.New("请设置 AUTH_TOKEN")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := listener.Addr().String()
	// 每次演示用独立的服务名，避免上次退出后尚未过期的节点参与本次调用。
	name := fmt.Sprintf("echo-%d", listener.Addr().(*net.TCPAddr).Port)
	cli := client.NewClient(servers, "local-demo", name, addr, token)
	cli.RpcRegister("greet", func(params json.RawMessage) (interface{}, error) {
		var text string
		if err := json.Unmarshal(params, &text); err != nil {
			return nil, err
		}
		return "你好，" + text, nil
	})

	mux := http.NewServeMux()
	mux.Handle("/rpc", cli.RpcHandle())
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	defer srv.Close()

	if err := cli.Connect(); err != nil {
		return err
	}
	defer cli.Close()
	node, err := cli.GetService(name, client.Poll)
	if err != nil {
		return err
	}
	fmt.Printf("center=%s service=%s address=%s\n", cli.GetServer(), name, node.Address)
	var answer string
	if err := cli.RpcCall(name, "greet", "小林", &answer, "rpc", client.Poll); err != nil {
		return err
	}
	fmt.Println(answer)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		if p, err := cli.GetConfig("catalog.yaml"); err == nil {
			showConfig(p)
		} else {
			fmt.Println("catalog.yaml 暂不可用，请检查 local-demo 分组及配置状态")
		}
		if !watch {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case err := <-done:
			return err
		case <-ticker.C:
		}
	}
}
