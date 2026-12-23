package upload

import (
	"errors"
	"server/app/enum/scene_login"
	"server/app/enum/scene_status"
	"server/app/model"
	"server/app/service"
	serviceStorage "server/app/service/storage"
	"server/app/util/context"
	"strconv"
)

// uploadScene 按场景和上传步骤校验访问权限。
func uploadScene(c *context.Context, step string) (*model.FileScene, error) {
	value := c.Request.FormValue("scene_id")
	if value == "" {
		return nil, errors.New("场景ID不能为空")
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return nil, errors.New("场景ID不合法")
	}
	if service.Storage == nil {
		return nil, errors.New("场景服务未初始化")
	}
	scene, err := service.Storage.FindSceneById(id, false)
	if err != nil {
		return nil, errors.Join(errors.New("获取上传场景失败"), err)
	}
	if scene == nil || scene.Id <= 0 {
		return nil, errors.New("上传场景不存在")
	}
	if scene.Status != scene_status.Enable {
		return nil, errors.New("上传场景不可用")
	}
	if scene.Login == scene_login.No {
		return scene, nil
	}
	user, err := c.GetJwtUserInfo()
	if err != nil {
		return nil, err
	}
	if step == serviceStorage.ChunkUploadStepUpload || step == serviceStorage.ChunkUploadStepStatus {
		return scene, nil
	}
	isAdmin := false
	if value := c.Request.FormValue("is_admin"); value != "" {
		isAdmin, err = strconv.ParseBool(value)
		if err != nil {
			return nil, errors.New("用户标识不合法")
		}
	}
	if isAdmin {
		err = service.Admin.CheckSession(user.Id, user.Token)
	} else {
		err = service.User.CheckSession(user.Id, user.Token)
	}
	if err != nil {
		return nil, err
	}
	return scene, nil
}
