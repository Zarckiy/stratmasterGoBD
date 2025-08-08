package maincontext

import (
	"log/slog"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logic/nodes"
	"stratmastergodb/internal/logic/tree"
	"sync"
)

type MainContext struct {
	mu sync.Mutex

	ApiClients   []*api.APIClient // список клиентов API
	Log          *slog.Logger
	DataBase     *db.SQLDatabase
	Cfg          *config.Config
	TreeNodesMap map[string]*tree.NodeData // Для дерева узлов

	NodesAdmin map[string]*nodes.RespNodeAdmin
}

func NewMainContext(apiClients []*api.APIClient, cfg *config.Config, log *slog.Logger, db *db.SQLDatabase) *MainContext {
	return &MainContext{
		ApiClients:   apiClients,
		Cfg:          cfg,
		Log:          log,
		DataBase:     db,
		TreeNodesMap: map[string]*tree.NodeData{},

		NodesAdmin: map[string]*nodes.RespNodeAdmin{},
	}

}

// Accessors для полей
func (mc *MainContext) GetLogger() *slog.Logger {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	return mc.Log
}

func (mc *MainContext) GetDB() *db.SQLDatabase {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	return mc.DataBase
}

func (mc *MainContext) GetCfg() *config.Config {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	return mc.Cfg
}

func (mc *MainContext) GetApiClients() []*api.APIClient {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	return mc.ApiClients
}

func (mc *MainContext) GetTreeNodesMap() map[string]*tree.NodeData {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	return mc.TreeNodesMap
}

func (mc *MainContext) GetNodesAdmin() map[string]*nodes.RespNodeAdmin {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	return mc.NodesAdmin
}

// Setters для полей

func (mc *MainContext) SetNodesAdmin(nodesAdmin map[string]*nodes.RespNodeAdmin) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	mc.NodesAdmin = nodesAdmin
}
