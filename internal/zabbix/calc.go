package zabbix

import (
	"context"
	"fmt"
	"log/slog"
	"stratmastergodb/internal/config"
)

// GetAllVersionsZabbix - заполняет в конфиге версии zabbix для всех клиентов
func GetAllVersionsZabbix(cfg *config.Config, ctx context.Context, log *slog.Logger) {

	for i, client := range cfg.Api {

		if client.Many {
			for j, zbx := range client.ZabbixMany {
				z := NewClient("http://" + zbx.Host + "/api_jsonrpc.php")
				zabbixVer, err := z.GetZabbixVersion(ctx)
				if err != nil {
					log.Error("При получении версии Zabbix", "host", client.ManyName[j].NameRus, "error", err)
				} else {
					cfg.Api[i].ZabbixMany[j].Version = zabbixVer.Version
				}
			}

		} else {
			z := NewClient("http://" + client.Zabbix.Host + "/api_jsonrpc.php")
			zabbixVer, err := z.GetZabbixVersion(ctx)
			if err != nil {
				log.Error("При получении версии Zabbix", "host", client.NameRus, "error", err)
			} else {
				cfg.Api[i].Zabbix.Version = zabbixVer.Version

			}
		}

	}
}

// MakeAllZabbixClients создает множество клиентов для работы с zabbix
func MakeAllZabbixClients(cfg *config.Config) map[string]ZabbixClient {
	var ZabbixClients = make(map[string]ZabbixClient)
	for _, object := range cfg.Api {
		if object.Many {
			for j, zabbixMany := range object.ZabbixMany {
				zbxClient := NewClient("http://" + zabbixMany.Host + "/api_jsonrpc.php")
				zbxClient.Login(zabbixMany.User, zabbixMany.Password, zabbixMany.Version)
				zbxClient.ups_group = zabbixMany.UpsGroupId
				ZabbixClients[object.ManyName[j].Name] = *zbxClient

			}
		} else {
			zbxClient := NewClient("http://" + object.Zabbix.Host + "/api_jsonrpc.php")
			zbxClient.Login(object.Zabbix.User, object.Zabbix.Password, object.Zabbix.Version)
			zbxClient.ups_group = object.Zabbix.UpsGroupId
			ZabbixClients[object.Name] = *zbxClient
		}

	}
	return ZabbixClients
}

// TODO получить данные по проблемам из Zabbix для ИБП для каждого объекта и отдать в хендлер не возвращать ошибку
func GetAllProblemsZabbixIBP(ctx context.Context, agentszabbix map[string]ZabbixClient, log *slog.Logger) (map[string][]*Event, error) {
	var allProblems = make(map[string][]*Event)
	for name, client := range agentszabbix {
		if client.token != "" {
			problems, err := client.GetProblem(ctx, client.ups_group)
			if err != nil {
				log.Error("при получении проблем для каждого объекта", slog.String("", err.Error()))
			}
			allProblems[name] = problems
		}
	}
	fmt.Println(allProblems)
	return allProblems, nil
}
