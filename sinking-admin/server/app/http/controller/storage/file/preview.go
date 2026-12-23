package file

import (
	"mime"
	"net/http"
	"path/filepath"
	"server/app/service"
	"server/app/util/context"
	"strconv"
	"strings"
	"time"
)

// Preview 文件预览
func Preview(c *context.Context) {
	var form struct {
		SceneId int64  `json:"scene_id" default:"" validate:"required,min=1" label:"场景ID"`
		Hash    string `json:"hash" default:"" validate:"required,len=32" label:"文件哈希"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data, err := service.Storage.Preview(form.SceneId, form.Hash)
	if err != nil {
		c.Error(err.Error())
		return
	}
	if data.File != nil {
		defer data.File.Close()
		// 仅允许常见图片、音视频内联预览，其他文件按附件下载。
		contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(data.Name)))
		disposition := "inline"
		switch contentType {
		case "image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "image/bmp", "image/x-icon",
			"audio/mpeg", "audio/ogg", "audio/wav", "audio/mp4", "video/mp4", "video/webm", "video/ogg", "video/quicktime":
		default:
			contentType = "application/octet-stream"
			disposition = "attachment"
		}
		c.SetHeader("Content-Type", contentType)
		c.SetHeader("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": data.Name}))
		c.SetHeader("X-Content-Type-Options", "nosniff")
		c.SetHeader("Content-Security-Policy", "sandbox")
		c.SetHeader("Cache-Control", "private, no-cache")
		http.ServeContent(c.Writer, c.Request, data.Name, data.LastModified, data.File)
		return
	}
	second := 7 * 24 * 3600
	expire := time.Now().Add(time.Duration(second) * time.Second).UTC()
	c.SetHeader("Cache-Control", "public, max-age="+strconv.Itoa(second))
	c.SetHeader("Expires", expire.Format(http.TimeFormat))
	c.Redirect(http.StatusFound, data.URL)
}
