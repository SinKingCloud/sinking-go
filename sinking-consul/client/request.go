package client

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// selectServer 首次连接或当前注册中心不可用时，选择一个可用地址。
func (c *Client) selectServer(failed string) error {
	if len(c.address) == 0 {
		return errors.New("注册中心地址不能为空")
	}
	// 多个同步任务同时失败时，只由一个任务探测备用地址。
	if !c.switchMu.TryLock() {
		return nil
	}
	defer c.switchMu.Unlock()
	if failed != "" && failed != c.GetServer() {
		return nil
	}
	hash := sha256.Sum256([]byte(c.group + c.name + c.addr))
	start := int(binary.BigEndian.Uint64(hash[:8]) % uint64(len(c.address)))
	var lastErr error
	for i := range c.address {
		if err := c.ctx.Err(); err != nil {
			return err
		}
		index := (start + i) % len(c.address)
		addr := c.address[index]
		if addr == "" || addr == failed {
			continue
		}
		if err := c.testing(addr); err != nil {
			lastErr = err
			continue
		}
		c.server.Store(&c.address[index])
		return nil
	}
	if lastErr != nil {
		return lastErr
	}
	return errors.New("没有可用的注册中心地址")
}

// testing 测试请求
func (c *Client) testing(addr string) error {
	code, message, _, err := c.request(addr, "api/cluster/testing", nil)
	if err != nil {
		return err
	}
	if code != ResponseSuccess {
		return errors.New(message)
	}
	return nil
}

// register 注册请求
func (c *Client) register() error {
	addr := c.GetServer()
	body := map[string]string{
		"group":   c.group,
		"name":    c.name,
		"address": c.addr,
	}
	code, message, _, err := c.request(addr, "api/node/register", body)
	if code == ResponseError {
		_ = c.selectServer(addr)
	}
	if err != nil {
		return err
	}
	if code != ResponseSuccess {
		return errors.New(message)
	}
	return nil
}

// getNodeList 获取节点信息
func (c *Client) getNodeList(lastSyncTime int64) (int64, []*Node, error) {
	addr := c.GetServer()
	body := map[string]interface{}{
		"group":          c.group,
		"last_sync_time": lastSyncTime,
	}
	code, message, data, err := c.request(addr, "api/node/sync", body)
	if code == ResponseError {
		_ = c.selectServer(addr)
	}
	if err != nil {
		return 0, nil, err
	}
	if code != ResponseSuccess {
		return 0, nil, errors.New(message)
	}
	type Info struct {
		LastOperateTime int64   `json:"last_operate_time"`
		List            []*Node `json:"list"`
	}
	var info Info
	err = json.Unmarshal(data, &info)
	if err != nil {
		return 0, nil, err
	}
	return info.LastOperateTime, info.List, nil
}

// getConfigList 获取配置信息
func (c *Client) getConfigList(lastSyncTime int64) (int64, []*Config, error) {
	addr := c.GetServer()
	body := map[string]interface{}{
		"group":          c.group,
		"last_sync_time": lastSyncTime,
	}
	code, message, data, err := c.request(addr, "api/config/sync", body)
	if code == ResponseError {
		_ = c.selectServer(addr)
	}
	if err != nil {
		return 0, nil, err
	}
	if code != ResponseSuccess {
		return 0, nil, errors.New(message)
	}
	type Info struct {
		LastOperateTime int64     `json:"last_operate_time"`
		List            []*Config `json:"list"`
	}
	var info Info
	err = json.Unmarshal(data, &info)
	if err != nil {
		return 0, nil, err
	}
	return info.LastOperateTime, info.List, nil
}

// request 向集群节点发送请求
func (c *Client) request(address string, action string, body interface{}) (ResponseCode, string, []byte, error) {
	if !strings.HasPrefix(address, "http://") && !strings.HasPrefix(address, "https://") {
		address = "http://" + address
	}
	if !strings.HasSuffix(address, "/") {
		address += "/"
	}
	if strings.HasPrefix(action, "/") {
		action = strings.TrimPrefix(action, "/")
	}
	address += action
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return ResponseFail, "json转换失败", nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(c.ctx, http.MethodPost, address, reader)
	if err != nil {
		return ResponseFail, "构造请求失败", nil, err
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set(TokenName, c.token)
	resp, err := globalClient.Do(req)
	if err != nil {
		return ResponseError, "请求集群失败" + err.Error(), nil, errors.New("请求集群失败: " + err.Error())
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)
	all, err := io.ReadAll(resp.Body)
	if err != nil {
		return ResponseFail, "读取响应失败" + err.Error(), nil, errors.New("读取响应失败: " + err.Error())
	}
	var response Response
	if err = json.Unmarshal(all, &response); err != nil {
		return ResponseFail, "解析响应失败" + err.Error(), nil, errors.New("解析响应失败: " + err.Error())
	}
	code := ResponseCode(response.Code)
	if code == ResponseSuccess {
		return ResponseSuccess, "", response.Data, nil
	}
	return ResponseCode(response.Code), response.Message, response.Data, nil
}
