package task

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/model"
	"strconv"
)

// FindById 根据ID查询任务
func (s *service) FindById(id int64, refresh bool) (data *model.Task, err error) {
	if !refresh {
		cacheKey := constant.CacheNameWithTaskInfo + strconv.FormatInt(id, 10)
		if value, exists := s.cache.Get(cacheKey); exists && value != "" {
			if err = json.Unmarshal([]byte(value), &data); err == nil && data != nil && data.Id > 0 {
				return data, nil
			}
		}
	}
	data, err = s.repositoryTask.FindById(id)
	if err != nil {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, errors.New("任务不存在")
	}
	if value, err2 := json.Marshal(data); err2 == nil {
		s.cache.SetWithExpire(constant.CacheNameWithTaskInfo+strconv.FormatInt(id, 10), string(value), constant.CacheTimeWithTaskInfo)
	}
	return data, nil
}
