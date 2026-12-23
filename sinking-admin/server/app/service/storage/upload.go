package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path"
	"path/filepath"
	"server/app/constant"
	"server/app/enum/file_status"
	"server/app/enum/scene_status"
	channel_status "server/app/enum/storage_channel_status"
	"server/app/model"
	utilStorage "server/app/util/storage"
	"server/app/util/str"
	"strconv"
	"strings"
	"time"
)

// SimpleUpload 简单上传文件。
func (s *service) SimpleUpload(ctx context.Context, sceneInfo *model.FileScene, body io.Reader, filename string, size int64) (string, error) {
	if body == nil {
		return "", errors.New("上传文件不能为空")
	}
	client, err := s.prepareUpload(sceneInfo)
	if err != nil {
		return "", err
	}
	maxSizeBytes := s.sceneMaxSizeBytes(sceneInfo)
	if maxSizeBytes > 0 {
		if size > maxSizeBytes {
			return "", errors.New("上传文件大小超过场景限制")
		}
		body = io.LimitReader(body, maxSizeBytes+1)
	}
	filename, ext, err := s.prepareUploadFilename(sceneInfo, filename)
	if err != nil {
		return "", err
	}
	content, err := io.ReadAll(body)
	if err != nil {
		return "", errors.Join(errors.New("读取上传文件失败"), err)
	}
	fileSize := int64(len(content))
	if maxSizeBytes > 0 && fileSize > maxSizeBytes {
		return "", errors.New("上传文件大小超过场景限制")
	}
	hash, err := str.NewByteTool(bytes.NewReader(content)).Md5()
	if err != nil {
		return "", errors.New("生成文件哈希失败")
	}
	if _, err = s.commitUpload(ctx, client, sceneInfo, hash, filename, ext, "", content); err != nil {
		return "", err
	}
	return s.buildPreviewUrl(sceneInfo.Id, hash), nil
}

// commitUpload 普通上传和分片合并统一在锁内查重、提交对象并写入文件记录。
func (s *service) commitUpload(ctx context.Context, client utilStorage.Storage, sceneInfo *model.FileScene, hash, filename, ext, uploadId string, content []byte) (int64, error) {
	unlock, err := s.lockUpload(ctx, sceneInfo.Id, hash)
	if err != nil {
		return 0, err
	}
	defer unlock()
	exists, err := s.repositoryFile.FindByHashWithSceneId(hash, sceneInfo.Id)
	if err != nil {
		return 0, errors.Join(errors.New("获取文件信息失败"), err)
	}
	if exists != nil {
		if uploadId != "" {
			_ = client.CancelUpload(ctx, uploadId)
		}
		return exists.Size, nil
	}
	data := &model.File{
		ChannelId: sceneInfo.ChannelId,
		SceneId:   sceneInfo.Id,
		Name:      filename,
		Ext:       ext,
		Hash:      hash,
		Status:    file_status.Enable,
	}
	if uploadId == "" {
		data.Path = s.buildUploadPath(sceneInfo.Id, hash, ext)
		data.Size = int64(len(content))
		if _, err = client.Put(ctx, data.Path, bytes.NewReader(content)); err != nil {
			return 0, errors.Join(errors.New("上传文件失败"), err)
		}
	} else {
		info, err := client.FinishUpload(ctx, uploadId)
		if err != nil || info == nil {
			return 0, errors.Join(errors.New("完成上传失败"), err)
		}
		data.Size = info.Size
		data.Path = info.Key
	}
	if err = s.saveUpload(ctx, client, data); err != nil {
		return 0, err
	}
	return data.Size, nil
}

// lockUpload 同一场景同一文件的普通上传和分片合并共用一把锁。
func (s *service) lockUpload(ctx context.Context, sceneId int64, hash string) (func(), error) {
	key := constant.LockFileUpload + strconv.FormatInt(sceneId, 10) + "_" + hash
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if s.cache.Lock(key, constant.LockTimeFileUpload) {
			return func() { s.cache.UnLock(key) }, nil
		}
		if time.Now().After(deadline) {
			return nil, errors.New("系统繁忙,请稍候重试")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// saveUpload 写入记录失败时先复查数据库，避免删除其他节点已提交的文件。
func (s *service) saveUpload(ctx context.Context, client utilStorage.Storage, data *model.File) error {
	if err := s.repositoryFile.Create(data); err != nil {
		exists, queryErr := s.repositoryFile.FindByHashWithSceneId(data.Hash, data.SceneId)
		if queryErr != nil {
			return errors.Join(errors.New("创建文件记录失败"), err, queryErr)
		}
		if exists == nil {
			if err2 := client.Delete(ctx, data.Path); err2 != nil {
				return errors.Join(errors.New("创建文件记录失败"), err, errors.New("清理已上传文件失败"), err2)
			}
			return errors.Join(errors.New("创建文件记录失败"), err)
		}
	}
	s.clearCache([]*model.File{data})
	return nil
}

// allowUploadExt 判断场景是否允许当前扩展名。
func (s *service) allowUploadExt(allowExt string, ext string) bool {
	allowExt = strings.TrimSpace(strings.ToLower(allowExt))
	if allowExt == "" || allowExt == "*" {
		return true
	}
	if ext == "" {
		return false
	}
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	fields := strings.FieldsFunc(allowExt, func(r rune) bool {
		switch r {
		case ',', '，', ';', '；', '|', '、', ' ', '\n', '\r', '\t':
			return true
		default:
			return false
		}
	})
	for _, item := range fields {
		item = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(item), "."))
		if item == "*" || item == ext {
			return true
		}
	}
	return false
}

// buildUploadPath 生成文件上传路径。
func (s *service) buildUploadPath(sceneId int64, hash string, ext string) string {
	name := hash
	ext = strings.Trim(strings.TrimSpace(ext), ".")
	if ext != "" {
		name += "." + ext
	}
	return path.Join(
		strconv.FormatInt(sceneId, 10),
		time.Now().Format("20060102"),
		name,
	)
}

// buildPreviewUrl 生成文件预览地址。
func (s *service) buildPreviewUrl(sceneId int64, hash string) string {
	return "/storage/preview/" + strconv.FormatInt(sceneId, 10) + "/" + hash
}

// sceneMaxSizeBytes 获取场景限制大小，场景配置单位为 KB。
func (s *service) sceneMaxSizeBytes(sceneInfo *model.FileScene) int64 {
	if sceneInfo == nil || sceneInfo.MaxSize <= 0 {
		return 0
	}
	return sceneInfo.MaxSize * 1024
}

// prepareUpload 校验存储通道并获取存储客户端。
func (s *service) prepareUpload(sceneInfo *model.FileScene) (utilStorage.Storage, error) {
	if sceneInfo == nil || sceneInfo.Id <= 0 || sceneInfo.Status != scene_status.Enable {
		return nil, errors.New("上传场景不可用")
	}
	channelInfo, err := s.FindChannelById(sceneInfo.ChannelId)
	if err != nil {
		return nil, errors.Join(errors.New("获取存储通道失败"), err)
	}
	if channelInfo.Status != channel_status.Enable {
		return nil, errors.New("存储通道不可用")
	}
	client, err := s.newClient(channelInfo)
	if err != nil {
		return nil, errors.Join(errors.New("获取存储信息失败"), err)
	}
	return client, nil
}

// prepareUploadFilename 规范化文件名并校验扩展名。
func (s *service) prepareUploadFilename(sceneInfo *model.FileScene, filename string) (string, string, error) {
	filename = strings.TrimSpace(filepath.Base(strings.TrimSpace(filename)))
	if filename == "" || filename == "." || filename == ".." {
		return "", "", errors.New("上传文件名称不能为空")
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), ".")
	if strings.ContainsAny(ext, "\\/:\x00") || !s.allowUploadExt(sceneInfo.AllowExt, ext) {
		return "", "", errors.New("上传文件类型不允许")
	}
	return filename, ext, nil
}
