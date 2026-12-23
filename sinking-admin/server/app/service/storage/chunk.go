package storage

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"path"
	"server/app/model"
	utilStorage "server/app/util/storage"
	"strconv"
	"strings"
)

// ChunkUpload 分片上传文件。
func (s *service) ChunkUpload(ctx context.Context, sceneInfo *model.FileScene, step string, uploadId string, hash string, filename string, totalSize int64, chunkSize int64, partNumber int, body io.Reader, size int64) (*ChunkUploadResult, error) {
	step = strings.TrimSpace(strings.ToLower(step))
	if step == "" {
		return nil, errors.New("分片上传步骤不能为空")
	}
	hash = strings.TrimSpace(strings.ToLower(hash))
	if _, err := hex.DecodeString(hash); len(hash) != 32 || err != nil {
		return nil, errors.New("文件哈希不合法")
	}
	client, err := s.prepareUpload(sceneInfo)
	if err != nil {
		return nil, err
	}
	// 上传任务绑定初始化时的场景、哈希和文件类型，续传不依赖当前日期。
	if step != ChunkUploadStepInit {
		key, err := client.UploadObjectKey(uploadId)
		if err != nil {
			return nil, errors.New("上传任务ID不合法")
		}
		name := path.Base(key)
		ext := path.Ext(name)
		if !strings.HasPrefix(key, strconv.FormatInt(sceneInfo.Id, 10)+"/") || strings.TrimSuffix(name, ext) != hash {
			return nil, errors.New("上传任务与场景或文件不匹配")
		}
		if step == ChunkUploadStepFinish && !strings.EqualFold(ext, path.Ext(strings.TrimSpace(filename))) {
			return nil, errors.New("文件类型与上传任务不匹配")
		}
	}
	switch step {
	case ChunkUploadStepInit:
		return s.chunkUploadInit(ctx, client, sceneInfo, hash, filename, totalSize, chunkSize)
	case ChunkUploadStepUpload:
		return s.chunkUploadPart(ctx, client, uploadId, partNumber, body, size)
	case ChunkUploadStepStatus:
		return s.chunkUploadStatus(ctx, client, uploadId)
	case ChunkUploadStepFinish:
		return s.chunkUploadFinish(ctx, client, sceneInfo, uploadId, hash, filename)
	default:
		return nil, errors.New("分片上传步骤不合法")
	}
}

// chunkUploadInit 初始化上传任务。
func (s *service) chunkUploadInit(ctx context.Context, client utilStorage.Storage, sceneInfo *model.FileScene, hash string, filename string, totalSize int64, chunkSize int64) (*ChunkUploadResult, error) {
	_, ext, err := s.prepareUploadFilename(sceneInfo, filename)
	if err != nil {
		return nil, err
	}
	if totalSize <= 0 {
		return nil, errors.New("文件总大小不合法")
	}
	maxSizeBytes := s.sceneMaxSizeBytes(sceneInfo)
	if maxSizeBytes > 0 && totalSize > maxSizeBytes {
		return nil, errors.New("上传文件大小超过场景限制")
	}
	exists, err := s.findByHashWithSceneId(hash, sceneInfo.Id)
	if err != nil {
		return nil, errors.Join(errors.New("获取文件信息失败"), err)
	}
	if exists != nil {
		return &ChunkUploadResult{
			Done:           true,
			Url:            s.buildPreviewUrl(sceneInfo.Id, hash),
			CommittedBytes: exists.Size,
		}, nil
	}
	uploadId, err := client.StartUpload(ctx, s.buildUploadPath(sceneInfo.Id, hash, ext), totalSize, chunkSize)
	if err != nil {
		return nil, errors.Join(errors.New("创建上传任务失败"), err)
	}
	return &ChunkUploadResult{
		UploadId: uploadId,
	}, nil
}

// chunkUploadPart 上传单个分片。
func (s *service) chunkUploadPart(ctx context.Context, client utilStorage.Storage, uploadId string, partNumber int, body io.Reader, size int64) (*ChunkUploadResult, error) {
	if body == nil {
		return nil, errors.New("上传文件不能为空")
	}
	if size <= 0 {
		return nil, errors.New("分片大小不合法")
	}
	if partNumber <= 0 {
		return nil, errors.New("分片序号不合法")
	}
	if err := client.UploadPart(ctx, uploadId, partNumber, body, size); err != nil {
		return nil, errors.Join(errors.New("上传分片失败"), err)
	}
	return &ChunkUploadResult{
		UploadId: uploadId,
		Done:     false,
	}, nil
}

// chunkUploadStatus 查询上传状态。
func (s *service) chunkUploadStatus(ctx context.Context, client utilStorage.Storage, uploadId string) (*ChunkUploadResult, error) {
	state, err := client.GetUpload(ctx, uploadId)
	if err != nil {
		return nil, errors.Join(errors.New("获取上传状态失败"), err)
	}
	if state == nil {
		return nil, errors.New("获取上传状态失败")
	}
	return &ChunkUploadResult{
		UploadId:       uploadId,
		Done:           state.Done,
		UploadedParts:  state.UploadedParts,
		CommittedBytes: state.CommittedBytes,
	}, nil
}

// chunkUploadFinish 完成上传并创建文件记录。
func (s *service) chunkUploadFinish(ctx context.Context, client utilStorage.Storage, sceneInfo *model.FileScene, uploadId string, hash string, filename string) (*ChunkUploadResult, error) {
	filename, ext, err := s.prepareUploadFilename(sceneInfo, filename)
	if err != nil {
		return nil, err
	}
	size, err := s.commitUpload(ctx, client, sceneInfo, hash, filename, ext, uploadId, nil)
	if err != nil {
		return nil, err
	}
	return &ChunkUploadResult{
		UploadId:       uploadId,
		Done:           true,
		Url:            s.buildPreviewUrl(sceneInfo.Id, hash),
		CommittedBytes: size,
	}, nil
}
