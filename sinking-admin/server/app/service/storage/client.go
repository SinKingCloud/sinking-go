package storage

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"server/app/constant"
	channel_type "server/app/enum/storage_channel_type"
	utilStorage "server/app/util/storage"
	"strings"
)

// formatSetting 按通道类型解析存储配置。
func (s *service) formatSetting(config string, types int) interface{} {
	switch types {
	case channel_type.Aliyun:
		var data AliyunSetting
		_ = json.Unmarshal([]byte(config), &data)
		return data
	case channel_type.Local:
		var data localConfig
		_ = json.Unmarshal([]byte(config), &data)
		return LocalSetting{Path: data.Path, uploadKey: data.UploadKey}
	default:
		return map[string]string{}
	}
}

// checkSetting 验证保存通道配置所需的字段。
func (s *service) checkSetting(config string, info *Channel) (string, error) {
	var setting interface{}
	switch info.Type {
	case channel_type.Aliyun:
		var data AliyunSetting
		if err := json.Unmarshal([]byte(config), &data); err != nil {
			return "", errors.New("配置格式不正确")
		}
		switch {
		case data.Path == "":
			return "", errors.New("path不能为空")
		case data.Domain == "":
			return "", errors.New("domain不能为空")
		case data.Bucket == "":
			return "", errors.New("bucket不能为空")
		case data.Endpoint == "":
			return "", errors.New("endpoint不能为空")
		case data.AccessKeyID == "":
			return "", errors.New("AccessKeyID不能为空")
		case data.AccessKeySecret == "":
			return "", errors.New("AccessKeySecret不能为空")
		}
		setting = data
	case channel_type.Local:
		var data LocalSetting
		if err := json.Unmarshal([]byte(config), &data); err != nil {
			return "", errors.New("配置格式不正确")
		}
		data.Path = strings.TrimSpace(data.Path)
		old, ok := info.Config.(LocalSetting)
		if ok && old.Path != data.Path {
			exists, err := s.repositoryFile.ExistsByChannelId(info.Id)
			if err != nil {
				return "", errors.New("获取文件使用信息失败")
			}
			if exists {
				return "", errors.New("该通道已有文件，不能修改存储目录")
			}
		}
		// 保存相同目录时保留密钥，正在上传的分片可以继续使用原任务ID。
		data.uploadKey = old.uploadKey
		if data.uploadKey == "" || old.Path != data.Path {
			data.uploadKey = rand.Text()
		}
		if _, err := s.newLocalClient(data); err != nil {
			return "", err
		}
		setting = localConfig{Path: data.Path, UploadKey: data.uploadKey}
	default:
		return "", errors.New("不支持的通道类型")
	}
	value, err := json.Marshal(setting)
	if err != nil {
		return "", errors.New("配置格式化失败")
	}
	return string(value), nil
}

// newLocalClient 本地文件统一保存在数据目录下。
func (s *service) newLocalClient(config LocalSetting) (utilStorage.Storage, error) {
	client, err := utilStorage.NewLocal(utilStorage.LocalConfig{
		Root:      constant.StoragePath,
		Prefix:    config.Path,
		UploadKey: config.uploadKey,
	})
	if err != nil {
		return nil, err
	}
	return client, nil
}

// newClient 使用已加载的通道，避免上传时重复读取配置。
func (s *service) newClient(info *Channel) (utilStorage.Storage, error) {
	switch config := info.Config.(type) {
	case LocalSetting:
		return s.newLocalClient(config)
	case AliyunSetting:
		client, err := utilStorage.NewAliyunOSS(utilStorage.AliyunOSSConfig{
			Endpoint:        config.Endpoint,
			Bucket:          config.Bucket,
			AccessKeyID:     config.AccessKeyID,
			AccessKeySecret: config.AccessKeySecret,
			Prefix:          config.Path,
			Domain:          config.Domain,
			UseHTTPS:        true,
		})
		if err != nil {
			return nil, errors.New("实例化通道失败")
		}
		return client, nil
	default:
		return nil, errors.New("不支持的通道类型")
	}
}
