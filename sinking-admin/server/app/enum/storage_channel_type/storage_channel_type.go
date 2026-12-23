package storage_channel_type

const (
	Aliyun = iota // 阿里云
	Local         // 本地存储
)

// Map 映射数据
func Map() map[int]string {
	return map[int]string{
		Aliyun: "阿里云",
		Local:  "本地存储",
	}
}
