package cronjobs

import (
	"runtime/debug"
	"stratmastergodb/internal/logger"
	"stratmastergodb/internal/maincontext"

	"github.com/robfig/cron/v3"
)

// StartCronJobs запускает cron-планировщик
func StartCronJobs(ctx *maincontext.MainContext) (*cron.Cron, error) {
	c := cron.New()
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log := logger.GetLogger()
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
			)
		}
	}()
	// Регистрация наших функций по расписанию
	if _, err := c.AddFunc("@every 1m", func() {
		RunEveryMinute(ctx.GetApiClients(), ctx.GetLogger(), ctx.GetDB(), ctx.GetCfg(), ctx.GetTreeNodesMap())
	}); err != nil {
		return nil, err
	}
	if _, err := c.AddFunc("@hourly", RunHourly); err != nil {
		return nil, err
	}
	if _, err := c.AddFunc(ctx.Cfg.App.TimeOutBat, func() {
		RunDaily(ctx.GetApiClients(), ctx.GetLogger(), ctx.GetDB(), ctx.GetCfg(), ctx.GetNodesAdmin())
	}); err != nil {
		return nil, err
	}

	return c, nil
}
