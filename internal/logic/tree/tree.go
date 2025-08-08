package tree

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"time"
)

func GetTree(apcl *api.APIClient, cfg *config.Config) (*NodeData, error) {
	rg := &NodeData{}
	if apcl.Token != "" {
		url, err := common.GenerateURL(apcl.URL, "tree", apcl.Https)
		if err != nil {
			return nil, err
		}
		respBody, err := api.MakeGetRequest(apcl, url, cfg)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(respBody, rg)
		if err != nil {
			return nil, err
		}
		return rg, nil
	} else {
		return nil, fmt.Errorf("токен не получен получение даных не возможно")
	}

}

func SavaTree(db *db.SQLDatabase, nodeData map[string]*NodeData) error {
	timeNow := time.Now().Unix() * 1000
	for obj, val := range nodeData {
		query := `INSERT INTO info.tree_node (external_id, id_parent, self_layer_id, parent_layer_id, rssi, hops, timestamp, object_name) VALUES ($1, $2, $3, $4, $5, $6, $8, $7)`
		for _, node := range val.Data {
			_, err := db.Exec(query,
				node.Self.SNA,
				node.Parent.SNA,
				node.Self.LayerID,
				node.Parent.LayerID,
				node.RSSI,
				node.Hops,
				obj,
				timeNow)
			if err != nil {
				return err
			}
		}
		// fmt.Println("Записали данные в БД")
		// fmt.Println(val.Data)
		// fmt.Println(obj)
		// fmt.Println("Записали данные в БД")

	}
	return nil
}

// TODO сформировать запрос для возможность указания 1 даты и по сейчас и 2 дат с 1 по 2 а также нужно определять объект
// если есть повторяющиеся данные то нужно убрать 1 из них
// если выбор = 0 увеличить выборку по времени определить ближайшую дату к текущей
func SelectNodeTree(db *db.SQLDatabase, obj string, tsFrom string, tsTo string) ([]NodeTreeDB, error) {
	query := `SELECT external_id, id_parent, self_layer_id, parent_layer_id, rssi, hops, timestamp, object_name 
	FROM info.tree_node 
	WHERE "timestamp" > ` + tsFrom + ` and "timestamp" < ` + tsTo + ` and object_name = '` + obj + `'`

	fmt.Println("Запрос к БД:", query)

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodeData []NodeTreeDB
	for rows.Next() {
		var data NodeTreeDB
		if err := rows.Scan(&data.ExternalID, &data.IDParrent, &data.SelfLayerID, &data.ParentLayerID, &data.RSSI, &data.Hops, &data.Timestamp, &data.ObjectName); err != nil {
			return nil, err
		}
		nodeData = append(nodeData, data)
	}
	return nodeData, nil
}

func TreeWork(apiClients []*api.APIClient, log *slog.Logger, db *db.SQLDatabase, cfg *config.Config, TreeNodesMap map[string]*NodeData) {
	// var err error
	log.Info("Начало работы с деревом узлов")
	for _, apiapiClients := range apiClients {
		cfgMany := &config.ApiConfig{}
		log.Info("Tree вызов функции GetTree")
		apiResponse, err := GetTree(apiapiClients, cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении данных для клиента ", err.Error()))
			continue
		} else {
			log.Info("Tree начало цикла для определения количества имён объектов")
			for _, val := range cfg.Api {
				if val.Name == apiapiClients.NameMine {
					if val.Many {
						cfgMany = &val
						break
					}
				}
			}
			if !cfgMany.Many {
				log.Info("Tree если нет множества имён объектов")
				TreeNodesMap[apiapiClients.NameMine] = apiResponse

			} else {
				log.Info("Tree если есть множество имён объектов")
				for _, cfgVal := range cfgMany.ManyName {
					apiRespLayer := &NodeData{}
					for _, val := range apiResponse.Data {
						if val.Self.LayerID == cfgVal.Id {
							node := Node{
								Self:   val.Self,
								Parent: val.Parent,
								RSSI:   val.RSSI,
								Hops:   val.Hops,
							}
							apiRespLayer.Data = append(apiRespLayer.Data, node)
						}
					}
					log.Info("Tree присвоение данных в массив TreeNodesMap")
					TreeNodesMap[cfgVal.Name] = apiRespLayer
				}

			}
			// TreeNodes = apiapiClients.NameMine
		}
	}
	log.Info("Сохранение дерева узлов в БД")
	err := SavaTree(db, TreeNodesMap)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при сохранении данных по дереву", err.Error()))
	} else {
		log.Info("Дерево успешно сохранено в БД")
	}
}
