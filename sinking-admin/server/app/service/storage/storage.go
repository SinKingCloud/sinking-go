package storage

import (
	"context"
	"io"
	"server/app/model"
	repositoryFile "server/app/repository/file"
	repositoryFileChannel "server/app/repository/file_channel"
	repositoryFileScene "server/app/repository/file_scene"
	"server/app/util/cache"
	"server/app/util/page"
	utilStorage "server/app/util/storage"
)

// Service service接口
type Service interface {
	CreateChannel(name string, types int, status int, config string) error                                                                 // 创建存储通道
	SelectChannel(where *repositoryFileChannel.SelectChannel, queryPage *page.Query) (*page.Result[*repositoryFileChannel.Channel], error) // 查询存储通道
	GetChannelIdNameMap(refresh bool) (map[int64]string, error)                                                                            // 获取通道名称映射
	DeleteChannel(id int64) error                                                                                                          // 删除存储通道
	UpdateChannel(id int64, data *repositoryFileChannel.UpdateChannel) error                                                               // 更新存储通道
	FindChannelById(id int64) (*Channel, error)                                                                                            // 获取存储通道详情

	CreateScene(data *model.FileScene) error                                                                           // 创建上传场景
	SelectScene(where *repositoryFileScene.SelectScene, queryPage *page.Query) (*page.Result[*model.FileScene], error) // 查询上传场景
	GetSceneIdNameMap(refresh bool) (map[int64]string, error)                                                          // 获取场景名称映射
	DeleteScene(id int64) error                                                                                        // 删除上传场景
	UpdateScene(id int64, data *repositoryFileScene.UpdateScene) error                                                 // 更新上传场景
	FindSceneById(id int64, refresh bool) (*model.FileScene, error)                                                    // 获取上传场景

	SelectFile(where *repositoryFile.SelectFile, queryPage *page.Query) (*page.Result[*model.File], error)                                                                                                                             // 查询文件列表
	UpdateFiles(ids []int64, data *repositoryFile.UpdateFile) error                                                                                                                                                                    // 批量更新文件
	DeleteFiles(ids []int64, clear bool) error                                                                                                                                                                                         // 批量删除文件
	Preview(sceneId int64, hash string) (*utilStorage.Preview, error)                                                                                                                                                                  // 获取文件预览信息
	SimpleUpload(ctx context.Context, sceneInfo *model.FileScene, body io.Reader, filename string, size int64) (string, error)                                                                                                         // 普通上传
	ChunkUpload(ctx context.Context, sceneInfo *model.FileScene, step string, uploadId string, hash string, filename string, totalSize int64, chunkSize int64, partNumber int, body io.Reader, size int64) (*ChunkUploadResult, error) // 分片上传
}

// service 注入结构
type service struct {
	repositoryFileChannel repositoryFileChannel.Interface
	repositoryFileScene   repositoryFileScene.Interface
	repositoryFile        repositoryFile.Interface
	cache                 cache.Interface
}

// NewService 实例化service
func NewService(repositoryFileChannel repositoryFileChannel.Interface, repositoryFileScene repositoryFileScene.Interface, repositoryFile repositoryFile.Interface, cache cache.Interface) *service {
	return &service{
		repositoryFileChannel: repositoryFileChannel,
		repositoryFileScene:   repositoryFileScene,
		repositoryFile:        repositoryFile,
		cache:                 cache,
	}
}
