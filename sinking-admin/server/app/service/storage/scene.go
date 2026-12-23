package storage

import (
	"errors"
	"server/app/constant"
	"server/app/enum/scene_login"
	"server/app/enum/scene_status"
	"server/app/model"
	repositoryFileScene "server/app/repository/file_scene"
	"server/app/util/page"
	"strconv"
	"strings"
)

// SelectScene 查询上传场景
func (s *service) SelectScene(where *repositoryFileScene.SelectScene, queryPage *page.Query) (*page.Result[*model.FileScene], error) {
	if where == nil {
		where = &repositoryFileScene.SelectScene{}
	}
	if where.Status != nil {
		if _, ok := scene_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	if where.Login != nil {
		if _, ok := scene_login.Map()[*where.Login]; !ok {
			return nil, errors.New("登录限制参数不合法")
		}
	}
	return s.repositoryFileScene.Select(where, queryPage)
}

// DeleteScene 删除未被文件引用的场景
func (s *service) DeleteScene(id int64) error {
	exists, err := s.repositoryFile.ExistsBySceneId(id)
	if err != nil {
		return errors.New("获取文件使用信息失败")
	}
	if exists {
		return errors.New("该场景下的文件数据仍在使用,请先清理文件数据")
	}
	err = s.repositoryFileScene.DeleteById(id)
	if err != nil {
		return errors.Join(errors.New("删除失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithSceneNameEnum, constant.CacheNameWithScene+strconv.FormatInt(id, 10))
	return nil
}

// UpdateScene 更新场景，不允许变更已绑定的存储通道
func (s *service) UpdateScene(id int64, data *repositoryFileScene.UpdateScene) error {
	if id <= 0 {
		return errors.New("ID不合法")
	}
	if data == nil {
		return errors.New("参数错误")
	}
	if data.Login != nil {
		if _, ok := scene_login.Map()[*data.Login]; !ok {
			return errors.New("登录限制不合法")
		}
	}
	if data.Status != nil {
		if _, ok := scene_status.Map()[*data.Status]; !ok {
			return errors.New("场景状态不合法")
		}
	}
	update := *data
	update.ChannelId = nil
	err := s.repositoryFileScene.UpdateById(id, &update)
	if err != nil {
		return errors.Join(errors.New("更新失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithSceneNameEnum, constant.CacheNameWithScene+strconv.FormatInt(id, 10))
	return nil
}

// CreateScene 创建上传场景并检查通道是否存在
func (s *service) CreateScene(data *model.FileScene) error {
	if data == nil || strings.TrimSpace(data.Name) == "" {
		return errors.New("场景名称不能为空")
	}
	if _, ok := scene_status.Map()[data.Status]; !ok {
		return errors.New("场景状态字段不合法")
	}
	if _, ok := scene_login.Map()[data.Login]; !ok {
		return errors.New("登录限制字段不合法")
	}
	if data.ChannelId <= 0 {
		return errors.New("存储通道字段不合法")
	}
	if data.MaxSize <= 0 {
		data.MaxSize = 0
	}
	if strings.TrimSpace(data.AllowExt) == "" {
		data.AllowExt = "*"
	}
	info, err := s.repositoryFileChannel.FindById(data.ChannelId)
	if err != nil {
		return errors.Join(errors.New("获取存储通道信息失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("存储通道不存在")
	}
	err = s.repositoryFileScene.Create(data)
	if err != nil {
		return errors.Join(errors.New("创建失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithSceneNameEnum)
	return nil
}

// FindSceneById 获取上传场景
func (s *service) FindSceneById(id int64, refresh bool) (*model.FileScene, error) {
	key := constant.CacheNameWithScene + strconv.FormatInt(id, 10)
	var info *model.FileScene
	if !refresh && s.getCache(key, &info) && info != nil && info.Id == id {
		return info, nil
	}
	info, err := s.repositoryFileScene.FindById(id)
	if err != nil {
		return nil, err
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("场景不存在")
	}
	s.setCache(key, info, constant.CacheTimeWithScene)
	return info, nil
}
