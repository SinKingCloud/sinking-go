package pay

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/enum/channel_plugin"
	channel_status "server/app/enum/pay_channel_status"
	channel_type "server/app/enum/pay_channel_type"
	"server/app/model"
	repositoryPayChannel "server/app/repository/pay_channel"
	"server/app/util/page"
	"server/app/util/str"
	"strconv"
	"time"
)

// SelectChannel 查询支付通道
func (s *service) SelectChannel(where *repositoryPayChannel.SelectChannel, queryPage *page.Query) (*page.Result[*repositoryPayChannel.Channel], error) {
	if where == nil {
		where = &repositoryPayChannel.SelectChannel{}
	}
	if where.Status != nil {
		if _, ok := channel_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	if where.Plugin != nil {
		if _, ok := channel_plugin.Map()[*where.Plugin]; !ok {
			return nil, errors.New("类型参数不合法")
		}
	}
	return s.repositoryPayChannel.Select(where, queryPage)
}

// GetChannelIdNameMap 获取通道名称映射
func (s *service) GetChannelIdNameMap(refresh bool) (map[int64]string, error) {
	cacheKey := constant.CacheNameWithPayChannelNameEnum
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			var result map[int64]string
			if err := json.Unmarshal([]byte(data), &result); err == nil {
				return result, nil
			}
		}
	}
	maps, err := s.repositoryPayChannel.SelectIdNameMap()
	if err != nil {
		return nil, err
	}
	if data, err2 := json.Marshal(maps); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithPayChannelNameEnum)
	}
	return maps, nil
}

// DeleteChannelById 删除支付通道
func (s *service) DeleteChannelById(id int64) error {
	if id <= 0 {
		return errors.New("通道ID不合法")
	}
	exists, err := s.repositoryPayOrder.CheckChannelHasUnPayOrder(id)
	if err != nil {
		return errors.Join(errors.New("查询未支付订单失败"), err)
	}
	if exists {
		return errors.New("当前通道存在未过期且未支付的订单，不能删除")
	}
	err = s.repositoryPayChannel.DeleteById(id)
	if err != nil {
		return errors.Join(errors.New("删除失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithPayChannelNameEnum, constant.CacheNameWithPayConfig, constant.CacheNameWithPayChannel+strconv.FormatInt(id, 10))
	return nil
}

// CreateChannel 创建支付通道
func (s *service) CreateChannel(name string, Type string, plugin int, status int, config string) error {
	if name == "" {
		return errors.New("通道名称不能为空")
	}
	if _, ok := channel_type.Map()[Type]; !ok {
		return errors.New("通道类型不合法")
	}
	if _, ok := channel_plugin.Map()[plugin]; !ok {
		return errors.New("通道插件不合法")
	}
	if _, ok := channel_status.Map()[status]; !ok {
		return errors.New("通道状态不合法")
	}
	if config != "" {
		value, err := s.checkSetting(config, plugin)
		if err != nil {
			return errors.Join(errors.New("设置不正确"), err)
		}
		config = value
	} else {
		config = "{}"
	}
	err := s.repositoryPayChannel.Create(&model.PayChannel{
		Type:       Type,
		Plugin:     plugin,
		Name:       name,
		Config:     config,
		Status:     status,
		CreateTime: str.DateTime(time.Now()),
		UpdateTime: str.DateTime(time.Now()),
	})
	if err != nil {
		return errors.Join(errors.New("创建失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithPayChannelNameEnum)
	return nil
}

// UpdateChannelById 更新支付通道
func (s *service) UpdateChannelById(id int64, data *repositoryPayChannel.UpdateChannel) error {
	if id <= 0 {
		return errors.New("通道ID不合法")
	}
	exists, err := s.repositoryPayOrder.CheckChannelHasUnPayOrder(id)
	if err != nil {
		return errors.Join(errors.New("查询未支付订单失败"), err)
	}
	if exists {
		return errors.New("当前通道存在未过期且未支付的订单，不能修改")
	}
	info, err := s.FindChannelById(id, false)
	if err != nil {
		return errors.New("获取通道信息失败")
	}
	update := &repositoryPayChannel.UpdateChannel{}
	if data.Name != nil {
		update.Name = data.Name
	}
	if data.Status != nil {
		if _, ok := channel_status.Map()[*data.Status]; !ok {
			return errors.New("通道状态字段不合法")
		}
		update.Status = data.Status
	}
	if data.Config != nil {
		value, err := s.checkSetting(*data.Config, info.Plugin)
		if err != nil {
			return errors.Join(errors.New("设置不正确"), err)
		}
		update.Config = &value
	}
	err = s.repositoryPayChannel.UpdateById(id, update)
	if err != nil {
		return errors.Join(errors.New("更新失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithPayChannelNameEnum, constant.CacheNameWithPayConfig, constant.CacheNameWithPayChannel+strconv.FormatInt(id, 10))
	return nil
}

// FindChannelById 查询支付通道详情
func (s *service) FindChannelById(id int64, refresh bool) (*Channel, error) {
	cacheKey := constant.CacheNameWithPayChannel + strconv.FormatInt(id, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			var info *model.PayChannel
			if err := json.Unmarshal([]byte(data), &info); err == nil && info != nil && info.Id > 0 {
				return s.formatChannel(info), nil
			}
		}
	}
	info, err := s.repositoryPayChannel.FindById(id)
	if err != nil {
		return nil, err
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("通道信息不存在")
	}
	if bytes, err2 := json.Marshal(info); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(bytes), constant.CacheTimeWithPayChannel)
	}
	return s.formatChannel(info), nil
}

// formatChannel 解析支付通道配置
func (s *service) formatChannel(info *model.PayChannel) *Channel {
	return &Channel{
		Id:         info.Id,
		Type:       info.Type,
		Plugin:     info.Plugin,
		Name:       info.Name,
		Config:     s.formatSetting(info.Config, info.Plugin),
		Status:     info.Status,
		CreateTime: info.CreateTime,
		UpdateTime: info.UpdateTime,
	}
}

// formatSetting 格式化设置
func (s *service) formatSetting(str string, plugin int) interface{} {
	var res interface{}
	switch plugin {
	case channel_plugin.Alipay:
		data := Alipay{}
		_ = json.Unmarshal([]byte(str), &data)
		res = data
		break
	case channel_plugin.Epay:
		data := Epay{}
		_ = json.Unmarshal([]byte(str), &data)
		res = data
		break
	default:
		res = map[string]string{}
		break
	}
	return res
}

// checkSetting 判断设置
func (s *service) checkSetting(str string, plugin int) (res string, err error) {
	switch plugin {
	case channel_plugin.Alipay:
		data := Alipay{}
		_ = json.Unmarshal([]byte(str), &data)
		if data.AppId == "" {
			err = errors.New("AppId不能为空")
		}
		if data.PrivateKey == "" {
			err = errors.New("PrivateKey不能为空")
		}
		if data.PublicKey == "" {
			err = errors.New("PublicKey不能为空")
		}
		bytes, err2 := json.Marshal(data)
		if err2 != nil {
			err = errors.New("配置格式化失败")
		} else {
			res = string(bytes)
		}
		break
	case channel_plugin.Epay:
		data := Epay{}
		_ = json.Unmarshal([]byte(str), &data)
		if data.Pid == "" {
			err = errors.New("pid不能为空")
		}
		if data.Key == "" {
			err = errors.New("key不能为空")
		}
		if data.Url == "" {
			err = errors.New("url不能为空")
		}
		bytes, err2 := json.Marshal(data)
		if err2 != nil {
			err = errors.New("配置格式化失败")
		} else {
			res = string(bytes)
		}
		break
	}
	return res, err
}
