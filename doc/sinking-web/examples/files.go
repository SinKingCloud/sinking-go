package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	web "github.com/SinKingCloud/sinking-go/sinking-web"
)

const maxUpload = 4 << 20

func upload(c *web.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload)
	file, err := c.FormFile("file")
	if err != nil {
		uploadError(c, err)
		return
	}
	// 演示保存时只使用服务端生成的路径，结束后移除临时目录。
	dir, err := os.MkdirTemp("", "sinking-web-")
	if err != nil {
		c.Fail(http.StatusInternalServerError, "创建目录失败")
		return
	}
	defer os.RemoveAll(dir)
	if err := c.SaveUploadedFile(file, filepath.Join(dir, "data")); err != nil {
		c.Fail(http.StatusInternalServerError, "文件保存失败")
		return
	}
	c.JSON(http.StatusOK, web.H{"bytes": file.Size})
}

func uploads(c *web.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload)
	form, err := c.MultipartForm()
	if err != nil {
		uploadError(c, err)
		return
	}
	files := form.File["files"]
	if len(files) == 0 {
		c.Fail(http.StatusBadRequest, "至少提交一个 files 字段")
		return
	}
	var size int64
	for _, file := range files {
		size += file.Size
	}
	c.JSON(http.StatusOK, web.H{"bytes": size, "count": len(files)})
}

func uploadError(c *web.Context, err error) {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		c.Fail(http.StatusRequestEntityTooLarge, "整个请求不能超过 4 MiB")
		return
	}
	c.Fail(http.StatusBadRequest, "请检查上传格式和文件字段名")
}
