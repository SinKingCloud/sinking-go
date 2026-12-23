package storage_channel_name

import "server/app/service"

// Map 映射数据
func Map() map[int64]string {
	data, err := service.Storage.GetChannelIdNameMap(false)
	if err != nil {
		return map[int64]string{}
	}
	return data
}
