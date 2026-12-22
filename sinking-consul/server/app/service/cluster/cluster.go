package cluster

import (
	"net/http"
	"sync"
	"time"

	"server/app/model"
	"server/app/repository/cluster"
	"server/app/service/config"
	"server/app/service/node"
	"server/app/service/setting"
	"server/app/util/cache"
	"server/app/util/page"
)

// Service 集群服务接口
type Service interface {
	Select(where *cluster.SelectCluster, queryPage *page.Query) (*page.Result[*model.Cluster], error)
	CountByStatus(status int) (int64, error)
	CountAll() (int64, error)
	Each(fun func(key string, value *model.Cluster) bool)
	Register(address string)
	MarkOfflineBefore(cutoff int64)
	GetLocalAddr() string
	RegisterRemoteService(remoteAddress string) error
	SynchronizeRemoteData(remoteAddress string) error
	SyncDataLock(owner string) error
	SyncDataUnLock(owner string) error
	CreateConfig(data *model.Config) error
	UpdateConfig(data *ConfigUpdateValidate) error
	DeleteConfig(keys []*model.Config) error
	UpdateNode(data *NodeUpdateValidate) error
	DeleteNode(addresses []string) error
	Save() error
}

// service 集群服务
type service struct {
	repository    cluster.Interface
	cache         cache.Interface
	setting       setting.Service
	nodeService   node.Service
	configService config.Service

	saveMu       sync.Mutex
	saved        map[string]*model.Cluster
	syncMu       sync.Mutex
	syncCount    int
	lockOwner    string
	lockUntil    time.Time
	syncDone     chan struct{}
	nodeSync     sync.Map // 远端地址 -> *nodeSyncState
	clusterPool  sync.Map
	globalClient *http.Client
}

// NewService 创建集群服务
func NewService(repository cluster.Interface, cache cache.Interface, setting setting.Service, nodeService node.Service, configService config.Service) Service {
	s := &service{
		repository:    repository,
		saved:         make(map[string]*model.Cluster),
		cache:         cache,
		setting:       setting,
		nodeService:   nodeService,
		configService: configService,
		globalClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     30 * time.Second,
				DisableKeepAlives:   false,
				TLSHandshakeTimeout: 5 * time.Second,
			},
		},
	}
	s.initialize()
	return s
}
