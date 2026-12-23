package daemon

import (
	"context"
	"errors"
	"fmt"
	"time"

	"server/app/util/ipc"
)

const startTimeout = 2 * time.Minute

// Ready 在业务初始化完成并开始监听后通知启动命令，重复调用不影响当前实例。
func (u *Daemon) Ready() error {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.ready != nil {
		close(u.ready)
		u.ready = nil
	}
	return nil
}

// startManaged 系统服务管理器接受启动请求后，仍需等待业务就绪。
func (u *Daemon) startManaged(name string, args ...string) error {
	if err := u.commandOutput(name, args...); err != nil {
		return err
	}
	return u.waitReady(0, nil, "")
}

// waitReady 只在控制端点建立前轮询，连接成功后等待本次启动的结果。
func (u *Daemon) waitReady(expectedPID int, exited <-chan error, logPath string) error {
	deadline := time.Now().Add(startTimeout)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		connection, err := ipc.Dial(ctx, u.ControlPath)
		if err == nil {
			defer connection.Close()
			response, err := sendControl(connection, "ready", deadline)
			if err != nil {
				return fmt.Errorf("等待服务就绪失败: %w", err)
			}
			if expectedPID != 0 && response.Pid != expectedPID {
				return errors.New("服务已被另一进程启动")
			}
			return nil
		}
		select {
		case err := <-exited:
			if err == nil {
				err = errors.New("服务在启动完成前退出")
			}
			return fmt.Errorf("启动服务失败，请查看 %s: %w", logPath, err)
		case <-ctx.Done():
			return fmt.Errorf("等待服务控制端点超时，请检查服务日志: %w", err)
		case <-ticker.C:
		}
	}
}
