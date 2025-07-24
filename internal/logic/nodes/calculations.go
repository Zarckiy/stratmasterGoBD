package nodes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logger"
	"sync"
	"time"
)

// DistributeNodes - распределение узлов
func (n *Nodes) DistributeNodes(nodes *ResponseNode, log *slog.Logger) {
	log.Info("Распределение узлов на С/А")
	date := time.Now().UnixMilli()
	var nc NodeC
	var na NodeA

	for _, node := range nodes.Data {
		switch node.Net_object_type {
		case "POINT_C":
			na.BatteryPercent = node.LastData.BatteryPercent
			nc.BatteryVoltage = node.LastData.BatteryVoltage
			nc.CC1110Version = node.LastData.CC1110Version
			nc.Heartbeat = node.LastData.Heartbeat
			nc.Id = node.Id
			nc.Layer_id = node.Layer_id
			nc.Layer_name = node.Layer_name
			nc.Name = node.Name
			nc.Net_object_dict_name = node.Net_object_dict_name
			nc.Net_object_type = node.Net_object_type
			nc.ParentRSSI = node.LastData.ParentRSSI
			nc.PICVersion = node.LastData.PICVersion
			nc.RootNodeAddress = node.LastData.RootNodeAddress
			nc.RoutingHopsCount = node.LastData.RoutingHopsCount
			nc.RoutingParent = node.LastData.RoutingParent
			nc.SourceNodeAddress = node.LastData.SourceNodeAddress
			nc.StrataSourceNodeAddress = node.Strata_source_node_address
			nc.Surface_underground = node.Surface_underground
			nc.TimingHopsCount = node.LastData.TimingHopsCount
			nc.TimingParent = node.LastData.TimingParent
			nc.Sector_name = node.Sector_name

			n.NodeC = append(n.NodeC, nc)

			if (int64(date) - node.LastData.Heartbeat) > 360000 {
				n.NotWorkingC = append(n.NotWorkingC, nc)
			}

			if node.LastData.BatteryVoltage <= 47 {

				n.NodeCBat = append(n.NodeCBat, nc)
			}
			if node.LastData.BatteryVoltage > 200 {
				n.NodeCBat25 = append(n.NodeCBat25, nc)
			}

			if node.LastData.ParentRSSI < -78 {
				n.RelocationC = append(n.RelocationC, nc)
			}
		case "POINT_A":
			na.BatteryPercent = node.LastData.BatteryPercent
			na.BatteryVoltage = node.LastData.BatteryVoltage
			na.CC1110Version = node.LastData.CC1110Version
			na.Heartbeat = node.LastData.Heartbeat
			na.Id = node.Id
			na.Layer_id = node.Layer_id
			na.Layer_name = node.Layer_name
			na.Name = node.Name
			na.Net_object_dict_name = node.Net_object_dict_name
			na.Net_object_type = node.Net_object_type
			na.ParentRSSI = node.LastData.ParentRSSI
			na.PICVersion = node.LastData.PICVersion
			na.RootNodeAddress = node.LastData.RootNodeAddress
			na.RoutingHopsCount = node.LastData.RoutingHopsCount
			na.RoutingParent = node.LastData.RoutingParent
			na.SourceNodeAddress = node.LastData.SourceNodeAddress
			na.StrataSourceNodeAddress = node.Strata_source_node_address
			na.Surface_underground = node.Surface_underground
			na.TimingHopsCount = node.LastData.TimingHopsCount
			na.TimingParent = node.LastData.TimingParent

			n.NodeA = append(n.NodeA, na)
			if (int64(date) - node.LastData.Heartbeat) > 360000 {
				n.NotWorkingA = append(n.NotWorkingA, na)
			}
		case "AGK_SENSOR":
			log.Info("AGK_Sensor")

		default:
			log.Error("Error", slog.String("Ошибка при распределении узлов Неизвестный тип узла", node.Net_object_type))
		}
	}
}

func (n *Nodes) NotWorkingNodesCFromA() {
	fmt.Printf("NodeAAA: %d, NodeC: %d\n", len(n.NodeA), len(n.NodeC))
	n.AforC = map[int]*AforNodes{}
	for _, val := range n.NodeA {
		if _, exists := n.AforC[val.SourceNodeAddress]; !exists {
			// slog.Info("Присваиваем n.AforC []*ChildNodes{}")
			n.AforC[val.SourceNodeAddress] = &AforNodes{}
			n.AforC[val.SourceNodeAddress].Name = val.Name
		}
		for _, valC := range n.NodeC {
			if val.SourceNodeAddress == valC.RootNodeAddress {

				child := ChildNodes{

					SourceNodeAddress: valC.SourceNodeAddress,
					Heartbeat:         valC.Heartbeat,
					ParentRSSI:        valC.ParentRSSI,
					RoutingParent:     valC.RoutingParent,
				}

				n.AforC[val.SourceNodeAddress].Child = append(n.AforC[val.SourceNodeAddress].Child, child)
			}
		}
	}
}

func GetDataNodes(apcl *api.APIClient, cfg *config.Config) (*ResponseNode, error) {
	resp := &ResponseNode{}
	var log = logger.GetLogger()

	log.Info("Отправка запроса на получение данных по узлам из GetDataNodes", slog.String("NameMine", apcl.NameMine))

	if apcl.Token != "" {

		url, err := common.GenerateURL(apcl.URL, "nodes", apcl.Https)
		if err != nil {
			return nil, err
		}
		respBody, err := api.MakeGetRequest(apcl, url, cfg)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(respBody, &resp)
		if err != nil {
			return nil, fmt.Errorf("ошибка при разборе JSON: %v, URL: %s", err, url)
		}

		log.Info("Получение данных по узлам завершено", slog.Int("Количество узлов", len(resp.Data)))
		return resp, nil
	} else {
		return nil, fmt.Errorf("токен не получен получение даных не возможно")
	}

}

// GetCNodesAdmin предназначена для получения данных из админки полного списка узлов С
// необходимо для дальнейшего использования в процессах проверки ЭП на разряд и для сохранения первого появления в системе
// также используется для внесения изменений в таблицу с первым появлением в качестве комментария с произошедшими изменениями
// принимает на вход структуру api.APIClient для использования в запросе
// возвращает структуру NodesAdmin и ошибку
func GetNodesAdminMP(apcl *api.APIClient, log *slog.Logger, cfg *config.Config) (*RespNodeAdmin, error) {
	resp := &RespNodeAdmin{}
	// var log = logger.GetLogger()
	log.Info("начало получения данных по узлам из админки")
	if apcl.Token != "" {
		log.Info("работаем с ", slog.String("Имя узла", apcl.NameMine))
		url, err := common.GenerateURL(apcl.URL, "nodesAdmin", apcl.Https)
		if err != nil {
			return nil, err
		}

		respBody, err := api.MakeGetRequest(apcl, url, cfg)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(respBody, &resp)
		if err != nil {
			return nil, err
		}

		return resp, nil
	} else {
		return nil, fmt.Errorf("токен не получен получение даных не возможно")
	}
}

// GetHistoryNode предназначена для получения истории узла С по его ID за временной промежуток
func GetHistoryOneNode(apcl []*api.APIClient, nodes []*NodesAdminDBBat, db *db.SQLDatabase, log *slog.Logger, cfg *config.Config) error {
	const maxWorkers = 10 // Больше 10 воргашор не ест
	var wg sync.WaitGroup
	errCh := make(chan error, len(nodes))
	tasks := make(chan *NodesAdminDBBat)

	timeNow := time.Now().Unix() * 1000

	worker := func() {
		defer wg.Done()
		for node := range tasks {
			var timeStart int64
			// // Проверка на валидность SourceNodeAddress
			// if node.SourceNodeAddress == 0 || node.SourceNodeAddress > 999999 || node.SourceNodeAddress < 1000 {
			// 	continue
			// }
			if timeNow-node.CalcDate.Int64 < 86400001 {
				continue // Если узел был обновлен менее суток назад, пропускаем его
			}
			// Проверка на валидность FirstDate
			if node.CalcDate.Int64 == 0 {
				timeStart = node.FirstDate.Int64
			} else {
				timeStart = node.CalcDate.Int64
			}
			//
			for _, apcl1 := range apcl {
				if apcl1.NameMine == node.MineName.String {
					url, err := common.GenerateURL(apcl1.URL, "oneNodeHistory", apcl1.Https,
						fmt.Sprintf("%d", node.SourceNodeAddress),
						fmt.Sprintf("%d", timeStart),
						fmt.Sprintf("%d", timeNow),
						"1", "1")
					if err != nil {
						log.Error("Ошибка при генерации URL GetHistoryOneNode", slog.String("error", err.Error()))
						errCh <- err
						continue
					}

					respBody, err := api.MakeGetRequest(apcl1, url, cfg)
					if err != nil {
						log.Error("Ошибка при выполнении запроса GetHistoryOneNode", slog.String("error", err.Error()))
						errCh <- err
						continue
					}
					log.Info(url)
					resp := &NodeHistoryResponse{}
					err = json.Unmarshal(respBody, &resp)
					if err != nil {
						log.Error("Ошибка при декодировании JSON-ответа GetHistoryOneNode", slog.String("error", err.Error()))
						errCh <- err
						continue
					}

					sheets := resp.Data.TotalRecords / 2000
					if sheets == 0 {
						continue
					}
					nodesTmp := NodesAdminDBBat{
						SourceNodeAddress: node.SourceNodeAddress,
						FirstDate:         node.FirstDate,
						CalcDate:          sql.NullInt64{Int64: timeStart, Valid: true},
						BatVolFirst:       node.BatVolFirst,
						NotWorkTime:       node.NotWorkTime,
						BatVolSecond:      node.BatVolSecond,
						SecondDate:        node.SecondDate,
					}
					nodesTmp.SourceNodeAddress = node.SourceNodeAddress
					nodesTmp.FirstDate.Int64 = node.FirstDate.Int64
					nodesTmp.CalcDate.Int64 = timeStart
					if node.BatVolFirst.Int64 != 0 {
						nodesTmp.BatVolFirst.Int64 = node.BatVolFirst.Int64
					}
					if node.NotWorkTime.Int64 != 0 {
						nodesTmp.NotWorkTime.Int64 = node.NotWorkTime.Int64
					}
					if node.BatVolSecond.Int64 != 0 {
						nodesTmp.BatVolSecond.Int64 = node.BatVolSecond.Int64
					}
					if node.SecondDate.Int64 != 0 {
						nodesTmp.SecondDate.Int64 = node.SecondDate.Int64
					}
					if node.SecondDate.Int64 == 0 {
						nodesTmp.SecondDate.Int64 = node.FirstDate.Int64
					}

					for i := sheets; i > 0; i-- {
						url, err := common.GenerateURL(apcl1.URL, "oneNodeHistory", apcl1.Https,
							fmt.Sprintf("%d", node.SourceNodeAddress),
							fmt.Sprintf("%d", timeStart),
							fmt.Sprintf("%d", timeNow),
							fmt.Sprintf("%d", i), "2000")
						if err != nil {
							log.Error("Ошибка при генерации URL для одного узла на 2000 строк GetHistoryOneNode", slog.String("error", err.Error()))
							errCh <- err
							continue
						}
						log.Info(url)
						respBody, err := api.MakeGetRequest(apcl1, url, cfg)
						if err != nil {
							errCh <- err
							continue
						}
						resp := &NodeHistoryResponse{}
						err = json.Unmarshal(respBody, &resp)
						if err != nil {
							log.Error("Ошибка при декодировании JSON-ответа GetHistoryOneNode", slog.String("error", err.Error()))
							errCh <- err
							continue
						}

						slices.Reverse(resp.Data.List)

						for key, nodeDL := range resp.Data.List {
							if nodesTmp.BatVolFirst.Int64 == 0 {
								nodesTmp.BatVolFirst.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
							}
							if node.BatVolFirst.Int64 == 0 {
								node.BatVolFirst.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
							}
							nodesTmp.CalcDate.Int64 = timeNow
							if int64(nodeDL.EventDateTS)-nodesTmp.SecondDate.Int64 > 600000 {
								nodesTmp.NotWorkTime.Int64 += int64(nodeDL.EventDateTS) - nodesTmp.SecondDate.Int64
							}
							nodesTmp.SecondDate.Int64 = int64(nodeDL.EventDateTS)
							if nodesTmp.BatVolSecond.Int64 == 0 {
								nodesTmp.BatVolSecond.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
							}
							if nodesTmp.BatVolSecond.Int64-int64(nodeDL.CommunicationNodeBatteryVoltage) < -10 && (nodeDL.CommunicationNodeBatteryVoltage > 63) {
								node.CalcDate.Int64 = timeNow
								node.BatVolSecond.Int64 = nodesTmp.BatVolSecond.Int64
								node.SecondDate.Int64 = int64(nodeDL.EventDateTS)
								node.NotWorkTime.Int64 = nodesTmp.NotWorkTime.Int64
								saveNodesBats(node, db, log)
								nodesTmp.BatVolFirst.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
								node.FirstDate.Int64 = nodeDL.EventDateTS
								node.BatVolFirst.Int64 = nodesTmp.BatVolFirst.Int64
								nodesTmp.NotWorkTime.Int64 = 0
							}
							nodesTmp.BatVolSecond.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
							if i == 1 && key+1 == len(resp.Data.List) {
								node.CalcDate.Int64 = timeNow
								node.BatVolSecond.Int64 = nodesTmp.BatVolSecond.Int64
								node.SecondDate.Int64 = int64(nodeDL.EventDateTS)
								node.NotWorkTime.Int64 = nodesTmp.NotWorkTime.Int64
								updateNodesBatsTmp(node, db, log)
							}
						}
					}

				}
			}
		}
	}

	log.Info("Отправка запроса на получение истории узла С для расчета ЭП")

	// Запуск воркеров
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go worker()
	}

	filteredNodes := filterConnectedValidNodes(nodes, cfg)
	// Отправка задач
	for _, node := range filteredNodes {
		tasks <- node
	}
	close(tasks)

	wg.Wait()
	close(errCh)

	// Вернуть первую ошибку, если была
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

// Фильтрация узлов по валидности и подключению
func filterConnectedValidNodes(nodes []*NodesAdminDBBat, cfg *config.Config) []*NodesAdminDBBat {
	var filtered []*NodesAdminDBBat
	for _, node := range nodes {
		if node.SourceNodeAddress == 0 || node.SourceNodeAddress > 999999 || node.SourceNodeAddress < 1000 {
			continue
		}
		for _, apiCfg := range cfg.Api {
			if apiCfg.Name == node.MineName.String && apiCfg.Connected {
				filtered = append(filtered, node)
				break
			}
		}
	}
	return filtered
}

// saveNodesBats предназначена для сохранения узла в БД info.nodes_bats
// принимает на вход структуру NodesAdminDBBat, базу данных и логгер
func saveNodesBats(node *NodesAdminDBBat, db *db.SQLDatabase, log *slog.Logger) {
	log.Info("Сохраняем узел в БД с данными по ЭП", slog.Int("ID = ", node.SourceNodeAddress))

	sql := `INSERT INTO info.nodes_bats (
	source_node_address,
	first_date,
	bat_valot_first,
	second_date,
	bat_valot_second,
	not_work_time,
	mine_name,
	calc_date,
	note)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9);`

	req, err := db.Query(sql,
		node.SourceNodeAddress,
		node.FirstDate.Int64,
		node.BatVolFirst.Int64,
		node.SecondDate.Int64,
		node.BatVolSecond.Int64,
		node.NotWorkTime.Int64,
		node.MineName.String,
		node.CalcDate.Int64,
		node.Note.String,
	)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при сохранении узла в БД info.nodes_bats", err.Error()))
	} else {
		log.Info("Узел сохранен в БД")
		req.Close()
	}

}

// updateNodesBatsTmp предназначена для обновления узла в БД info.nodes_bats_tmp
// принимает на вход структуру NodesAdminDBBat, базу данных и логгер
func updateNodesBatsTmp(node *NodesAdminDBBat, db *db.SQLDatabase, log *slog.Logger) {

	log.Info("Обновление узла в БД")
	sql := `UPDATE info.nodes_bats_tmp
	SET 
	first_date=$8,
	bat_valot_second=$2,
	second_date=$3,
	note=$4,
	calc_date=$5,
	bat_valot_first=$6,
	not_work_time=$7
	WHERE source_node_address=$1;`

	req, err := db.Exec(sql,
		node.SourceNodeAddress,
		node.BatVolSecond.Int64,
		node.SecondDate.Int64,
		node.Note.String,
		node.CalcDate.Int64,
		node.BatVolFirst.Int64,
		node.NotWorkTime.Int64,
		node.FirstDate.Int64,
	)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при обновлении узла в БД info.nodes_bats_tmp", err.Error()))
	} else {
		log.Info("Узел обновлен в БД info.nodes_bats_tmp")
		rowsAffected, err := req.RowsAffected()
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении количества затронутых строк в info.nodes_bats_tmp", err.Error()))
		} else {
			log.Info(fmt.Sprintf("Количество затронутых строк при обновлении данных в info.nodes_bats_tmp : %d", rowsAffected))
		}
	}
}

// получаем данные по узлам из БД info.nodes_bats_tmp
func GetNodeBats(db *db.SQLDatabase, log *slog.Logger) ([]NodeBatsForExel, error) {
	sql := `SELECT source_node_address, first_date, bat_valot_first, second_date, bat_valot_second, not_work_time, mine_name, calc_date, note
	FROM info.nodes_bats`
	rows, err := db.Query(sql)
	if err != nil {
		log.Error("Ошибка при получении данных по узлам из БД", "error", err)
		return nil, err
	}
	defer rows.Close()

	var nodeBats []NodeBatsForExel
	for rows.Next() {
		var data NodeBatsForExel
		if err := rows.Scan(&data.SourceNodeAddress, &data.FirstDataInt, &data.BatVolFirst, &data.SecondDateInt, &data.BatVolSecond, &data.NotWorkTime, &data.Object, &data.CalcDateInt, &data.Note); err != nil {
			log.Error("Ошибка при чтении данных по узлам из БД", "error", err)
			return nil, err
		}
		nodeBats = append(nodeBats, data)
	}
	return nodeBats, nil
}

func DivisionNodeBatsByObject(batData []NodeBatsForExel) map[string][]NodeBatsForExel {
	batDataMap := make(map[string][]NodeBatsForExel)
	for _, val := range batData {
		batDataMap[val.Object] = append(batDataMap[val.Object], val)
	}
	return batDataMap
}
