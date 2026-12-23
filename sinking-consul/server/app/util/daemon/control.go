package daemon

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"server/app/util/ipc"
)

// control 使用固定本机端点，PID 只作为响应返回，不写文件。
func (u *Daemon) control(action string, timeout time.Duration) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	connection, err := ipc.Dial(ctx, u.ControlPath)
	if err != nil {
		return 0, err
	}
	defer connection.Close()
	deadline, _ := ctx.Deadline()
	response, err := sendControl(connection, action, deadline)
	return response.Pid, err
}

func sendControl(connection net.Conn, action string, deadline time.Time) (controlResponse, error) {
	var response controlResponse
	_ = connection.SetDeadline(deadline)
	if _, err := fmt.Fprintln(connection, action); err != nil {
		return response, err
	}
	if err := json.NewDecoder(io.LimitReader(connection, 4096)).Decode(&response); err != nil {
		return response, fmt.Errorf("读取服务控制结果失败: %w", err)
	}
	if response.Error != "" {
		return response, errors.New(response.Error)
	}
	return response, nil
}

func (u *Daemon) serve(listener net.Listener, waitReady, stop func() error, closed chan<- struct{}) {
	defer close(closed)
	var requests sync.WaitGroup
	defer requests.Wait()
	// 关闭监听后打断空闲连接的读取，已接收的停止请求仍要回写结果。
	reading, cancel := context.WithCancel(context.Background())
	defer cancel()
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		requests.Go(func() {
			defer connection.Close()
			_ = connection.SetReadDeadline(time.Now().Add(5 * time.Second))
			interrupt := context.AfterFunc(reading, func() { _ = connection.SetReadDeadline(time.Now()) })
			command, err := bufio.NewReader(io.LimitReader(connection, 16<<10)).ReadString('\n')
			interrupt()
			if err != nil {
				return
			}
			response := controlResponse{Pid: os.Getpid()}
			value := strings.TrimSpace(command)
			switch {
			case value == "status":
			case value == "ready":
				err = waitReady()
			case strings.HasPrefix(value, "stop "):
				pid, parseErr := strconv.Atoi(strings.TrimPrefix(value, "stop "))
				if parseErr != nil || pid != response.Pid {
					err = errors.New("服务进程已变更，请重新执行操作")
				} else {
					err = stop()
				}
			default:
				err = errors.New("不支持的进程控制命令")
			}
			if err != nil {
				response.Error = err.Error()
			}
			_ = connection.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_ = json.NewEncoder(connection).Encode(response)
		})
	}
}
