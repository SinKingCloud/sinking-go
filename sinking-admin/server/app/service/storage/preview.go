package storage

import (
	"errors"
	"server/app/constant"
	"server/app/enum/file_status"
	utilStorage "server/app/util/storage"
)

// Preview 校验文件状态，按通道获取预览信息，只缓存公开地址。
func (s *service) Preview(sceneId int64, hash string) (*utilStorage.Preview, error) {
	if sceneId <= 0 {
		return nil, errors.New("文件场景不能为空")
	}
	if hash == "" {
		return nil, errors.New("文件哈希不能为空")
	}
	cacheKey := s.buildPreviewCacheKey(sceneId, hash)
	if url, exists := s.cache.Get(cacheKey); exists && url != "" {
		return &utilStorage.Preview{URL: url}, nil
	}
	info, err := s.findByHashWithSceneId(hash, sceneId)
	if err != nil {
		return nil, errors.Join(errors.New("获取文件信息失败"), err)
	}
	if info == nil {
		return nil, errors.New("文件不存在")
	}
	if info.Status != file_status.Enable {
		return nil, errors.New("文件不可访问")
	}
	if info.ChannelId <= 0 {
		return nil, errors.New("文件通道不存在")
	}
	if info.Path == "" {
		return nil, errors.New("文件路径不存在")
	}
	channel, err := s.FindChannelById(info.ChannelId)
	if err != nil {
		return nil, errors.New("获取通道信息失败")
	}
	client, err := s.newClient(channel)
	if err != nil {
		return nil, errors.Join(errors.New("获取存储信息失败"), err)
	}
	data, err := client.Preview(info.Path)
	if err != nil {
		return nil, errors.New("获取文件预览失败")
	}
	data.Name = info.Name
	if data.URL != "" {
		s.cache.SetWithExpire(cacheKey, data.URL, constant.CacheTimeWithFilePreview)
	}
	return data, nil
}
