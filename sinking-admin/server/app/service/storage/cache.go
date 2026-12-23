package storage

import (
	"encoding/json"
	"server/app/constant"
)

// getCache 读取通道、场景和文件的缓存数据。
func (s *service) getCache(key string, result interface{}) bool {
	data, exists := s.cache.Get(key)
	return exists && data != "" && json.Unmarshal([]byte(data), result) == nil
}

// setCache 保存通道、场景和文件的缓存数据。
func (s *service) setCache(key string, value interface{}, ttl int64) {
	if data, err := json.Marshal(value); err == nil {
		s.cache.SetWithExpire(key, string(data), ttl)
	}
}

// GetChannelIdNameMap 获取存储通道名称映射
func (s *service) GetChannelIdNameMap(refresh bool) (map[int64]string, error) {
	return s.getIdNameMap(constant.CacheNameWithStorageChannelNameEnum, constant.CacheTimeWithStorageChannelNameEnum, refresh, s.repositoryFileChannel.SelectIdNameMap)
}

// GetSceneIdNameMap 获取上传场景名称映射
func (s *service) GetSceneIdNameMap(refresh bool) (map[int64]string, error) {
	return s.getIdNameMap(constant.CacheNameWithSceneNameEnum, constant.CacheTimeWithSceneNameEnum, refresh, s.repositoryFileScene.SelectIdNameMap)
}

// getIdNameMap 获取通道或场景名称映射，刷新时重新读取数据库。
func (s *service) getIdNameMap(key string, ttl int64, refresh bool, load func() (map[int64]string, error)) (map[int64]string, error) {
	var names map[int64]string
	if !refresh && s.getCache(key, &names) {
		return names, nil
	}
	names, err := load()
	if err != nil {
		return nil, err
	}
	s.setCache(key, names, ttl)
	return names, nil
}
