package person

import (
	"server/app/enum/user_log_type"
	"server/app/model"
	repositoryUserSession "server/app/repository/user_session"
	"server/app/service"
	"server/app/util/context"
	"server/app/util/page"
)

// Session 会话列表
func Session(c *context.Context) {
	u := c.GetUserInfo()
	var keyword string
	if !u.IsAdmin {
		var form struct {
			Keyword string `json:"keyword" default:"" validate:"omitempty,max=100" label:"关键词"`
		}
		if ok, msg := c.ValidatorAll(&form); !ok {
			c.Error(msg)
			return
		}
		keyword = form.Keyword
	}
	data := SelectSession(c, u.IsAdmin, u.Id, keyword)
	if data == nil {
		return
	}
	createLog(c, user_log_type.EventShow, "查看账户会话", "查看账户会话列表")
	c.SuccessWithData("获取数据成功", data)
}

// SelectSession 查询指定账号的会话，账号与用户类型由路由确定。
func SelectSession(c *context.Context, isAdmin bool, userId int64, keyword string) *page.Result[*model.UserSession] {
	query := c.ValidatePage("create_time", "desc", "create_time,update_time", "create_time,update_time,expire_time")
	var form struct {
		Device          string `json:"device" default:"" validate:"omitempty,max=100" label:"设备"`
		Ip              string `json:"ip" default:"" validate:"omitempty,max=50" label:"IP"`
		Location        string `json:"location" default:"" validate:"omitempty,max=100" label:"登录地点"`
		CreateTimeStart string `json:"create_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"登录起始时间"`
		CreateTimeEnd   string `json:"create_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"登录结束时间"`
		UpdateTimeStart string `json:"update_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"更新起始时间"`
		UpdateTimeEnd   string `json:"update_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"更新结束时间"`
		ExpireTimeStart string `json:"expire_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"过期起始时间"`
		ExpireTimeEnd   string `json:"expire_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"过期结束时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return nil
	}
	where := &repositoryUserSession.SelectSession{}
	if keyword != "" {
		where.Keyword = &keyword
	}
	if form.Device != "" {
		where.Device = &form.Device
	}
	if form.Ip != "" {
		where.Ip = &form.Ip
	}
	if form.Location != "" {
		where.Location = &form.Location
	}
	if form.CreateTimeStart != "" {
		where.CreateTimeStart = &form.CreateTimeStart
	}
	if form.CreateTimeEnd != "" {
		where.CreateTimeEnd = &form.CreateTimeEnd
	}
	if form.UpdateTimeStart != "" {
		where.UpdateTimeStart = &form.UpdateTimeStart
	}
	if form.UpdateTimeEnd != "" {
		where.UpdateTimeEnd = &form.UpdateTimeEnd
	}
	if form.ExpireTimeStart != "" {
		where.ExpireTimeStart = &form.ExpireTimeStart
	}
	if form.ExpireTimeEnd != "" {
		where.ExpireTimeEnd = &form.ExpireTimeEnd
	}
	selectSession := service.User.SelectSessionByUserId
	if isAdmin {
		selectSession = service.Admin.SelectSessionByUserId
	}
	data, err := selectSession(userId, where, query)
	if err != nil {
		c.Error(err.Error())
		return nil
	}
	return data
}
