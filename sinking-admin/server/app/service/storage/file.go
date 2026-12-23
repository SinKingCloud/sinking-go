package storage

import (
	"context"
	"errors"
	"server/app/constant"
	"server/app/enum/file_status"
	"server/app/model"
	repositoryFile "server/app/repository/file"
	"server/app/util/page"
	"strconv"
)

// SelectFile 查询文件记录
func (s *service) SelectFile(where *repositoryFile.SelectFile, queryPage *page.Query) (*page.Result[*model.File], error) {
	if where != nil && where.Status != nil {
		if _, ok := file_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	return s.repositoryFile.Select(where, queryPage)
}

// UpdateFiles 批量更新文件状态并清理预览缓存
func (s *service) UpdateFiles(ids []int64, data *repositoryFile.UpdateFile) error {
	if len(ids) == 0 || data == nil {
		return errors.New("参数错误")
	}
	list, err := s.repositoryFile.SelectChannelIdSceneIdHashPathByIds(ids)
	if err != nil {
		return errors.Join(errors.New("获取文件信息失败"), err)
	}
	if data.Status != nil {
		if _, ok := file_status.Map()[*data.Status]; !ok {
			return errors.New("文件状态不合法")
		}
	}
	err = s.repositoryFile.UpdateByIds(ids, data)
	if err != nil {
		return errors.Join(errors.New("更新失败"), err)
	}
	s.clearCache(list)
	return nil
}

// DeleteFiles 删除文件记录，按通道批量清理存储对象
func (s *service) DeleteFiles(ids []int64, clear bool) error {
	if len(ids) == 0 {
		return errors.New("参数错误")
	}
	list, err := s.repositoryFile.SelectChannelIdSceneIdHashPathByIds(ids)
	if err != nil {
		return errors.Join(errors.New("获取文件信息失败"), err)
	}
	var paths map[int64][]string
	if clear {
		paths = make(map[int64][]string)
		for _, item := range list {
			if item == nil || item.ChannelId <= 0 || item.Path == "" {
				continue
			}
			paths[item.ChannelId] = append(paths[item.ChannelId], item.Path)
		}
	}
	// 清理失败时保留文件记录，便于修复通道配置后重试。
	for channelId, keys := range paths {
		channel, err := s.FindChannelById(channelId)
		if err != nil {
			return errors.New("获取通道信息失败")
		}
		client, err := s.newClient(channel)
		if err != nil {
			return err
		}
		if err = client.DeleteMany(context.Background(), keys); err != nil {
			return errors.New("清理存储文件失败")
		}
	}
	err = s.repositoryFile.DeleteByIds(ids)
	if err != nil {
		return errors.Join(errors.New("删除失败"), err)
	}
	s.clearCache(list)
	return nil
}

// clearCache 清理文件缓存。
func (s *service) clearCache(list []*model.File) {
	if len(list) == 0 {
		return
	}
	keys := make([]string, 0, len(list))
	seen := make(map[string]struct{}, len(list))
	for _, item := range list {
		if item == nil || item.SceneId <= 0 || item.Hash == "" {
			continue
		}
		cacheKeys := []string{
			s.buildFileCacheKey(item.SceneId, item.Hash),
			s.buildPreviewCacheKey(item.SceneId, item.Hash),
		}
		for _, cacheKey := range cacheKeys {
			if _, exists := seen[cacheKey]; exists {
				continue
			}
			seen[cacheKey] = struct{}{}
			keys = append(keys, cacheKey)
		}
	}
	if len(keys) > 0 {
		s.cache.Delete(keys...)
	}
}

// buildFileCacheKey 生成文件缓存key。
func (s *service) buildFileCacheKey(sceneId int64, hash string) string {
	return constant.CacheNameWithFile + strconv.FormatInt(sceneId, 10) + "_" + hash
}

// buildPreviewCacheKey 生成文件预览缓存key。
func (s *service) buildPreviewCacheKey(sceneId int64, hash string) string {
	return constant.CacheNameWithFilePreview + strconv.FormatInt(sceneId, 10) + "_" + hash
}

// findByHashWithSceneId 根据哈希和场景查询文件。
func (s *service) findByHashWithSceneId(hash string, sceneId int64) (*model.File, error) {
	key := s.buildFileCacheKey(sceneId, hash)
	var info *model.File
	if s.getCache(key, &info) {
		return info, nil
	}
	info, err := s.repositoryFile.FindByHashWithSceneId(hash, sceneId)
	if err != nil {
		return nil, err
	}
	s.setCache(key, info, constant.CacheTimeWithFile)
	return info, nil
}
