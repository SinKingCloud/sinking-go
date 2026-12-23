package pay_balance_log

// SelectBalanceLog 余额日志查询条件
type SelectBalanceLog struct {
	UserId          *int64
	Describe        *string
	Type            *int
	CreateTimeStart *string
	CreateTimeEnd   *string
}
