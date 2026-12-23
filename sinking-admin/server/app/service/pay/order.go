package pay

import (
	"errors"
	"server/app/constant"
	"server/app/enum/balance_log_type"
	"server/app/enum/order_log_operator_type"
	"server/app/enum/order_log_type"
	"server/app/enum/order_pay_status"
	"server/app/enum/order_status"
	"server/app/enum/order_type"
	"server/app/enum/pay_type"
	"server/app/model"
	repositoryPayOrder "server/app/repository/pay_order"
	"server/app/util/page"
	"server/app/util/str"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// FindOrderById 根据ID查询订单
func (s *service) FindOrderById(id int64) (*model.PayOrder, error) {
	if id <= 0 {
		return nil, errors.New("订单ID错误")
	}
	info, err := s.repositoryPayOrder.FindById(id)
	if err != nil {
		return nil, err
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("订单不存在")
	}
	return info, nil
}

// SelectOrder 查询订单列表
func (s *service) SelectOrder(where *repositoryPayOrder.SelectOrder, queryPage *page.Query) (*page.Result[*repositoryPayOrder.Order], error) {
	if where != nil {
		if where.Id != nil && *where.Id <= 0 {
			return nil, errors.New("订单ID错误")
		}
		if where.UserId != nil && *where.UserId <= 0 {
			return nil, errors.New("用户ID错误")
		}
		if where.ChannelId != nil && *where.ChannelId <= 0 {
			return nil, errors.New("通道ID错误")
		}
		if where.Type != nil {
			if _, ok := order_type.Map()[*where.Type]; !ok {
				return nil, errors.New("订单类型参数不合法")
			}
		}
		if where.Status != nil {
			if _, ok := order_status.Map()[*where.Status]; !ok {
				return nil, errors.New("订单状态参数不合法")
			}
		}
		if where.PayStatus != nil {
			if _, ok := order_pay_status.Map()[*where.PayStatus]; !ok {
				return nil, errors.New("支付状态参数不合法")
			}
		}
		if where.PayType != nil {
			if _, ok := pay_type.Map()[*where.PayType]; !ok {
				return nil, errors.New("支付类型参数不合法")
			}
		}
	}
	return s.repositoryPayOrder.Select(where, queryPage)
}

// SelectOrderByUserId 查询用户订单列表
func (s *service) SelectOrderByUserId(userId int64, where *repositoryPayOrder.SelectOrder, queryPage *page.Query) (*page.Result[*UserOrder], error) {
	if userId <= 0 {
		return nil, errors.New("用户ID错误")
	}
	if where == nil {
		where = &repositoryPayOrder.SelectOrder{}
	}
	where.UserId = &userId
	items, err := s.SelectOrder(where, queryPage)
	if err != nil {
		return nil, err
	}
	list := make([]*UserOrder, 0, len(items.List))
	for _, item := range items.List {
		if item == nil {
			list = append(list, nil)
			continue
		}
		list = append(list, &UserOrder{
			Id:           item.Id,
			Name:         item.Name,
			Type:         item.Type,
			Amount:       item.Amount,
			Status:       item.Status,
			PayAmount:    item.PayAmount,
			RefundAmount: item.RefundAmount,
			PayStatus:    item.PayStatus,
			PayTime:      item.PayTime,
			PayType:      item.PayType,
			ExpiredTime:  item.ExpiredTime,
			CompleteTime: item.CompleteTime,
			CreateTime:   item.CreateTime,
			UpdateTime:   item.UpdateTime,
		})
	}
	return &page.Result[*UserOrder]{
		Total:            items.Total,
		Page:             items.Page,
		PageSize:         items.PageSize,
		List:             list,
		HasMore:          items.HasMore,
		NextCursorId:     items.NextCursorId,
		NextCursorLastId: items.NextCursorLastId,
	}, nil
}

// CreateRechargeOrder 创建充值订单
func (s *service) CreateRechargeOrder(userId int64, money int, payType string) (int64, error) {
	if money <= 0 {
		return 0, errors.New("充值金额必须大于0")
	}
	payConfig := s.GetConfig(false)
	if payConfig == nil {
		return 0, errors.New("获取支付配置失败")
	}
	amount := float64(money)
	if payConfig.Min > 0 && amount < payConfig.Min {
		return 0, errors.New("充值金额不能小于" + strconv.FormatFloat(payConfig.Min, 'f', -1, 64) + "元")
	}
	if payConfig.Max > 0 && amount > payConfig.Max {
		return 0, errors.New("充值金额不能大于" + strconv.FormatFloat(payConfig.Max, 'f', -1, 64) + "元")
	}
	if userId <= 0 {
		return 0, errors.New("用户ID错误")
	}
	if _, ok := pay_type.Map()[payType]; !ok {
		return 0, errors.New("支付类型不合法")
	}
	channel, err := s.getPayChannel(payType, payConfig)
	if err != nil {
		return 0, err
	}
	if payType == pay_type.Balance {
		return 0, errors.New("支付类型不合法")
	}
	expireTime := str.DateTime(time.Now().Add(time.Duration(payConfig.Expire) * time.Minute))
	orderId, err := str.GetSnowWorkIns().TryGetId()
	if err != nil {
		return 0, errors.Join(errors.New("生成订单ID失败"), err)
	}
	data := &model.PayOrder{
		Id:           orderId,
		UserId:       userId,
		ChannelId:    channel.Id,
		Name:         "在线充值帐户余额",
		Type:         order_type.Recharge,
		Amount:       amount,
		Status:       order_status.UnPay,
		PayStatus:    order_pay_status.UnPay,
		PayType:      channel.Type,
		ExpiredTime:  expireTime,
		PayAmount:    0,
		RefundAmount: 0,
		CreateTime:   str.DateTime(time.Now()),
		UpdateTime:   str.DateTime(time.Now()),
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		if err := s.repositoryPayOrder.Create(data, tx); err != nil {
			return errors.Join(errors.New("创建订单失败"), err)
		}
		return s.createOrderLog(tx, nil, data, &model.PayOrderLog{
			OperatorId:   data.UserId,
			OperatorType: order_log_operator_type.User,
			Type:         order_log_type.Create,
			Content:      "发起在线充值订单",
		})
	})
	if err != nil {
		return 0, err
	}
	return orderId, nil
}

// DeliverOrder 后台手动发货，交易信息由订单锁内读取的支付状态决定。
func (s *service) DeliverOrder(id int64, operatorId int64) error {
	if operatorId <= 0 {
		return errors.New("操作人ID错误")
	}
	return s.payOrder(id, "", 0, str.DateTime{}, operatorId)
}

// RefundOrder 订单退款
func (s *service) RefundOrder(id int64, money float64, operatorId int64) error {
	if id <= 0 {
		return errors.New("订单ID错误")
	}
	if money < 0 {
		return errors.New("退款金额不能小于0")
	}
	lockKey := constant.LockOrderCallback + strconv.FormatInt(id, 10)
	if !s.cache.Lock(lockKey, constant.LockTimeOrderCallback) {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(lockKey)

	info, err := s.FindOrderById(id)
	if err != nil {
		return errors.Join(errors.New("获取订单信息失败"), err)
	}
	if info.Type == order_type.Recharge {
		return errors.New("充值订单不允许退款")
	}
	if info.PayStatus != order_pay_status.Payed {
		return errors.New("该订单未支付,不能退款")
	}
	if info.PayAmount <= 0 && money > 0 {
		return errors.New("该订单实际支付金额为0,无需退款")
	}
	refundableMoney := info.PayAmount - info.RefundAmount
	if refundableMoney <= 0 && money > 0 {
		return errors.New("该订单已全部退款,无需重复退款")
	}
	if money > refundableMoney {
		return errors.New("退款金额不能大于订单可退款金额")
	}

	after := *info
	after.RefundAmount += money
	after.Status = order_status.Refunded
	after.UpdateTime = str.DateTime(time.Now())
	return s.changeBalance(&model.PayBalanceLog{
		UserId:   info.UserId,
		Type:     balance_log_type.Refunded,
		Money:    money,
		Describe: "订单[" + strconv.FormatInt(info.Id, 10) + "]退款",
	}, func(tx *gorm.DB) error {
		if err := s.repositoryPayOrder.UpdateById(info.Id, &repositoryPayOrder.UpdateOrder{
			RefundAmount: &after.RefundAmount,
			Status:       &after.Status,
		}, tx); err != nil {
			return errors.Join(errors.New("更新订单失败"), err)
		}
		return s.createOrderLog(tx, info, &after, &model.PayOrderLog{
			OperatorId:   operatorId,
			OperatorType: order_log_operator_type.Admin,
			Type:         order_log_type.Refunded,
			Content:      "退款金额:" + strconv.FormatFloat(money, 'f', 2, 64) + "元",
		})
	})
}

// CleanExpiredUnPayOrder 清理过期未支付订单
func (s *service) CleanExpiredUnPayOrder(day int) (int64, error) {
	if day < 1 {
		day = 1
	}
	if !s.cache.Lock(constant.LockOrderCleanExpiredUnPay, constant.LockTimeOrderCleanExpiredUnPay) {
		return 0, errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(constant.LockOrderCleanExpiredUnPay)

	expiredTime := time.Now().AddDate(0, 0, -day).Format("2006-01-02 15:04:05")
	var count int64
	err := s.database.Transaction(func(tx *gorm.DB) error {
		ids, err := s.repositoryPayOrder.FindExpiredUnPayIds(expiredTime, 1000, tx)
		if err != nil {
			return errors.Join(errors.New("查询过期未支付订单失败"), err)
		}
		if len(ids) == 0 {
			return nil
		}
		if err = s.repositoryPayOrderLog.DeleteByOrderIds(ids, tx); err != nil {
			return errors.Join(errors.New("删除订单日志失败"), err)
		}
		if err = s.repositoryPayOrder.DeleteByIds(ids, tx); err != nil {
			return errors.Join(errors.New("删除订单失败"), err)
		}
		count = int64(len(ids))
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// payOrder 支付回调和手动发货共用同一把订单锁，先记录支付成功，再入账。
func (s *service) payOrder(orderId int64, tradeNo string, payAmount float64, payTime str.DateTime, operatorId int64) error {
	if orderId <= 0 {
		return errors.New("订单ID错误")
	}
	lockKey := constant.LockOrderCallback + strconv.FormatInt(orderId, 10)
	if !s.cache.Lock(lockKey, constant.LockTimeOrderCallback) {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(lockKey)
	info, err := s.FindOrderById(orderId)
	if err != nil {
		return errors.Join(errors.New("获取订单信息失败"), err)
	}
	if info.Status != order_status.UnPay && info.Status != order_status.Delivering {
		if operatorId > 0 {
			return errors.New("订单状态异常")
		}
		return nil
	}
	if info.Type != order_type.Recharge {
		return errors.New("该订单类型不支持充值")
	}
	operatorType := int64(order_log_operator_type.System)
	content := "在线支付订单成功,等待发货"
	if operatorId > 0 {
		operatorType = order_log_operator_type.Admin
		content = "后台手动发货"
	}
	if tradeNo == "" {
		tradeNo = info.TradeNo
	}
	if info.PayStatus == order_pay_status.Payed {
		payAmount = info.PayAmount
		payTime = info.PayTime
	} else if operatorId > 0 {
		if tradeNo == "" {
			tradeId, err := str.GetSnowWorkIns().TryGetId()
			if err != nil {
				return errors.Join(errors.New("生成交易单号失败"), err)
			}
			tradeNo = strconv.FormatInt(tradeId, 10)
		}
		payAmount = info.Amount
		payTime = str.DateTime(time.Now())
	}
	if info.PayStatus != order_pay_status.Payed || info.Status == order_status.UnPay {
		after := *info
		after.Status = order_status.Delivering
		after.TradeNo = tradeNo
		after.PayAmount = payAmount
		after.PayStatus = order_pay_status.Payed
		after.PayTime = payTime
		after.UpdateTime = str.DateTime(time.Now())
		update := &repositoryPayOrder.UpdateOrder{
			Status:    &after.Status,
			TradeNo:   &tradeNo,
			PayAmount: &payAmount,
			PayStatus: &after.PayStatus,
			PayTime:   &payTime,
		}
		if err = s.database.Transaction(func(tx *gorm.DB) error {
			if err := s.repositoryPayOrder.UpdateById(info.Id, update, tx); err != nil {
				return errors.Join(errors.New("更新订单失败"), err)
			}
			return s.createOrderLog(tx, info, &after, &model.PayOrderLog{
				OperatorId:   operatorId,
				OperatorType: operatorType,
				Type:         order_log_type.Pay,
				Content:      content,
			})
		}); err != nil {
			return err
		}
		info = &after
	}

	if info.PayAmount <= 0 {
		return errors.New("支付金额必须大于0")
	}
	after := *info
	after.Status = order_status.Credited
	after.CompleteTime = str.DateTime(time.Now())
	after.UpdateTime = after.CompleteTime
	return s.changeBalance(&model.PayBalanceLog{
		Id:       info.Id,
		UserId:   info.UserId,
		Type:     balance_log_type.Recharge,
		Money:    info.PayAmount,
		Describe: "在线充值[" + strconv.FormatInt(info.Id, 10) + "]",
	}, func(tx *gorm.DB) error {
		if err := s.repositoryPayOrder.UpdateById(info.Id, &repositoryPayOrder.UpdateOrder{
			Status:       &after.Status,
			CompleteTime: &after.CompleteTime,
		}, tx); err != nil {
			return errors.Join(errors.New("更新订单失败"), err)
		}
		return s.createOrderLog(tx, info, &after, &model.PayOrderLog{
			OperatorId:   operatorId,
			OperatorType: operatorType,
			Type:         order_log_type.Pay,
			Content:      "订单已到账",
		})
	})
}
