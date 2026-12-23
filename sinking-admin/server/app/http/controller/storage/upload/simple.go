package upload

import (
	"server/app/service"
	"server/app/util/context"
)

// Simple 简单上传
func Simple(c *context.Context) {
	scene, err := uploadScene(c, "simple")
	if err != nil {
		c.Error(err.Error())
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.Error("上传文件不能为空")
		return
	}
	defer func() {
		_ = file.Close()
	}()
	url, err := service.Storage.SimpleUpload(c.Request.Context(), scene, file, header.Filename, header.Size)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("上传成功", url)
}
