package storage

import (
	"errors"
	"server/app/constant"
	channel_status "server/app/enum/storage_channel_status"
	channel_type "server/app/enum/storage_channel_type"
	"server/app/model"
	repositoryFileChannel "server/app/repository/file_channel"
	"server/app/util/page"
	"strconv"
)

// SelectChannel 查询存储通道
func (s *service) SelectChannel(where *repositoryFileChannel.SelectChannel, queryPage *page.Query) (*page.Result[*repositoryFileChannel.Channel], error) {
	if where == nil {
		where = &repositoryFileChannel.SelectChannel{}
	}
	if where.Status != nil {
		if _, ok := channel_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	if where.Type != nil {
		if _, ok := channel_type.Map()[*where.Type]; !ok {
			return nil, errors.New("类型参数不合法")
		}
	}
	return s.repositoryFileChannel.Select(where, queryPage)
}

// DeleteChannel 删除未被场景和文件引用的通道
func (s *service) DeleteChannel(id int64) error {
	exists, err := s.repositoryFileScene.ExistsByChannelId(id)
	if err != nil {
		return errors.New("获取场景使用信息失败")
	}
	if exists {
		return errors.New("该通道下的场景数据仍在使用,请先清理场景数据")
	}
	exists, err = s.repositoryFile.ExistsByChannelId(id)
	if err != nil {
		return errors.New("获取文件使用信息失败")
	}
	if exists {
		return errors.New("该通道下的文件数据仍在使用,请先清理文件数据")
	}
	err = s.repositoryFileChannel.DeleteById(id)
	if err != nil {
		return errors.Join(errors.New("删除失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithStorageChannelNameEnum, constant.CacheNameWithStorageChannel+strconv.FormatInt(id, 10))
	return nil
}

// CreateChannel 创建存储通道
func (s *service) CreateChannel(name string, types int, status int, config string) error {
	if name == "" {
		return errors.New("通道名称不能为空")
	}
	if _, ok := channel_type.Map()[types]; !ok {
		return errors.New("通道类型不合法")
	}
	if _, ok := channel_status.Map()[status]; !ok {
		return errors.New("通道状态不合法")
	}
	if config != "" || types == channel_type.Local {
		value, err := s.checkSetting(config, &Channel{Type: types})
		if err != nil {
			return errors.Join(errors.New("设置不正确"), err)
		}
		config = value
	} else {
		config = "{}"
	}
	err := s.repositoryFileChannel.Create(&model.FileChannel{
		Type:   types,
		Name:   name,
		Config: config,
		Status: status,
	})
	if err != nil {
		return errors.Join(errors.New("创建失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithStorageChannelNameEnum)
	return nil
}

// UpdateChannel 更新通道配置，保留原通道类型
func (s *service) UpdateChannel(id int64, data *repositoryFileChannel.UpdateChannel) error {
	if id <= 0 {
		return errors.New("通道ID不合法")
	}
	if data == nil {
		return errors.New("参数错误")
	}
	info, err := s.FindChannelById(id)
	if err != nil || info == nil {
		return errors.New("获取通道信息失败")
	}
	update := &repositoryFileChannel.UpdateChannel{Name: data.Name, Status: data.Status}
	if data.Status != nil {
		if _, ok := channel_status.Map()[*data.Status]; !ok {
			return errors.New("通道状态字段不合法")
		}
	}
	if data.Config != nil {
		value, err := s.checkSetting(*data.Config, info)
		if err != nil {
			return errors.Join(errors.New("设置不正确"), err)
		}
		update.Config = &value
	}
	err = s.repositoryFileChannel.UpdateById(id, update)
	if err != nil {
		return errors.Join(errors.New("更新失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithStorageChannelNameEnum, constant.CacheNameWithStorageChannel+strconv.FormatInt(id, 10))
	return nil
}

// FindChannelById 获取通道详情并解析当前通道的配置。
func (s *service) FindChannelById(id int64) (*Channel, error) {
	key := constant.CacheNameWithStorageChannel + strconv.FormatInt(id, 10)
	var info *model.FileChannel
	if !s.getCache(key, &info) || info == nil || info.Id != id {
		var err error
		info, err = s.repositoryFileChannel.FindById(id)
		if err != nil {
			return nil, err
		}
		if info == nil || info.Id <= 0 {
			return nil, errors.New("通道信息不存在")
		}
		s.setCache(key, info, constant.CacheTimeWithStorageChannel)
	}
	return &Channel{
		Id:         info.Id,
		Type:       info.Type,
		Name:       info.Name,
		Config:     s.formatSetting(info.Config, info.Type),
		Status:     info.Status,
		CreateTime: info.CreateTime,
		UpdateTime: info.UpdateTime,
	}, nil
}
