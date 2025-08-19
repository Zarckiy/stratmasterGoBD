package nodes

import (
	"fmt"
	"log/slog"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"time"
)

// var nodesAdmin = make(map[string]*RespNodeAdmin) //карта для хранения данных по узлам из админки MP
// var nodesAdminMy []*NodesAdminDBBat              //карта для узлов из БД мониторинга
var cashProcess = make(map[int]bool)

// функция для проверки раъзряда ЭП на узлах с использованием mutex
func CheckBattery(apiClients []*api.APIClient, log *slog.Logger, database *db.SQLDatabase, cfg *config.Config, nodesAdmin map[string]*RespNodeAdmin) {
	var err error

	// mu.Lock()
	// if isRunning {
	// 	fmt.Println("Функция checkBattery уже выполняется, повторный запуск невозможен.")
	// 	mu.Unlock()
	// 	return
	// }
	// isRunning = true
	// mu.Unlock()
	getAllNodesAdmin(apiClients, log, cfg, nodesAdmin)

	nodesAdminMy := GetNodesBDBatTmp(database, log)

	addNodesToBD(nodesAdminMy, nodesAdmin, database, log)
	// nodesAdminMy = nil

	maxRetries := 9

	for retries := 0; retries < maxRetries; retries++ {
		log.Info("Попытка получения истории узлов (checkBattery): ", slog.Int("Попытка ", retries+1))
		if retries > 0 {
			log.Info("Повторная попытка получения истории узлов (checkBattery)")
			for _, node := range nodesAdminMy {
				log.Info("SoursNodeAdres для nodesAdminMy ", slog.Int(" ", node.SourceNodeAddress))
			}
		}
		err = GetHistoryOneNode(apiClients, &nodesAdminMy, database, log, cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при работах с историей узла", err.Error()))
			time.Sleep(5 * time.Second) // Задержка перед повторной попыткой
			continue
		}
		// retries = 0
		break // Выход из цикла, если ошибок нет
	}

	if err != nil {
		log.Error("Error", slog.String("Не удалось обработать историю узла после нескольких попыток", err.Error()))
	} else {
		log.Info("История узлов успешно обработана (checkBattery)")
		cashProcess = make(map[int]bool) // очищаем кэш после успешной обработки
	}
}

// getAllNodesAdmin предназначена для получения данных по узлам из МаинПаса
func getAllNodesAdmin(apiClients []*api.APIClient, log *slog.Logger, cfg *config.Config, nodesAdmin map[string]*RespNodeAdmin) {

	for _, apiClient := range apiClients {
		resp, err := GetNodesAdminMP(apiClient, log, cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении данных для клиента ", err.Error()))
		} else {
			resp.Name = apiClient.NameMine
			nodesAdmin[apiClient.NameMine] = resp
			fmt.Println("nodesAdmin: ", nodesAdmin)
		}
	}
}

// addNodesToBD предназначена для добавления узлов во временную таблицу для расчета разрядки ЭП info.nodes_bats_tmp
// TODO проверить на выполнение кода else
// TODO переписать на на использование единого запроса для добавления узлов
func addNodesToBD(nodesDB []*NodesAdminDBBat, nodesApi map[string]*RespNodeAdmin, db *db.SQLDatabase, log *slog.Logger) {
	log.Info("Старт добавления узлов в БД  info.nodes_bats_tmp")
	defer log.Info("Завершение добавления узлов в БД  info.nodes_bats_tmp")
	layout := time.RFC3339
	//var nodes NodesAdminDBBat
	//сравниваем список узлов из админки МП и таблицы с узлами БД
	//если узел есть в БД то удаляем его из списка узлов в БД
	for _, nodeAPI := range nodesApi {
		for _, nodeData := range nodeAPI.Data {
			if len(nodeData.NetworkObjectState) > 0 {
				if nodeData.NetworkObjectState[0].ObjectType == "POINT_C" {
					//log.Info(fmt.Sprintf("SourceNodeAddress: %d", nodeData.SourceNodeAddress))
					if nodeData.SourceNodeAddress > 999999 || nodeData.SourceNodeAddress < 5000 {
						continue
					}
					if nodesDB != nil {
						nodeExist := false
						for _, nodeDB := range nodesDB {
							if nodeDB.SourceNodeAddress == nodeData.SourceNodeAddress {
								nodeExist = true
								break
							}
						}
						if !nodeExist {
							// log.Info("добавляем узел в переменную nodes")
							// Преобразование строки даты и времени в формат Unix
							firstDate, err := time.Parse(layout, nodeData.CreatedDate)
							if err != nil {
								log.Error("Error", slog.String("Ошибка при парсинге даты", err.Error()))
								continue
							}

							insertNodeAdminSQL := `INSERT INTO info.nodes_bats_tmp (
													source_node_address,
													first_date,
													mine_name) 
													VALUES ($1,$2,$3)
													`

							sql, err := db.Query(insertNodeAdminSQL,
								nodeData.SourceNodeAddress,
								firstDate.Unix()*1000,
								nodeAPI.Name,
							)
							if err != nil {
								log.Error("Error", slog.String("Ошибка при сохранении узла в БД node.NodeCBat25", err.Error()))
							} else {
								// log.Info("Узел сохранен в БД")
								sql.Close()
							}
						}

					} else {
						// log.Info("добавляем узел в БД")

						// Преобразование строки даты и времени в формат Unix
						firstDate, err := time.Parse(layout, nodeData.CreatedDate)
						if err != nil {
							log.Error("Error", slog.String("Ошибка при парсинге даты", err.Error()))
							continue
						}

						insertNodeAdminSQL := `INSERT INTO info.nodes_bats_tmp (
							source_node_address,
							first_date,
							mine_name)
								 VALUES ($1,$2,$3)
							`

						sql, err := db.Query(insertNodeAdminSQL,
							nodeData.SourceNodeAddress,
							firstDate.Unix()*1000,
							nodeAPI.Name,
						)
						if err != nil {
							log.Error("Error", slog.String("Ошибка при сохранении узла в БД node.NodeCBat25", err.Error()))
						} else {
							// log.Info("Узел сохранен в БД")
							sql.Close()
						}
					}
				}
			}
		}
	}
}

// GetNodesBDBatTmp предназначена для получения данных по узлам из БД из таблицы со временными данными по ЭП
func GetNodesBDBatTmp(db *db.SQLDatabase, log *slog.Logger) (nodesAdminMy []*NodesAdminDBBat) {

	nodesAdminMy = []*NodesAdminDBBat{} //создаем пустой массив для хранения данных по узлам

	log.Info("Получение данных по узлам из базы данных")
	sql := `SELECT 
	source_node_address,
	first_date,
	bat_valot_first,
	second_date,
	bat_valot_second,
	not_work_time,
	mine_name,
	calc_date,
	note
	FROM info.nodes_bats_tmp`
	rows, err := db.Query(sql)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при получении данных из БД", err.Error()))
		return
	}
	defer rows.Close()

	for rows.Next() {
		var nodeAdmin NodesAdminDBBat
		err := rows.Scan(&nodeAdmin.SourceNodeAddress,
			&nodeAdmin.FirstDate,
			&nodeAdmin.BatVolFirst,
			&nodeAdmin.SecondDate,
			&nodeAdmin.BatVolSecond,
			&nodeAdmin.NotWorkTime,
			&nodeAdmin.MineName,
			&nodeAdmin.CalcDate,
			&nodeAdmin.Note,
		)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при сканировании строки", err.Error()))
			continue
		}
		nodesAdminMy = append(nodesAdminMy, &nodeAdmin)
	}

	if err = rows.Err(); err != nil {
		log.Error("Error", slog.String("Ошибка при обработке строк", err.Error()))
	}

	return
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
