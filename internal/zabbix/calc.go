package zabbix

import (
	"context"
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
				ZabbixClients[object.ManyName[j].Name] = *zbxClient

			}
		} else {
			zbxClient := NewClient("http://" + object.Zabbix.Host + "/api_jsonrpc.php")
			zbxClient.Login(object.Zabbix.User, object.Zabbix.Password, object.Zabbix.Version)
			ZabbixClients[object.Name] = *zbxClient
		}

	}
	return ZabbixClients
}

//TODO получить данные по проблемам из Zabbix для ИБП для каждого объекта и отдать в хендлер
// создать новые Клиенты для zabbix
