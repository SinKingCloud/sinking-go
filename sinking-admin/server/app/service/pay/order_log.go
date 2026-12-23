package pay

import (
	"encoding/json"
	"errors"
	"server/app/enum/order_log_operator_type"
	"server/app/enum/order_log_type"
	"server/app/model"
	repositoryPayOrderLog "server/app/repository/pay_order_log"
	"server/app/util/page"

	"gorm.io/gorm"
)

// SelectOrderLog 查询订单日志
func (s *service) SelectOrderLog(where *repositoryPayOrderLog.SelectOrderLog, queryPage *page.Query) (*page.Result[*repositoryPayOrderLog.OrderLog], error) {
	if where != nil {
		if where.OperatorType != nil {
			if _, ok := order_log_operator_type.Map()[*where.OperatorType]; !ok {
				return nil, errors.New("操作人类型参数不合法")
			}
		}
		if where.Type != nil {
			if _, ok := order_log_type.Map()[*where.Type]; !ok {
				return nil, errors.New("日志类型参数不合法")
			}
		}
	}
	return s.repositoryPayOrderLog.Select(where, queryPage)
}

// SelectOrderLogByUserId 仅允许用户查看自己的订单日志
func (s *service) SelectOrderLogByUserId(userId int64, where *repositoryPayOrderLog.SelectOrderLog, query *page.Query) (*page.Result[*repositoryPayOrderLog.OrderLog], error) {
	if userId <= 0 || where == nil || where.OrderId == nil {
		return nil, errors.New("订单不存在")
	}
	info, err := s.FindOrderById(*where.OrderId)
	if err != nil {
		return nil, err
	}
	if info.UserId != userId {
		return nil, errors.New("订单不存在")
	}
	return s.SelectOrderLog(where, query)
}

// FindOrderLogById 根据ID查询日志
func (s *service) FindOrderLogById(id int64) (*model.PayOrderLog, error) {
	if id <= 0 {
		return nil, errors.New("订单ID错误")
	}
	info, err := s.repositoryPayOrderLog.FindById(id)
	if err != nil {
		return nil, err
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("订单不存在")
	}
	return info, nil
}

// createOrderLog 在订单变更事务中保存操作前后的快照。
func (s *service) createOrderLog(tx *gorm.DB, before, after *model.PayOrder, log *model.PayOrderLog) error {
	log.OrderId = after.Id
	log.BeforeInfo = "{}"
	if before != nil {
		data, err := json.Marshal(before)
		if err != nil {
			return errors.Join(errors.New("生成订单日志失败"), err)
		}
		log.BeforeInfo = string(data)
	}
	data, err := json.Marshal(after)
	if err != nil {
		return errors.Join(errors.New("生成订单日志失败"), err)
	}
	log.AfterInfo = string(data)
	if err = s.repositoryPayOrderLog.Create(log, tx); err != nil {
		return errors.Join(errors.New("创建订单日志失败"), err)
	}
	return nil
}
