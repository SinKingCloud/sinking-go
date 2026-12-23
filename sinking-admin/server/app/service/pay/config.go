package pay

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	channel_status "server/app/enum/pay_channel_status"
	"strconv"
	"strings"
)

// GetConfig 获取支付配置
func (s *service) GetConfig(refresh bool) *Config {
	if !refresh {
		if data, exists := s.cache.Get(constant.CacheNameWithPayConfig); exists && data != "" {
			var result *Config
			if err := json.Unmarshal([]byte(data), &result); err == nil {
				return result
			}
		}
	}
	if s.configService == nil {
		return nil
	}
	values := s.configService.GetSysConfigs(constant.PayGroup, false)

	minPay, _ := strconv.ParseFloat(strings.TrimSpace(values[constant.PayMin]), 64)
	maxPay, _ := strconv.ParseFloat(strings.TrimSpace(values[constant.PayMax]), 64)
	if minPay < 0 {
		minPay = 0
	}
	if maxPay < 0 {
		maxPay = 0
	}
	balance, _ := strconv.ParseInt(strings.TrimSpace(values[constant.PayBalance]), 10, 64)
	alipay, _ := strconv.ParseInt(strings.TrimSpace(values[constant.PayAlipay]), 10, 64)
	wxpay, _ := strconv.ParseInt(strings.TrimSpace(values[constant.PayWxpay]), 10, 64)
	expire, _ := strconv.ParseInt(strings.TrimSpace(values[constant.PayExpire]), 10, 64)
	if balance < 0 {
		balance = 0
	}
	if alipay < 0 {
		alipay = 0
	}
	if wxpay < 0 {
		wxpay = 0
	}
	if alipay != 0 {
		info, err := s.FindChannelById(alipay, false)
		if err != nil || info == nil || info.Id <= 0 || info.Status != channel_status.Enable {
			alipay = 0
		}
	}
	if wxpay != 0 {
		info, err := s.FindChannelById(wxpay, false)
		if err != nil || info == nil || info.Id <= 0 || info.Status != channel_status.Enable {
			wxpay = 0
		}
	}
	if expire < 5 {
		expire = 5
	}
	result := &Config{
		Min:     minPay,
		Max:     maxPay,
		Balance: balance,
		Alipay:  alipay,
		Wxpay:   wxpay,
		Expire:  expire,
	}
	if bytes, err := json.Marshal(result); err == nil {
		s.cache.SetWithExpire(constant.CacheNameWithPayConfig, string(bytes), constant.CacheTimeWithPayConfig)
	}
	return result
}

// SetConfig 更新支付配置
func (s *service) SetConfig(data *Config) error {
	if data == nil {
		return errors.New("支付配置不能为空")
	}
	if data.Min > 0 && data.Max > 0 && data.Min > data.Max {
		return errors.New("最小充值金额不能大于最大充值金额")
	}
	if s.configService == nil {
		return errors.New("配置服务未初始化")
	}
	if data.Expire < 5 {
		data.Expire = 5
	}
	if data.Alipay != 0 {
		info, err := s.FindChannelById(data.Alipay, false)
		if err != nil {
			return errors.Join(errors.New("支付宝支付通道不存在"), err)
		}
		if info.Status != channel_status.Enable {
			return errors.New("支付宝支付通道已禁用")
		}
	}
	if data.Wxpay != 0 {
		info, err := s.FindChannelById(data.Wxpay, false)
		if err != nil {
			return errors.Join(errors.New("微信支付通道不存在"), err)
		}
		if info.Status != channel_status.Enable {
			return errors.New("微信支付通道已禁用")
		}
	}
	if !s.configService.SetSysConfigs(map[string]string{
		constant.PayMin:     strconv.FormatFloat(data.Min, 'f', -1, 64),
		constant.PayMax:     strconv.FormatFloat(data.Max, 'f', -1, 64),
		constant.PayBalance: strconv.FormatInt(data.Balance, 10),
		constant.PayAlipay:  strconv.FormatInt(data.Alipay, 10),
		constant.PayWxpay:   strconv.FormatInt(data.Wxpay, 10),
		constant.PayExpire:  strconv.FormatInt(data.Expire, 10),
	}) {
		return errors.New("更新支付配置失败")
	}
	s.cache.Delete(constant.CacheNameWithPayConfig)
	return nil
}
