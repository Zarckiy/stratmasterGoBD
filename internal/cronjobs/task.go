package cronjobs

import (
	"fmt"
	"log/slog"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logic/tree"
	"time"
)

// Запуск cron-задач 1 раз в минуту, каждый час и ежедневно
func RunEveryMinute(apiClients []*api.APIClient, log *slog.Logger, db *db.SQLDatabase, cfg *config.Config, TreeNodesMap map[string]*tree.NodeData) {

	tree.TreeWork(apiClients, log, db, cfg, TreeNodesMap)
	fmt.Println("Cron Выполняется каждую минуту:", time.Now())
}

// Запуск cron-задач каждый час и ежедневно
func RunHourly() {
	fmt.Println("Cron Выполняется каждый час:", time.Now())
}

// Запуск cron-задач ежедневно в полночь
func RunDaily() {
	fmt.Println("Cron Выполняется ежедневно в полночь:", time.Now())
}
