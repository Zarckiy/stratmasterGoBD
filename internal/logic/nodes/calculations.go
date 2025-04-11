package nodes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logger"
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
	n.AforC = make(map[int][]*ChildNodes)
	for _, val := range n.NodeA {
		if _, exists := n.AforC[val.SourceNodeAddress]; !exists {
			// slog.Info("Присваиваем n.AforC []*ChildNodes{}")
			n.AforC[val.SourceNodeAddress] = []*ChildNodes{}
		}
		for _, valC := range n.NodeC {
			if val.SourceNodeAddress == valC.RootNodeAddress {
				childNode := &ChildNodes{
					SourceNodeAddress: valC.SourceNodeAddress,
					Heartbeat:         valC.Heartbeat,
					ParentRSSI:        valC.ParentRSSI,
					RoutingParent:     valC.RoutingParent,
				}
				n.AforC[val.SourceNodeAddress] = append(n.AforC[val.SourceNodeAddress], childNode)
			}
		}
	}
}

func GetDataNodes(apcl *api.APIClient) (*ResponseNode, error) {
	resp := &ResponseNode{}
	var log = logger.GetLogger()

	log.Info("Отправка запроса на получение данных по узлам из GetDataNodes")

	if apcl.Token != "" {

		url, err := common.GenerateURL(apcl.URL, "nodes", apcl.Https)
		if err != nil {
			return nil, err
		}
		// log.Info(url)
		// req, err := http.NewRequest("GET", url, nil)
		// if err != nil {
		// 	return nil, err
		// }

		// req.Header.Set("Content-Type", "application/json")
		// req.Header.Set("Accept", "application/json")
		// req.Header.Add("Authorization", "Bearer "+apcl.Token)

		// client := &http.Client{
		// 	Transport: &http.Transport{
		// 		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		// 	},
		// }
		// response, err := client.Do(req)
		// if err != nil {
		// 	return nil, err
		// }
		// defer response.Body.Close()

		// // Проверка кода ответа
		// if response.StatusCode != http.StatusOK {
		// 	if response.StatusCode == http.StatusUnauthorized {
		// 		return nil, fmt.Errorf("не авторизован: %d", response.StatusCode)
		// 	}
		// 	return nil, fmt.Errorf("ответ не 200: %d", response.StatusCode)
		// }

		// // Читаем и декодируем JSON-ответ

		// respBody, err := io.ReadAll(response.Body)
		// if err != nil {
		// 	return nil, err
		// }
		//fmt.Println(string(respBody))

		respBody, err := api.MakeGetRequest(apcl, url)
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

// GetCNodesAdmin предназначена для получения данных из админки полного списка узлов С
// необходимо для дальнейшего использования в процессах проверки ЭП на разряд и для сохранения первого появления в системе
// также используется для внесения изменений в таблицу с первым появлением в качестве комментария с произошедшими изменениями
// принимает на вход структуру api.APIClient для использования в запросе
// возвращает структуру NodesAdmin и ошибку
func GetNodesAdminMP(apcl *api.APIClient) (*RespNodeAdmin, error) {
	resp := &RespNodeAdmin{}
	// var log = logger.GetLogger()
	// log.Info("начало получения данных по узлам из админки")
	if apcl.Token != "" {
		url, err := common.GenerateURL(apcl.URL, "nodesAdmin", apcl.Https)
		if err != nil {
			return nil, err
		}
		// 	log.Info(url)
		// 	req, err := http.NewRequest("GET", url, nil)
		// 	if err != nil {
		// 		return nil, err
		// 	}

		// 	req.Header.Set("Content-Type", "application/json")
		// 	req.Header.Set("Accept", "application/json")
		// 	req.Header.Add("Authorization", "Bearer "+apcl.Token)

		// 	client := &http.Client{
		// 		Transport: &http.Transport{
		// 			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		// 		},
		// 	}
		// 	response, err := client.Do(req)
		// 	if err != nil {
		// 		return nil, err
		// 	}
		// 	defer response.Body.Close()

		// 	// Проверка кода ответа
		// 	if response.StatusCode != http.StatusOK {
		// 		if response.StatusCode == http.StatusUnauthorized {
		// 			return nil, fmt.Errorf("не авторизован: %d", response.StatusCode)
		// 		}
		// 		return nil, fmt.Errorf("ответ не 200: %d", response.StatusCode)
		// 	}

		// 	// Читаем и декодируем JSON-ответ

		// 	respBody, err := io.ReadAll(response.Body)
		// 	if err != nil {
		// 		return nil, err
		// 	}
		//fmt.Println(string(respBody))

		respBody, err := api.MakeGetRequest(apcl, url)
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
func GetHistoryOneNode(apcl []*api.APIClient, nodes []*NodesAdminDBBat, db *db.SQLDatabase, log *slog.Logger) error {
	// op := "GetHistoryOneNode"
	resp := &NodeHistoryResponse{}
	// var oldToken string
	var url string
	var err error
	timeNow := time.Now().Unix() * 1000
	var timeStart int64
	var respBody []byte

	// var fl int
	log.Info("Отправка запроса на получение истории узла С")
	//
	// 	if apcl1.Token != "" {
	// 		log.Info("работаем с ", slog.String("", apcl1.NameMine))
	for _, node := range nodes {
		if node.SourceNodeAddress != 0 {
			if node.CalcDate.Int64 == 0 {
				timeStart = node.FirstDate.Int64
			} else {
				timeStart = node.CalcDate.Int64
			}
			for _, apcl1 := range apcl {
				if apcl1.NameMine == node.MineName.String {

					url, err = common.GenerateURL(apcl1.URL, "oneNodeHistory", apcl1.Https, fmt.Sprintf("%d", node.SourceNodeAddress), fmt.Sprintf("%d", timeStart), fmt.Sprintf("%d", timeNow), "1", "1")
					if err != nil {
						slog.Error("Ошибка при генерации URL")
						return err
					}
					log.Info(url)
					respBody, err = api.MakeGetRequest(apcl1, url)
					if err != nil {
						break
					}
					err = json.Unmarshal(respBody, &resp)
					if err != nil {
						slog.Error("Ошибка при декодировании JSON-ответа")
						return err
					}

					sheets := resp.Data.TotalRecords / 2000
					if sheets == 0 {
						break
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

						url, err = common.GenerateURL(apcl1.URL, "oneNodeHistory", apcl1.Https, fmt.Sprintf("%d", node.SourceNodeAddress), fmt.Sprintf("%d", timeStart), fmt.Sprintf("%d", timeNow), fmt.Sprintf("%d", i), "2000")
						if err != nil {
							slog.Error("Ошибка при генерации URL для одного узла на 2000 строк")
							return err
						}
						log.Info(url)

						respBody, err = api.MakeGetRequest(apcl1, url)
						if err != nil {
							return err
						}

						err = json.Unmarshal(respBody, &resp)
						if err != nil {
							slog.Error("Ошибка при декодировании JSON-ответа")
							return err
						}

						slices.Reverse(resp.Data.List)

						for key, nodeDL := range resp.Data.List {
							// fmt.Printf("key=%d", key)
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

							// if nodesTmp.SourceNodeAddress == 0 {
							// 	nodesTmp.SourceNodeAddress = node.SourceNodeAddress
							// }
							if nodesTmp.BatVolSecond.Int64-int64(nodeDL.CommunicationNodeBatteryVoltage) < -10 {
								node.CalcDate.Int64 = timeNow
								node.BatVolSecond.Int64 = nodesTmp.BatVolSecond.Int64
								node.SecondDate.Int64 = int64(nodeDL.EventDateTS)
								node.NotWorkTime.Int64 = nodesTmp.NotWorkTime.Int64
								saveNodesBats(node, db, log)
								nodesTmp.BatVolFirst.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
								node.FirstDate.Int64 = nodeDL.EventDateTS
								node.BatVolFirst.Int64 = nodesTmp.BatVolFirst.Int64
								nodesTmp.NotWorkTime.Int64 = 0
								// fl = 1
							}

							nodesTmp.BatVolSecond.Int64 = int64(nodeDL.CommunicationNodeBatteryVoltage)
							if i == 1 && key+1 == len(resp.Data.List) {
								node.CalcDate.Int64 = timeNow
								node.BatVolSecond.Int64 = nodesTmp.BatVolSecond.Int64
								node.SecondDate.Int64 = int64(nodeDL.EventDateTS)
								node.NotWorkTime.Int64 = nodesTmp.NotWorkTime.Int64
								// if fl == 1 {

								// }
								updateNodesBatsTmp(node, db, log)
								// fl = 0
							}
						}
					}
				}
			}
		}
		// }
		// return nil
		// } else {
		// 	return fmt.Errorf("токен не получен получение даных не возможно")
		// }
	}
	return nil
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
		log.Info("Узел обновлен в БД")
		rowsAffected, err := req.RowsAffected()
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении количества затронутых строк", err.Error()))
		} else {
			log.Info(fmt.Sprintf("Количество затронутых строк: %d", rowsAffected))
		}
	}
}

// updateNodesBats ПЕРЕПИСАТЬ!!!! как для staff предназначена для обновления узла в БД info.nodes_bats
// func reqestDataForNode(apcl *api.APIClient, url string, log *slog.Logger) (NodeHistoryResponse, error) {
// 	resp := NodeHistoryResponse{}
// 	var respBody []byte
// 	if apcl.Token != "" {
// 		req, err := http.NewRequest("GET", url, nil)
// 		if err != nil {
// 			slog.Error("Ошибка при создании запроса")
// 			return NodeHistoryResponse{}, err
// 		}
// 		// Добавление повторных попыток выполнения запроса
// 		// maxRetries := 3
// 		// for retries := 0; retries < maxRetries; retries++ {
// 		// log.Info("Попытка выполнения запроса", slog.Int("retries", retries))
// 		req.Header.Set("Content-Type", "application/json")
// 		req.Header.Set("Accept", "application/json")
// 		req.Header.Add("Authorization", "Bearer "+apcl.Token)

// 		client := &http.Client{
// 			// Timeout: 5 * time.Second,
// 			Transport: &http.Transport{
// 				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
// 			},
// 		}
// 		retriers := 5
// 		for i := 0; i <= retriers; i++ {
// 			responseNode, err := executeWithRetries(req, client, 3, log)
// 			if err != nil {
// 				return NodeHistoryResponse{}, fmt.Errorf("ошбка при response, err := client.Do(req)  %w ", err)
// 			}
// 			defer responseNode.Body.Close()

// 			// Проверка кода ответа
// 			if responseNode.StatusCode != http.StatusOK {
// 				if responseNode.StatusCode == http.StatusUnauthorized {
// 					return NodeHistoryResponse{}, fmt.Errorf("не авторизован: %d", responseNode.StatusCode)
// 				}
// 				return NodeHistoryResponse{}, fmt.Errorf("ответ не 200: %d", responseNode.StatusCode)
// 			}

// 			log.Info("Получен ответ от сервера", slog.Int("StatusCode", responseNode.StatusCode))

// 			// Читаем и декодируем JSON-ответ

// 			respBody, err = io.ReadAll(responseNode.Body)
// 			if err != nil {
// 				if retriers == i {
// 					return NodeHistoryResponse{}, fmt.Errorf("ошибка в respBody, err := io.ReadAll(response.Body) %w", err)
// 				} else {
// 					log.Info("выполняется responseNode.Body.Close()")
// 					responseNode.Body.Close()
// 					log.Warn("Ошибка чтения ответа, повторная попытка...", slog.String("Ошибка", err.Error()))
// 					time.Sleep(2 * time.Second) // Задержка перед повторной попыткой

// 				}
// 			} else {
// 				break
// 			}
// 		}

// 		//fmt.Println(string(respBody))
// 		err = json.Unmarshal(respBody, &resp)
// 		if err != nil {
// 			slog.Error("Ошибка при декодировании JSON-ответа")
// 			return NodeHistoryResponse{}, err
// 		}
// 		return resp, nil
// 	} else {
// 		return NodeHistoryResponse{}, fmt.Errorf("токен не получен получение даных не возможно")
// 	}

// }

// func executeWithRetries(req *http.Request, client *http.Client, maxRetries int, log *slog.Logger) (*http.Response, error) {
// 	var resp *http.Response
// 	var err error

// 	for retries := 0; retries < maxRetries; retries++ {
// 		resp, err = client.Do(req)
// 		if err == nil {
// 			return resp, nil
// 		}

// 		log.Warn("Ошибка соединения, повторная попытка...", slog.String("Ошибка", err.Error()))
// 		time.Sleep(2 * time.Second) // Задержка перед повторной попыткой
// 	}

// 	return nil, fmt.Errorf("превышено количество попыток: %w", err)
// }
