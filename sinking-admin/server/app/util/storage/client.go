package storage

// Client 统一存储客户端。
type Client struct {
	storage        storage // 当前客户端绑定的存储实现。
	uploadIDSecret []byte  // 用于对上传任务 ID 做签名校验。
}

// New 根据统一配置创建存储客户端。
func New(config Config) (*Client, error) {
	storage, err := newStorage(config)
	if err != nil {
		return nil, err
	}

	return &Client{
		storage:        storage,
		uploadIDSecret: buildUploadIDSecret(config),
	}, nil
}

// NewLocal 使用本地目录创建客户端。
func NewLocal(config LocalConfig) (*Client, error) {
	return New(Config{
		Provider:        ProviderLocal,
		Root:            config.Root,
		Prefix:          config.Prefix,
		AccessKeySecret: config.UploadKey,
	})
}

// NewAliyunOSS 使用阿里云 OSS 配置创建客户端。
func NewAliyunOSS(config AliyunOSSConfig) (*Client, error) {
	return New(Config{
		Provider:        ProviderAliyunOSS,
		Endpoint:        config.Endpoint,
		Region:          config.Region,
		Bucket:          config.Bucket,
		AccessKeyID:     config.AccessKeyID,
		AccessKeySecret: config.AccessKeySecret,
		SecurityToken:   config.SecurityToken,
		Prefix:          config.Prefix,
		Domain:          config.Domain,
		UseHTTPS:        config.UseHTTPS,
	})
}

// capabilities 返回当前存储通道声明的能力集合。
func (c *Client) capabilities() capabilities {
	return c.storage.capabilities()
}

// encodeUploadID 将内部上传会话编码成可对外传递的任务 ID。
func (c *Client) encodeUploadID(session uploadSession) (string, error) {
	return encodeUploadID(c.uploadIDSecret, session)
}

// decodeUploadID 将外部传入的任务 ID 还原为内部上传会话。
func (c *Client) decodeUploadID(uploadID string) (uploadSession, error) {
	return decodeUploadID(c.uploadIDSecret, uploadID)
}
