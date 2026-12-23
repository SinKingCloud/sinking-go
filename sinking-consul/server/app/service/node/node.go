package node

import (
	"crypto/rand"
	"sync"

	"server/app/model"
	repositoryNode "server/app/repository/node"
	"server/app/util/cache"
	"server/app/util/page"
)

// Service 节点服务接口
type Service interface {
	SelectInAddress(addresses []string) ([]*model.Node, error)
	Select(where *repositoryNode.SelectNode, queryPage *page.Query) (*page.Result[*model.Node], error)
	CountByOnlineStatus(onlineStatus int) (int64, error)
	CountAll() (int64, error)
	Save() error
	Each(group string, fun func(value *Node))
	Sets(list []*Node)
	SetOperateTime(group string)
	GetOperateTime(group string) int64
	Register(group string, name string, address string)
	MarkOfflineBefore(cutoff int64)
	NextVersion(addresses []string) int64
	GetSyncNodes() []*Node
	SyncNodes(cursor SyncCursor) *SyncResult
	ApplySync(data *SyncResult) error
	GetAllOnlineNodes(group string) []*model.Node
	DeleteByAddress(addresses []string, versions ...int64) error
	UpdateByAddresses(addresses []string, data *repositoryNode.UpdateNode) error
	Create(data *model.Node) error
}

// service 节点服务
type service struct {
	repository repositoryNode.Interface
	cache      cache.Interface

	operationMu             sync.Mutex // 串行执行保存、创建、编辑和删除，不阻塞心跳。
	nodePool                map[string]map[string]*Node
	byAddress               map[string]*Node
	deleted                 map[string]deletion
	deleteRevision          uint64
	dirty                   map[string]struct{}
	cursor                  SyncCursor
	nodeLock                sync.RWMutex
	nodeLastOperateTime     map[string]int64
	nodeLastOperateTimeLock sync.RWMutex
}

// NewService 创建节点服务
func NewService(repository repositoryNode.Interface, cache cache.Interface) (Service, error) {
	s := &service{
		repository:          repository,
		cursor:              SyncCursor{Epoch: rand.Text()},
		cache:               cache,
		nodePool:            make(map[string]map[string]*Node),
		byAddress:           make(map[string]*Node),
		deleted:             make(map[string]deletion),
		dirty:               make(map[string]struct{}),
		nodeLastOperateTime: make(map[string]int64),
	}
	if err := s.initialize(); err != nil {
		return nil, err
	}
	return s, nil
}
