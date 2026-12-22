package setting

import (
	"errors"
	"os"
	"path/filepath"
)

// GetString 获取配置
func (s *service) GetString(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.conf.GetString(key)
}

// GetInt 获取配置
func (s *service) GetInt(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.conf.GetInt(key)
}

// GetStringSlice 获取配置
func (s *service) GetStringSlice(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.conf.GetStringSlice(key)
}

// GetByGroup 通过group获取配置
func (s *service) GetByGroup(key string) interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.conf.AllSettings()[key]
}

// Set 设置数据
func (s *service) Set(key string, value string) error {
	return s.Sets([]*Config{{Key: key, Value: value}})
}

// Sets 批量设置数据
func (s *service) Sets(list []*Config) error {
	if len(list) == 0 {
		return errors.New("设置数据不能为空")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.conf.ConfigFileUsed()), 0755); err != nil {
		return err
	}
	for _, v := range list {
		s.conf.Set(v.Key, v.Value)
	}
	return s.conf.WriteConfig()
}
