package cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"server/app/constant"
)

// request 向集群节点发送请求
func (s *service) request(ctx context.Context, address, action string, body, result interface{}) error {
	if s.setting == nil {
		return errors.New("系统设置服务未初始化")
	}
	if !strings.HasPrefix(address, "http://") && !strings.HasPrefix(address, "https://") {
		address = "http://" + address
	}
	url := strings.TrimRight(address, "/") + "/api/cluster/" + action
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(constant.JwtTokenName, s.setting.GetString(constant.AuthApiToken))
	resp, err := s.globalClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("集群请求失败: %s", resp.Status)
	}
	var response struct {
		Code    int             `json:"code"`
		Data    json.RawMessage `json:"data"`
		Message string          `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}
	if response.Code != 200 {
		return fmt.Errorf("%s 失败(%d): %s", action, response.Code, response.Message)
	}
	if result != nil {
		return json.Unmarshal(response.Data, result)
	}
	return nil
}

// RegisterRemoteService 向集群节点发送注册请求
func (s *service) RegisterRemoteService(ctx context.Context, remoteAddress string) error {
	if s.setting == nil {
		return errors.New("系统设置服务未初始化")
	}
	local := s.GetLocalAddr()
	if remoteAddress == local {
		s.Register(local)
		return nil
	}
	return s.request(ctx, remoteAddress, "register", map[string]string{"address": local}, nil)
}
