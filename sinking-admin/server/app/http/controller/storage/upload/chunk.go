package upload

import (
	"io"
	"server/app/service"
	serviceStorage "server/app/service/storage"
	"server/app/util/context"
	"strconv"
	"strings"
)

// Chunk 分片上传
func Chunk(c *context.Context) {
	step := strings.TrimSpace(strings.ToLower(c.Request.FormValue("step")))
	if step == "" {
		c.Error("分片上传步骤不能为空")
		return
	}
	hash := c.Request.FormValue("hash")
	if len(hash) != 32 {
		c.Error("文件哈希不合法")
		return
	}
	filename := c.Request.FormValue("name")
	uploadId := c.Request.FormValue("upload_id")
	totalSize := int64(0)
	chunkSize := int64(0)
	partNumber := 0
	var (
		err        error
		body       io.Reader
		headerSize int64
	)
	switch step {
	case serviceStorage.ChunkUploadStepInit:
		totalSizeText := c.Request.FormValue("total_size")
		if totalSizeText == "" {
			c.Error("文件总大小不能为空")
			return
		}
		totalSize, err = strconv.ParseInt(totalSizeText, 10, 64)
		if err != nil || totalSize <= 0 {
			c.Error("文件总大小不合法")
			return
		}
		chunkSizeText := c.Request.FormValue("chunk_size")
		if chunkSizeText != "" {
			chunkSize, err = strconv.ParseInt(chunkSizeText, 10, 64)
			if err != nil || chunkSize <= 0 {
				c.Error("分片大小不合法")
				return
			}
		}
		if strings.TrimSpace(filename) == "" {
			c.Error("上传文件名称不能为空")
			return
		}
	case serviceStorage.ChunkUploadStepUpload:
		if strings.TrimSpace(uploadId) == "" {
			c.Error("上传任务ID不能为空")
			return
		}
		partNumberText := c.Request.FormValue("part_number")
		if partNumberText == "" {
			c.Error("分片序号不能为空")
			return
		}
		partNumber, err = strconv.Atoi(partNumberText)
		if err != nil || partNumber <= 0 {
			c.Error("分片序号不合法")
			return
		}
		formFile, header, err := c.Request.FormFile("file")
		if err != nil {
			c.Error("上传文件不能为空")
			return
		}
		defer func() {
			_ = formFile.Close()
		}()
		body = formFile
		headerSize = header.Size
	case serviceStorage.ChunkUploadStepStatus:
		if strings.TrimSpace(uploadId) == "" {
			c.Error("上传任务ID不能为空")
			return
		}
	case serviceStorage.ChunkUploadStepFinish:
		if strings.TrimSpace(uploadId) == "" {
			c.Error("上传任务ID不能为空")
			return
		}
		if strings.TrimSpace(filename) == "" {
			c.Error("上传文件名称不能为空")
			return
		}
	default:
		c.Error("分片上传步骤不合法")
		return
	}
	scene, err := uploadScene(c, step)
	if err != nil {
		c.Error(err.Error())
		return
	}
	data, err := service.Storage.ChunkUpload(c.Request.Context(), scene, step, uploadId, hash, filename, totalSize, chunkSize, partNumber, body, headerSize)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("上传成功", data)
}
