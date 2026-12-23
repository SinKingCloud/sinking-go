package admin_log

// SelectAdminLog 管理员操作日志查询
type SelectAdminLog struct {
	UserId          *int64
	Keyword         *string
	RequestId       *string
	RequestIp       *string
	Location        *string
	Type            *int
	Title           *string
	Content         *string
	CreateTimeStart *string
	CreateTimeEnd   *string
}
