package command

import (
	"fmt"
	"log"
	"os"

	"server/app"
	"server/app/constant"
	"server/app/service"
	"server/app/util/daemon"
	"server/app/util/platform"
	"server/bootstrap"
	"server/global"
)

const (
	pidFileName = constant.DaemonPath + "/server.pid"
	logFileName = constant.DaemonPath + "/server.log"
	serviceName = "sinking-consul"
)

// initDaemon 初始化守护进程
func (s *Server) initDaemon() error {
	if s.daemon != nil {
		return nil
	}
	if err := os.MkdirAll(constant.DaemonPath, 0755); err != nil {
		return err
	}
	manager, err := daemon.NewDaemon(pidFileName, logFileName, s.run)
	if err != nil {
		return fmt.Errorf("创建守护进程管理器失败: %w", err)
	}
	manager.SetChildArgs(os.Args[0], "start")
	manager.SetAutoStartOptions(daemon.AutoStartOptions{
		Name:      serviceName,
		Arguments: []string{"run"},
	})
	s.daemon = manager
	global.App.SetDaemon(manager)
	return nil
}

func (s *Server) run(stop <-chan struct{}) {
	defer func() {
		if err := bootstrap.Close(); err != nil {
			log.Printf("释放程序资源失败: %v", err)
		}
	}()
	bootstrap.Load()
	service.Init()
	shutdown := service.Boot()
	defer shutdown()
	app.Run(stop)
}

func (s *Server) start() error {
	log.Println("正在启动服务...")
	if err := s.daemon.Start(); err != nil {
		return fmt.Errorf("启动失败: %w", err)
	}
	if !s.daemon.IsChildProcess() {
		log.Println("服务已启动")
	}
	return nil
}

func (s *Server) stop() error {
	log.Println("正在停止服务...")
	if err := s.daemon.Stop(); err != nil {
		return fmt.Errorf("停止失败: %w", err)
	}
	log.Println("服务已停止")
	return nil
}

func (s *Server) restart() error {
	log.Println("正在重启服务...")
	if err := s.daemon.Reload(); err != nil {
		return fmt.Errorf("重启失败: %w", err)
	}
	if !s.daemon.IsChildProcess() {
		log.Println("服务已重启")
	}
	return nil
}

func (s *Server) install() error {
	if err := s.requireInteractive("install"); err != nil {
		return err
	}
	if err := platform.CheckPrivilege(); err != nil {
		return err
	}
	account, err := s.readAccount("请输入登录账号: ")
	if err != nil {
		return err
	}
	password, err := s.readNewPassword("请输入登录密码: ", "请再次输入登录密码: ")
	if err != nil {
		return err
	}
	defer clear(password)
	if err := s.updateAccount(account, string(password)); err != nil {
		return fmt.Errorf("设置登录账号密码失败: %w", err)
	}
	log.Println("登录账号密码设置成功")
	if err := s.daemon.InstallAutoStart(); err != nil {
		return fmt.Errorf("登录账号密码已设置，但安装系统自启动失败: %w", err)
	}
	log.Println("系统自启动安装成功")
	return s.restart()
}
