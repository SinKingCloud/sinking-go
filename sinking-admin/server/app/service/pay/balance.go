package pay

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/enum/balance_log_type"
	"server/app/model"
	repositoryPayBalanceLog "server/app/repository/pay_balance_log"
	"server/app/util/page"
	"server/app/util/str"
	"strconv"

	"gorm.io/gorm"
)

// GetBalanceByUserId 通过用户ID查询余额
func (s *service) GetBalanceByUserId(userId int64, refresh bool) (*Balance, error) {
	if userId <= 0 {
		return nil, errors.New("用户ID错误")
	}
	cacheKey := constant.CacheNameWithBalance + strconv.FormatInt(userId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			var result *Balance
			if err := json.Unmarshal([]byte(data), &result); err == nil {
				return result, nil
			}
		}
	}
	info, err := s.repositoryPayBalance.FindOrCreateByUserId(userId)
	if err != nil {
		return nil, err
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("获取余额信息失败")
	}
	data := &Balance{
		Money:         info.Money,
		Frozen:        info.Frozen,
		TotalRecharge: info.TotalRecharge,
		TotalConsume:  info.TotalConsume,
		CreateTime:    info.CreateTime,
		UpdateTime:    info.UpdateTime,
	}
	if bytes, err2 := json.Marshal(data); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(bytes), constant.CacheTimeWithBalance)
	}
	return data, nil
}

// SelectBalanceLog 查询用户余额明细
func (s *service) SelectBalanceLog(where *repositoryPayBalanceLog.SelectBalanceLog, queryPage *page.Query) (*page.Result[*BalanceLog], error) {
	if where == nil {
		return nil, errors.New("参数错误")
	}
	if where.Type != nil {
		if _, ok := balance_log_type.Map()[*where.Type]; !ok {
			return nil, errors.New("类型参数不合法")
		}
	}
	items, err := s.repositoryPayBalanceLog.Select(where, queryPage)
	if err != nil {
		return nil, err
	}
	list := make([]*BalanceLog, 0, len(items.List))
	for _, item := range items.List {
		if item == nil {
			list = append(list, nil)
			continue
		}
		list = append(list, &BalanceLog{
			Id:           item.Id,
			Type:         item.Type,
			Money:        item.Money,
			MoneyBefore:  item.MoneyBefore,
			MoneyAfter:   item.MoneyAfter,
			FrozenBefore: item.FrozenBefore,
			FrozenAfter:  item.FrozenAfter,
			Describe:     item.Describe,
			CreateTime:   item.CreateTime,
		})
	}
	return &page.Result[*BalanceLog]{
		Total:            items.Total,
		Page:             items.Page,
		PageSize:         items.PageSize,
		List:             list,
		HasMore:          items.HasMore,
		NextCursorId:     items.NextCursorId,
		NextCursorLastId: items.NextCursorLastId,
	}, nil
}

// OperateBalance 后台加款、扣款、冻结或解冻。
func (s *service) OperateBalance(userId int64, money float64, frozen bool, operatorId int64, remark string) (string, error) {
	if userId <= 0 {
		return "", errors.New("用户ID错误")
	}
	if money == 0 {
		return "", errors.New("变更金额不能为0")
	}
	logType := balance_log_type.Additional
	switch {
	case frozen && money < 0:
		logType = balance_log_type.Defrost
	case frozen:
		logType = balance_log_type.Freeze
	case money < 0:
		logType = balance_log_type.Deduct
	}
	if frozen {
		money = -money
	}
	describe := "操作人ID:" + strconv.FormatInt(operatorId, 10)
	if remark != "" {
		describe += " 备注:" + remark
	}
	err := s.changeBalance(&model.PayBalanceLog{
		UserId:   userId,
		Type:     logType,
		Money:    money,
		Describe: describe,
	}, nil)
	if err != nil {
		return "", err
	}
	return balance_log_type.Map()[logType], nil
}

// changeBalance 同一用户的余额变更串行执行，订单状态与余额明细在同一事务中提交。
func (s *service) changeBalance(detail *model.PayBalanceLog, saveOrder func(*gorm.DB) error) error {
	if detail.UserId <= 0 {
		return errors.New("用户ID错误")
	}
	key := strconv.FormatInt(detail.UserId, 10)
	lockKey := constant.LockBalanceOperate + key
	if !s.cache.Lock(lockKey, constant.LockTimeBalanceOperate) {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(lockKey)

	// 充值明细使用订单 ID，其他余额变更单独生成明细 ID。
	if detail.Type != balance_log_type.Recharge && detail.Money != 0 {
		id, err := str.GetSnowWorkIns().TryGetId()
		if err != nil {
			return errors.Join(errors.New("生成余额明细ID失败"), err)
		}
		detail.Id = id
	}
	err := s.database.Transaction(func(tx *gorm.DB) error {
		if detail.Money != 0 {
			if err := s.updateBalance(detail, tx); err != nil {
				return err
			}
		}
		if saveOrder != nil {
			return saveOrder(tx)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.cache.Delete(constant.CacheNameWithBalance + key)
	return nil
}

// updateBalance 明细金额为可用余额的增减，冻结余额按反方向变更。
func (s *service) updateBalance(detail *model.PayBalanceLog, tx *gorm.DB) error {
	info, err := s.repositoryPayBalance.FindOrCreateByUserId(detail.UserId, tx)
	if err != nil {
		return errors.Join(errors.New("获取余额信息失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("获取余额信息失败")
	}
	detail.MoneyBefore = info.Money
	detail.MoneyAfter = info.Money + detail.Money
	detail.FrozenBefore = info.Frozen
	detail.FrozenAfter = info.Frozen
	frozen := detail.Type == balance_log_type.Freeze || detail.Type == balance_log_type.Defrost
	if frozen {
		detail.FrozenAfter -= detail.Money
	}
	if detail.MoneyAfter < 0 {
		return errors.New("余额不足")
	}
	if detail.FrozenAfter < 0 {
		return errors.New("冻结余额不足")
	}
	if err = s.repositoryPayBalance.Money(detail.UserId, detail.Money, tx); err != nil {
		return errors.Join(errors.New("更新余额失败"), err)
	}
	if frozen {
		if err = s.repositoryPayBalance.Frozen(detail.UserId, -detail.Money, tx); err != nil {
			return errors.Join(errors.New("更新冻结余额失败"), err)
		}
	}
	if detail.Type == balance_log_type.Recharge {
		if err = s.repositoryPayBalance.TotalRecharge(detail.UserId, detail.Money, tx); err != nil {
			return errors.Join(errors.New("更新累计充值失败"), err)
		}
	}
	if err = s.repositoryPayBalanceLog.Create(detail, tx); err != nil {
		return errors.Join(errors.New("创建余额明细失败"), err)
	}
	return nil
}
