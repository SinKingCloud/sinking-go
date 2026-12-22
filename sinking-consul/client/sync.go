package client

import (
	"sync/atomic"
	"time"
)

// registerTask 注册任务（每5秒执行一次）
func (c *Client) registerTask() {
	defer c.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			_ = c.register()
		}
	}
}

// syncNodeTask 节点同步任务（每5秒执行一次）
func (c *Client) syncNodeTask() {
	defer c.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.doSyncNodes()
		}
	}
}

// doSyncNodes 执行节点同步
func (c *Client) doSyncNodes() {
	localLastOperateTime := atomic.LoadInt64(&c.nodeLastOperateTime)
	lastOperateTime, nodes, err := c.getNodeList(localLastOperateTime)
	if err == nil && localLastOperateTime != lastOperateTime {
		newNodes := make(map[string][]*Node)
		for _, node := range nodes {
			if node != nil {
				newNodes[node.Name] = append(newNodes[node.Name], node)
			}
		}
		c.nodesMu.Lock()
		for name := range c.pollCounters {
			if len(newNodes[name]) == 0 {
				delete(c.pollCounters, name)
			}
		}
		for name := range newNodes {
			if c.pollCounters[name] == nil {
				c.pollCounters[name] = &atomic.Uint64{}
			}
		}
		c.nodes = newNodes
		c.nodesMu.Unlock()
		atomic.StoreInt64(&c.nodeLastOperateTime, lastOperateTime)
	}
}

// syncConfigTask 配置同步任务（每5秒执行一次）
func (c *Client) syncConfigTask() {
	defer c.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.doSyncConfigs()
		}
	}
}

// doSyncConfigs 仅解析新增或变更的配置，保留调用方持有的解析器实例。
func (c *Client) doSyncConfigs() {
	last := atomic.LoadInt64(&c.configLastOperateTime)
	version, list, err := c.getConfigList(last)
	if err != nil || version == last {
		return
	}
	configs := make(map[string]*Config, len(list))
	parsers := make(map[string]*ConfigParser, len(list))
	for _, item := range list {
		if item == nil {
			continue
		}
		c.configsMu.RLock()
		old, parser := c.configs[item.Name], c.parsers[item.Name]
		c.configsMu.RUnlock()
		if parser == nil {
			parser, err = NewConfigParser(item.Content, item.Type)
			if err != nil {
				continue
			}
		} else if old == nil || old.Type != item.Type || old.Content != item.Content {
			if err = parser.UpdateConfig(item.Content, item.Type); err != nil {
				// 无效的远端配置不覆盖最后一次成功解析的值。
				item = old
				if item == nil {
					continue
				}
			}
		}
		configs[item.Name], parsers[item.Name] = item, parser
	}
	c.configsMu.Lock()
	c.configs, c.parsers = configs, parsers
	c.configsMu.Unlock()
	atomic.StoreInt64(&c.configLastOperateTime, version)
}
