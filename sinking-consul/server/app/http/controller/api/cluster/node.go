package cluster

import (
	"compress/gzip"
	"net/http"
	"strings"

	"server/app/service"
	"server/app/service/node"
	"server/app/util/context"
)

// Node 按游标同步节点，未传游标时兼容旧版全量列表。
func Node(c *context.Context) {
	var form struct {
		Cursor *node.SyncCursor `json:"cursor" label:"同步游标"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Cursor == nil {
		c.SuccessWithData("获取成功", service.Node.GetSyncNodes())
		return
	}
	result := service.Node.SyncNodes(*form.Cursor)
	// 仅压缩大批量同步，普通心跳和空增量不创建压缩器。
	if len(result.Nodes)+len(result.Hearts)+len(result.Deleted) >= 64 {
		c.Writer.Header().Add("Vary", "Accept-Encoding")
		for _, encoding := range strings.Split(c.Request.Header.Get("Accept-Encoding"), ",") {
			if !strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
				continue
			}
			writer := c.Writer
			writer.Header().Set("Content-Encoding", "gzip")
			compressed := gzip.NewWriter(writer)
			c.Writer = &gzipWriter{ResponseWriter: writer, writer: compressed}
			defer func() {
				_ = compressed.Close()
				c.Writer = writer
			}()
			break
		}
	}
	c.SuccessWithData("获取成功", result)
}

type gzipWriter struct {
	http.ResponseWriter
	writer *gzip.Writer
}

func (w *gzipWriter) Write(data []byte) (int, error) {
	return w.writer.Write(data)
}
