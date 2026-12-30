package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"server/app/util/daemon"
	"server/bootstrap"
	"server/global"

	goDaemon "github.com/sevlyar/go-daemon"
)

const usage = `使用方法:
  server [command] [options]

可用命令:
  start   启动服务
  stop    停止服务
  restart 重启服务
  run     直接运行（非守护进程模式）
  install 设置登录账号密码、安装系统自启动并启动服务
  uninstall 停止服务并移除系统自启动，保留程序、配置和数据库
  user    重置登录账号
  pwd     设置或重置超级管理员密码

  -h, --help 显示帮助

配置文件保存在当前工作目录的 data/server/application.yml。
首次运行请使用 server run 或 server start，然后在浏览器打开服务首页完成安装。`

// Server 管理服务运行命令。
type Server struct {
	daemon    *daemon.Daemon
	IsService bool // 前台服务或守护子进程
}

// Execute 执行服务命令。
func (s *Server) Execute(args []string) error {
	s.IsService = false
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	command := args[0]
	switch command {
	case "run", "start", "stop", "restart", "install", "uninstall", "user", "pwd":
	default:
		return fmt.Errorf("未知命令: %s\n%s", command, usage)
	}
	options := flag.NewFlagSet(command, flag.ContinueOnError)
	options.SetOutput(io.Discard)
	if err := options.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Println(usage)
			return nil
		}
		return fmt.Errorf("命令参数错误: %w", err)
	}
	if options.NArg() > 0 {
		return fmt.Errorf("无法识别的命令参数: %s", strings.Join(options.Args(), " "))
	}
	s.IsService = command == "run" || command == "start" && goDaemon.WasReborn()
	if s.IsService {
		bootstrap.LoadLog()
	}
	if err := s.initDaemon(); err != nil {
		return err
	}
	switch command {
	case "run":
		global.App.Log.Println("以前台模式运行服务...")
		return s.daemon.Run()
	case "install":
		return s.install()
	case "uninstall":
		return s.uninstall()
	case "user":
		return s.user()
	case "pwd":
		return s.pwd()
	case "start":
		return s.start()
	case "stop":
		return s.stop()
	case "restart":
		return s.restart()
	}
	return nil
}
