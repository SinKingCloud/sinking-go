package enum

import (
	"server/app/enum/balance_log_type"
	"server/app/enum/channel_plugin"
	"server/app/enum/file_status"
	"server/app/enum/menu_status"
	"server/app/enum/menu_type"
	"server/app/enum/message_status"
	"server/app/enum/order_log_operator_type"
	"server/app/enum/order_log_type"
	"server/app/enum/order_pay_status"
	"server/app/enum/order_status"
	"server/app/enum/order_type"
	"server/app/enum/pay_channel_name"
	"server/app/enum/pay_channel_status"
	"server/app/enum/pay_channel_type"
	"server/app/enum/pay_type"
	"server/app/enum/permission_code"
	"server/app/enum/real_auth_status"
	"server/app/enum/real_auth_type"
	"server/app/enum/role_name"
	"server/app/enum/role_status"
	"server/app/enum/scene_login"
	"server/app/enum/scene_name"
	"server/app/enum/scene_status"
	"server/app/enum/storage_channel_name"
	"server/app/enum/storage_channel_status"
	"server/app/enum/storage_channel_type"
	"server/app/enum/task_concurrent"
	"server/app/enum/task_status"
	"server/app/enum/task_type"
	"server/app/enum/user_log_type"
	"server/app/enum/user_status"
)

// Data 枚举信息
var Data = map[string]interface{}{
	"admin.user": map[string]interface{}{
		"status": user_status.Map(), //用户状态
	},
	"admin.user_log": map[string]interface{}{
		"type": user_log_type.Map(), //操作日志类型
	},
	"admin.role": func() interface{} {
		return map[string]interface{}{
			"status": role_status.Map(), //角色状态
			"names":  role_name.Map(),   //角色名称
		}
	},
	"admin.menu": map[string]interface{}{
		"status": menu_status.Map(), //菜单状态
		"types":  menu_type.Map(),   //菜单类型
	},
	"admin.permission": func() interface{} {
		return map[string]interface{}{
			"codes": permission_code.Map(), //权限枚举
		}
	},
	"user.user": map[string]interface{}{
		"status": user_status.Map(), //用户状态
	},
	"user.real_auth": map[string]interface{}{
		"status": real_auth_status.Map(), //实名状态
		"type":   real_auth_type.Map(),   //实名类型
	},
	"user.message": map[string]interface{}{
		"status": message_status.Map(), //消息状态
	},
	"pay.pay": map[string]interface{}{
		"type": pay_type.Map(), //允许支付类型
	},
	"pay.channel": func() interface{} {
		return map[string]interface{}{
			"status": pay_channel_status.Map(), //通道状态
			"plugin": channel_plugin.Map(),     //通道插件
			"type":   pay_channel_type.Map(),   //通道类型
			"name":   pay_channel_name.Map(),   //名称映射
		}
	},
	"pay.order": map[string]interface{}{
		"status":     order_status.Map(),     //订单状态
		"type":       order_type.Map(),       //订单类型
		"pay_status": order_pay_status.Map(), //支付状态
	},
	"pay.order_log": map[string]interface{}{
		"type":          order_log_type.Map(),          //订单日志类型
		"operator_type": order_log_operator_type.Map(), //订单日志操作人类型
	},
	"pay.balance_log": map[string]interface{}{
		"type": balance_log_type.Map(), //余额日志操作类型
	},
	"storage.channel": func() interface{} {
		return map[string]interface{}{
			"status": storage_channel_status.Map(), //存储通道状态
			"type":   storage_channel_type.Map(),   //存储通道类型
			"name":   storage_channel_name.Map(),   //存储通道名称
		}
	},
	"storage.file": map[string]interface{}{
		"status": file_status.Map(), //文件状态
	},
	"storage.scene": func() interface{} {
		return map[string]interface{}{
			"status": scene_status.Map(), //场景状态
			"name":   scene_name.Map(),   //场景名称
			"login":  scene_login.Map(),  //是否登录
		}
	},
	"cron.task": map[string]interface{}{
		"status":      task_status.Map(),     //任务状态
		"types":       task_type.Map(),       //任务类型
		"concurrents": task_concurrent.Map(), //并发状态
	},
}
