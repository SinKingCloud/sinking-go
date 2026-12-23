package pay

import (
	"errors"
	"net/http"
	"server/app/constant"
	"server/app/enum/channel_plugin"
	"server/app/enum/order_status"
	channel_status "server/app/enum/pay_channel_status"
	"server/app/enum/pay_type"
	utilPay "server/app/util/pay"
	"server/app/util/str"
	"strconv"
	"strings"
	"time"
)

// Submit 提交订单支付
func (s *service) Submit(id int64) (string, error) {
	info, err := s.FindOrderById(id)
	if err != nil {
		return "", err
	}
	if info.Status != order_status.UnPay {
		return "", errors.New("该订单已支付或已关闭,无需支付")
	}
	expiredTime := time.Time(info.ExpiredTime)
	if !expiredTime.IsZero() && !expiredTime.After(time.Now()) {
		return "", errors.New("该订单已过期,请重新下单")
	}
	if info.Amount > 0 {
		return s.getPayUrl(info.ChannelId, info.Id, info.Name, info.Amount)
	}
	tradeNo, err := str.GetSnowWorkIns().TryGetId()
	if err != nil {
		return "", errors.New("生成交易编号失败")
	}
	if err = s.payOrder(info.Id, strconv.FormatInt(tradeNo, 10), 0, str.DateTime(time.Now()), 0); err != nil {
		return "", err
	}
	return s.GetPayResultPageUrl(200), nil
}

// Callback 验证支付通道的回调，订单处理完成后再向网关确认。
func (s *service) Callback(channelId int64, req *http.Request) (int, http.Header, string, error) {
	client, _, err := s.getPay(channelId)
	if err != nil {
		return http.StatusInternalServerError, nil, "fail", err
	}
	data, err := client.ParseCallback(req)
	if err == nil {
		switch {
		case data == nil:
			err = errors.New("回调信息不能为空")
		case !data.Status:
			err = errors.New("该订单回调信息支付状态为未支付")
		case data.Id <= 0:
			err = errors.New("订单ID错误")
		default:
			payTime, parseErr := time.ParseInLocation(time.DateTime, strings.TrimSpace(data.PayTime), time.Local)
			if parseErr != nil {
				payTime = time.Now()
			}
			err = s.payOrder(data.Id, strings.TrimSpace(data.TradeNo), data.Money, str.DateTime(payTime), 0)
		}
	}
	if err != nil {
		code, header, body := client.FailResponse()
		return code, header, body, err
	}
	code, header, body := client.SuccessResponse()
	return code, header, body, nil
}

// GetPayResultPageUrl 获取支付结果页地址
func (s *service) GetPayResultPageUrl(code int) string {
	resultPath := "/#/pay?code=" + strconv.Itoa(code)
	if s.configService == nil {
		return resultPath
	}
	config := s.configService.GetSysConfigs(constant.WebGroup, false)
	webUrl := strings.TrimRight(strings.TrimSpace(config[constant.WebUrl]), "/")
	return webUrl + resultPath
}

// getPayUrl 获取支付跳转链接
func (s *service) getPayUrl(channelId int64, orderId int64, name string, money float64) (string, error) {
	if s.configService == nil {
		return "", errors.New("配置服务未初始化")
	}
	config := s.configService.GetSysConfigs(constant.WebGroup, false)
	apiUrl := strings.TrimRight(strings.TrimSpace(config[constant.WebApi]), "/")
	if apiUrl == "" {
		return "", errors.New("网站API地址不能为空")
	}
	client, channelInfo, err := s.getPay(channelId)
	if err != nil {
		return "", err
	}
	callbackUrl := apiUrl + "/callback/pay/" + strconv.FormatInt(channelInfo.Id, 10)
	url, err := client.Submit(&utilPay.Order{
		Id:        orderId,
		Name:      name,
		Money:     money,
		NotifyUrl: callbackUrl + "/notify",
		ReturnUrl: callbackUrl + "/return",
		PayType:   channelInfo.Type,
	})
	if err != nil {
		return "", errors.New("获取支付信息失败")
	}
	return url, nil
}

// getPayChannel 根据支付方式选取通道
func (s *service) getPayChannel(payType string, config *Config) (*Channel, error) {
	var id int64
	switch payType {
	case pay_type.Alipay:
		id = config.Alipay
	case pay_type.Wxpay:
		id = config.Wxpay
	case pay_type.Balance:
		if config.Balance > 0 {
			return &Channel{Type: pay_type.Balance, Name: "余额支付", Status: channel_status.Enable}, nil
		}
	}
	if id <= 0 {
		return nil, errors.New("未开启该支付方式")
	}
	info, err := s.FindChannelById(id, false)
	if err != nil || info == nil || info.Id <= 0 {
		return nil, errors.Join(errors.New("支付通道不存在"), err)
	}
	return info, nil
}

// getPay 获取支付对象
func (s *service) getPay(id int64) (client utilPay.Interface, channel *Channel, err error) {
	info, err := s.FindChannelById(id, false)
	if err != nil {
		return nil, nil, errors.Join(errors.New("获取支付通道信息失败"), err)
	}
	if info.Status != channel_status.Enable {
		return nil, nil, errors.Join(errors.New("获取支付通道信息失败"), errors.New("该通道已被禁用,请重新发起支付"))
	}
	switch info.Plugin {
	case channel_plugin.Alipay:
		config, ok := info.Config.(Alipay)
		if !ok {
			client, err = nil, errors.New("获取支付通道配置信息失败")
		} else {
			client, err = utilPay.NewAlipayGateway(config.AppId, config.PrivateKey, config.PublicKey)
		}
	case channel_plugin.Epay:
		config, ok := info.Config.(Epay)
		if !ok {
			client, err = nil, errors.New("获取支付通道配置信息失败")
		} else {
			client, err = utilPay.NewEpayGateway(config.Pid, config.Key, config.Url)
		}
	default:
		client = nil
		err = errors.New("获取支付通道类型失败")
	}
	return client, info, err
}
