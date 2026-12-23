package storage

import "server/app/util/str"

// Channel 存储通道
type Channel struct {
	Id         int64        `json:"id"`
	Type       int          `json:"type"`
	Name       string       `json:"name"`
	Config     interface{}  `json:"config"`
	Status     int          `json:"status"`
	CreateTime str.DateTime `json:"create_time"`
	UpdateTime str.DateTime `json:"update_time"`
}

// LocalSetting 本地存储设置
type LocalSetting struct {
	Path      string `json:"path"` //保存路径
	uploadKey string //分片任务签名密钥，不返回给前端
}

// localConfig 保存本地通道配置。
type localConfig struct {
	Path      string `json:"path"`
	UploadKey string `json:"upload_key"`
}

// AliyunSetting 阿里云设置
type AliyunSetting struct {
	AccessKeyID     string `json:"access_key_id"`     //AccessKeyId
	AccessKeySecret string `json:"access_key_secret"` //AccessKeySecret
	Bucket          string `json:"bucket"`            //Bucket名称
	Endpoint        string `json:"endpoint"`          //地域域名
	Path            string `json:"path"`              //保存路径
	Domain          string `json:"domain"`            //绑定域名
}

const (
	ChunkUploadStepInit   = "init"   // 初始化上传步骤
	ChunkUploadStepUpload = "upload" // 上传分片步骤
	ChunkUploadStepStatus = "status" // 查询上传状态步骤
	ChunkUploadStepFinish = "finish" // 完成上传步骤
)

// ChunkUploadResult 分片上传结果。
type ChunkUploadResult struct {
	UploadId       string `json:"upload_id,omitempty"`       // 上传任务ID
	Done           bool   `json:"done,omitempty"`            // 是否完成上传
	Url            string `json:"url,omitempty"`             // 预览地址
	UploadedParts  []int  `json:"uploaded_parts,omitempty"`  // 已上传分片
	CommittedBytes int64  `json:"committed_bytes,omitempty"` // 已提交字节数
}
