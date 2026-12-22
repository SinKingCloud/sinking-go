package cluster

import (
	"time"

	"server/app/util/context"
)

// Testing 节点测试
func Testing(c *context.Context) {
	c.SuccessWithData("获取成功", time.Now().Unix())
}
