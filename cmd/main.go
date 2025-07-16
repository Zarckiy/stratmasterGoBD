package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/handlers"
	"stratmastergodb/internal/logger"
	"stratmastergodb/internal/logic/gas"
	"stratmastergodb/internal/logic/nodes"
	"stratmastergodb/internal/logic/reports"
	"stratmastergodb/internal/logic/staff"
	"stratmastergodb/internal/logic/tree"
	"strconv"
	"sync"
	"time"
)

var (
	mu        sync.Mutex
	isRunning bool
)

var apiClients []*api.APIClient
var apiNodeResponses = make(map[string]*nodes.ResponseNode)
var apiStaffResponses = make(map[string]*staff.RespStaff)
var noda = make(map[string]*nodes.Nodes)

var nodesAdmin = make(map[string]*nodes.RespNodeAdmin) //карта для хранения данных по узлам из админки MP
var nodesAdminMy []*nodes.NodesAdminDBBat              //карта для узлов из БД мониторинга
// var lampForNode *staff.StaffForDB
// var lampForNodeMAP = make(map[int]map[int]*staff.ListItem)
var GasMap = make(map[string]*gas.ResponseGasData) // карта содержит данные по всем газоанализаторам в стринге указывается имя шахты
var GasDataBD []gas.GasDataBD
var TreeNodesMap = make(map[string]*tree.NodeData) //карта для хранения данных по узлам из админки MP
func main() {

	//инициализация конфига
	cfg, err := config.NewConfig("config/config.yaml")
	if err != nil {
		panic(err)
	}

	//инициализация логгера
	err = logger.Init(cfg.App.LogLevel, cfg.App.LogFormat, cfg.App.LogFile)
	if err != nil {
		panic(err)
	}
	log := logger.GetLogger()
	log.Info("Запуск приложения")
	fmt.Println("timenow:\n", time.Now())
	err = common.GenerateNameForGas(cfg)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при переименовании газа", err.Error()))
		panic(err)
	}
	//инициализация клиентов из конфига
	for _, client := range cfg.Api {
		apiClient := api.NewAPIClient(client.Name, client.Adress, client.User, client.Password, client.Https)
		apiClients = append(apiClients, apiClient)
	}
	//инициализация БД
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", cfg.DataBase.Host, cfg.DataBase.Port, cfg.DataBase.User, cfg.DataBase.Password, cfg.DataBase.DbName)
	database, err := db.NewSQLDatabase(cfg.DataBase.Driver, dsn)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при подключении к БД ", err.Error()))
	}
	//defer database.Close()
	go startAPP(database, log, cfg)

	// // Проверка подключения к базе данных
	// err = database.Ping()
	// if err != nil {
	//     log.Error("Error", slog.String("Ошибка при проверке подключения к БД ", err.Error()))
	//     return
	// }
	// log.Info("Успешное подключение к базе данных")

	// Создаем тикер, который будет срабатывать каждые n минут в зависимости от конфига поля app.timeout
	ticker := time.NewTicker(time.Duration(cfg.App.TimeOut) * time.Minute)
	defer ticker.Stop()

	tickerToken := time.NewTicker(time.Duration(cfg.App.TimeOutToken) * time.Minute)
	defer tickerToken.Stop()

	tickerBat := time.NewTicker(time.Duration(cfg.App.TimeOutBat) * time.Minute)
	defer tickerBat.Stop()

	//го рутина для получения данных необходимых для расчета замены ЭП и сохранения в БД
	go func() {
		for range tickerBat.C {
			mu.Lock()
			if isRunning {
				log.Info("Функция checkBattery уже выполняется, повторный запуск невозможен.")
				mu.Unlock()
				continue
			}
			isRunning = true
			mu.Unlock()
			checkBattery(log, database, cfg)
			mu.Lock()
			isRunning = false
			mu.Unlock()
		}

	}()
	// Запускаем горутину для получения токенов
	go func() {
		for range tickerToken.C {
			getAllTokens(apiClients, log, cfg)
		}
	}()
	// Запускаем горутину для выполнения функций по таймеру
	// получение данных по узлам, газам, персоналу и сохранение в БД
	go func() {
		for range ticker.C {

			getAllNodes(apiClients, log, cfg)
			getAllStaff(apiClients, log, cfg)
			go saveStaff(database, log)
			go saveNodes(database, log)
			gasWork(apiClients, log, cfg, database)
			treeWork(apiClients, log, database, cfg)
			// for _, val := range noda {
			// 	// fmt.Println("key noda = ", key)
			// 	val.NotWorkingNodesCFromA()
			// }

			// for key, node := range noda {
			// 	fmt.Printf("noda[%s].nodeC: %d\n", key, len(node.NodeC))
			// 	fmt.Printf("noda[%s].nodeA: %d\n", key, len(node.NodeA))
			// 	fmt.Printf("noda[%s].nodeNWC: %d\n", key, len(node.NotWorkingC))
			// 	fmt.Printf("noda[%s].nodeNWA: %d\n", key, len(node.NotWorkingA))
			// 	fmt.Printf("noda[%s].CforA: %d\n", key, len(node.AforC))
			// 	fmt.Printf("noda[%s].ЭП: %d\n", key, len(node.NodeCBat))
			// 	fmt.Printf("noda[%s].ЭП255: %d\n", key, len(node.NodeCBat25))
			// 	//fmt.Println(node.NodeCBat)
			// 	fmt.Println(node.NodeCBat25)
			// }
		}
	}()

	// Регистрация маршрутов
	http.HandleFunc("/api/v1/lampForNode", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.CalculationHandler(apiClients, log, cfg, w, r) // Передаем первый API клиент и логгер
	}))
	http.HandleFunc("/api/v1/gas", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.CalculationGasNowHandler(GasDataBD, log, w, r) // Передаем первый API клиент и логгер
	}))
	http.HandleFunc("/api/v1/gas/excel", withCORS(func(w http.ResponseWriter, r *http.Request) {
		reports.GenerateReportsGas(cfg, log, database)
		handlers.RespGasDataToExcelHandler(cfg, log, w, r)
	}))
	http.HandleFunc("/api/v1/node/tree", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.RespNodeTreeHandler(database, log, cfg, w, r)
	}))
	http.HandleFunc("/api/v1/node", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.RespNodeNowHandler(noda, w, r)
	}))
	http.HandleFunc("/api/v1/staff", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.RespStaffNowVarHandler(apiStaffResponses, log, w, r)
	}))
	http.HandleFunc("/api/v1/startcalcbat", withCORS(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if isRunning {
			mu.Unlock()
			response := map[string]interface{}{
				"status":  "error",
				"message": "Функция уже выполняется, повторный запуск невозможен.",
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict) // HTTP 409 Conflict
			json.NewEncoder(w).Encode(response)
			return
		}
		isRunning = true
		mu.Unlock()

		go func() {
			defer func() {
				mu.Lock()
				isRunning = false
				mu.Unlock()
			}()
			checkBattery(log, database, cfg)
		}()

		response := map[string]interface{}{
			"status":  "success",
			"message": "Функция checkBattery успешно запущена.",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK) // HTTP 200 OK
		json.NewEncoder(w).Encode(response)
	}))
	http.HandleFunc("/api/v1/report/nodes", withCORS(func(w http.ResponseWriter, r *http.Request) {
		reports.GenerateReportsNodes(cfg, noda, apiStaffResponses, database, log)
		handlers.RespNodeReportsExcelHandler(w, r)
	}))
	http.HandleFunc("/api/v1/report/lampofnode", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.RespLampOfNodeExcelHandler(w, r)
	}))
	http.HandleFunc("/api/v1/report/bats", withCORS(func(w http.ResponseWriter, r *http.Request) {
		reports.GenerateReportsBat(cfg, database, log)
		handlers.RespBatsExelHandler(w, r)
	}))
	http.HandleFunc("/api/v1/bats/runung", withCORS(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		running := isRunning
		mu.Unlock()

		response := map[string]bool{
			"isRunning": running,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	http.HandleFunc("/api/v1/config", withCORS(func(w http.ResponseWriter, r *http.Request) {
		handlers.RespConfigHandler(cfg, w, r)

	}))

	// Запуск HTTP-сервера
	port := cfg.App.Port
	Adrr := cfg.App.MyIP
	log.Info("Сервер запущен на порту " + strconv.Itoa(port))
	if err := http.ListenAndServe(Adrr+":"+strconv.Itoa(port), nil); err != nil {
		log.Error("Error", slog.String("Ошибка при запуске HTTP-сервера", err.Error()))
	}
	// Блокируем основной поток, чтобы программа не завершилась
	select {}
}

// TODO: Переписать функцию executeTasks для получения данных по API
func getAllTokens(apiClients []*api.APIClient, log *slog.Logger, cfg *config.Config) {
	for _, client := range apiClients {
		err := client.GetToken(cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении токена для клиента ", client.NameMine))
			log.Error("Error", slog.String("Ошибка при получении токена для клиента ", err.Error()))
		}
	}

	fmt.Println("time.Now():\n", time.Now())
}

func getAllNodes(apiClients []*api.APIClient, log *slog.Logger, cfg *config.Config) {

	for _, apiClient := range apiClients {

		cfgMany := &config.ApiConfig{}

		var i int = 0
		apiResponse, err := nodes.GetDataNodes(apiClient, cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении данных для клиента из getAllNodes ", err.Error()), "имя объекта ", apiClient.NameMine)
		} else {
			for _, val := range cfg.Api {
				if val.Name == apiClient.NameMine {
					if val.Many {
						cfgMany = &val
						break
					}
				}
				i++
			}
			if !cfgMany.Many {
				apiResponse.Name = apiClient.NameMine
				apiNodeResponses[apiResponse.Name] = apiResponse
			} else {
				for _, cfgVal := range cfgMany.ManyName {
					apiResponsLayer := &nodes.ResponseNode{}
					for _, val := range apiResponse.Data {
						if val.Layer_id == cfgVal.Id {
							apiResponsLayer.Data = append(apiResponsLayer.Data, val)
						}
					}
					apiResponsLayer.Name = cfgVal.Name
					apiNodeResponses[apiResponsLayer.Name] = apiResponsLayer
				}
			}
		}
	}

	for i, apiResponse := range apiNodeResponses {
		noda[i] = &nodes.Nodes{}
		noda[i].DistributeNodes(apiResponse, log)
		noda[i].NotWorkingNodesCFromA()
	}
}

func getAllStaff(apiClients []*api.APIClient, log *slog.Logger, cfg *config.Config) {
	var wg sync.WaitGroup
	var mu sync.Mutex // Для безопасной записи в apiStaffResponses

	for _, apiClient := range apiClients {
		wg.Add(1)
		go func(client *api.APIClient) {
			defer wg.Done()
			cfgMany := &config.ApiConfig{}
			apiResponse, err := staff.GetDataStaff(client, cfg)
			if err != nil {
				log.Error("Error", slog.String("Ошибка при получении данных по персоналу для клиента ", err.Error()))
				return
			}
			for _, val := range cfg.Api {
				if val.Name == client.NameMine {
					if val.Many {
						cfgMany = &val
						break
					}
				}
			}
			mu.Lock()
			if !cfgMany.Many {
				apiResponse.Name = client.NameMine
				apiStaffResponses[apiResponse.Name] = apiResponse
			} else {
				for _, cfgVal := range cfgMany.ManyName {
					apiRespLayer := &staff.RespStaff{}
					for _, val := range apiResponse.Data {
						if val.LayerID == cfgVal.Id {
							apiRespLayer.Data = append(apiRespLayer.Data, val)
						}
					}
					apiRespLayer.Name = cfgVal.Name
					apiStaffResponses[apiRespLayer.Name] = apiRespLayer
				}
			}
			mu.Unlock()
		}(apiClient)
	}
	wg.Wait()
}
func saveNodes(db *db.SQLDatabase, log *slog.Logger) {
	log.Info("Сохранение узлов в БД ")
	insertNodeNWCSQL := `
    INSERT INTO info.nodes_c_nw_tmp (source_node_address, battery_voltage, battery_percent, 
	root_node_address, routing_hops_count, timing_hops_count, routing_parent, timing_parent, 
	parent_rssi, heartbeat, cc1110_version, pic_version, strata_source_node_address, 
	name, net_object_dict_name, layer_id, layer_name, net_object_type, 	sector_name, 
	surface_underground, mine_name)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
    `

	insertNodeNWASQL := `
    INSERT INTO info.nodes_a_nw_tmp (source_node_address, battery_voltage, battery_percent, 
	root_node_address, routing_hops_count, timing_hops_count, routing_parent, timing_parent, 
	parent_rssi, heartbeat, cc1110_version, pic_version, strata_source_node_address, 
	name, net_object_dict_name, layer_id, layer_name, net_object_type, 	sector_name, 
	surface_underground, mine_name)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
    `

	insertNodeBatSQL := `
    INSERT INTO info.nodes_bat_tmp (source_node_address, battery_voltage, battery_percent, 
	root_node_address, routing_hops_count, timing_hops_count, routing_parent, timing_parent, 
	parent_rssi, heartbeat, cc1110_version, pic_version, strata_source_node_address, 
	name, net_object_dict_name, layer_id, layer_name, net_object_type, 	sector_name, 
	surface_underground, mine_name)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
    `

	insertNodeBat255SQL := `
    INSERT INTO info.nodes_bat255_tmp (source_node_address, battery_voltage, battery_percent, 
	root_node_address, routing_hops_count, timing_hops_count, routing_parent, timing_parent, 
	parent_rssi, heartbeat, cc1110_version, pic_version, strata_source_node_address, 
	name, net_object_dict_name, layer_id, layer_name, net_object_type, 	sector_name, 
	surface_underground, mine_name)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
    `

	insertNodeASQL := `
   	INSERT INTO info.nodes_a_tmp (source_node_address, battery_voltage, battery_percent, 
	root_node_address, routing_hops_count, timing_hops_count, routing_parent, timing_parent, 
	parent_rssi, heartbeat, cc1110_version, pic_version, strata_source_node_address, 
	name, net_object_dict_name, layer_id, layer_name, net_object_type, 	sector_name, 
	surface_underground, mine_name)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
    `

	//очистка временных таблиц для узлов
	arrayTablesForTrunc := []string{"info.nodes_c_nw_tmp", "info.nodes_a_nw_tmp",
		"info.nodes_bat_tmp", "info.nodes_bat255_tmp", "info.nodes_a_tmp"}
	for _, val := range arrayTablesForTrunc {
		truncTable := fmt.Sprintf("TRUNCATE TABLE %s restart identity", val)
		_, err := db.Exec(truncTable)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при очистке таблицы узлов", err.Error()))
		} else {
			log.Info("Таблица узлов очищена " + val)
		}
	}

	for name, node := range noda {
		for _, node := range node.NotWorkingC {
			sql, err := db.Query(insertNodeNWCSQL, node.SourceNodeAddress, node.BatteryVoltage,
				node.BatteryPercent, node.RootNodeAddress, node.RoutingHopsCount,
				node.TimingHopsCount, node.RoutingParent, node.TimingParent,
				node.ParentRSSI, node.Heartbeat, node.CC1110Version,
				node.PICVersion, node.StrataSourceNodeAddress, node.Name,
				node.Net_object_dict_name, node.Layer_id, node.Layer_name, node.Net_object_type, node.Sector_name,
				node.Surface_underground, name)

			if err != nil {
				log.Error("Error", slog.String("Ошибка при сохранении узла в БД node.NotWorkingC", err.Error()))
			} else {
				// log.Info("Узел сохранен в БД таблица info.nodes_c_nw_tmp: " + strconv.Itoa(node.SourceNodeAddress))
				sql.Close()
			}

		}
		for _, node := range node.NotWorkingA {
			sql, err := db.Query(insertNodeNWASQL, node.SourceNodeAddress, node.BatteryVoltage,
				node.BatteryPercent, node.RootNodeAddress, node.RoutingHopsCount,
				node.TimingHopsCount, node.RoutingParent, node.TimingParent,
				node.ParentRSSI, node.Heartbeat, node.CC1110Version,
				node.PICVersion, node.StrataSourceNodeAddress, node.Name,
				node.Net_object_dict_name, node.Layer_id, node.Layer_name, node.Net_object_type, node.Sector_name,
				node.Surface_underground, name)

			if err != nil {
				log.Error("Error", slog.String("Ошибка при сохранении узла в БД node.NotWorkingA", err.Error()))
			} else {
				// log.Info("Узел сохранен в БД info.nodes_a_nw_tmp " + strconv.Itoa(node.SourceNodeAddress))
				sql.Close()
			}
		}
		for _, node := range node.NodeCBat {
			sql, err := db.Query(insertNodeBatSQL, node.SourceNodeAddress, node.BatteryVoltage,
				node.BatteryPercent, node.RootNodeAddress, node.RoutingHopsCount,
				node.TimingHopsCount, node.RoutingParent, node.TimingParent,
				node.ParentRSSI, node.Heartbeat, node.CC1110Version,
				node.PICVersion, node.StrataSourceNodeAddress, node.Name,
				node.Net_object_dict_name, node.Layer_id, node.Layer_name, node.Net_object_type, node.Sector_name,
				node.Surface_underground, name)

			if err != nil {
				log.Error("Error", slog.String("Ошибка при сохранении узла в БД node.NodeCBat", err.Error()))
			} else {
				// log.Info("Узел сохранен в БД info.nodes_bat_tmp: " + strconv.Itoa(node.SourceNodeAddress))
				sql.Close()
			}
		}
		for _, node := range node.NodeCBat25 {
			sql, err := db.Query(insertNodeBat255SQL, node.SourceNodeAddress, node.BatteryVoltage,
				node.BatteryPercent, node.RootNodeAddress, node.RoutingHopsCount,
				node.TimingHopsCount, node.RoutingParent, node.TimingParent,
				node.ParentRSSI, node.Heartbeat, node.CC1110Version,
				node.PICVersion, node.StrataSourceNodeAddress, node.Name,
				node.Net_object_dict_name, node.Layer_id, node.Layer_name, node.Net_object_type, node.Sector_name,
				node.Surface_underground, name)

			if err != nil {
				log.Error("Error", slog.String("Ошибка при сохранении узла в БД node.NodeCBat25", err.Error()))
			} else {
				// log.Info("Узел сохранен в БД info.nodes_bat255_tmp: " + strconv.Itoa(node.SourceNodeAddress))
				sql.Close()
			}
		}
		for _, node := range node.NodeA {
			sql, err := db.Query(insertNodeASQL, node.SourceNodeAddress, node.BatteryVoltage,
				node.BatteryPercent, node.RootNodeAddress, node.RoutingHopsCount,
				node.TimingHopsCount, node.RoutingParent, node.TimingParent,
				node.ParentRSSI, node.Heartbeat, node.CC1110Version,
				node.PICVersion, node.StrataSourceNodeAddress, node.Name,
				node.Net_object_dict_name, node.Layer_id, node.Layer_name, node.Net_object_type, node.Sector_name,
				node.Surface_underground, name)

			if err != nil {
				log.Error("Error", slog.String("Ошибка при сохранении узла в БД info.nodes_a_tmp", err.Error()))
			} else {
				// log.Info("Узел сохранен в БД info.nodes_a_tmp: " + strconv.Itoa(node.SourceNodeAddress))
				sql.Close()
			}
		}
	}

	// sql.Close()
	// for name, apiResponse := range apiNodeResponses {
	// 	for _, node := range apiResponse.Data {
	// 		// var id int
	// 		sql, err := db.Query(insertNodeSQL, node.Source_node_address, node.LastData.BatteryVoltage,
	// 			node.LastData.BatteryPercent, node.LastData.RootNodeAddress, node.LastData.RoutingHopsCount,
	// 			node.LastData.TimingHopsCount, node.LastData.RoutingParent, node.LastData.TimingParent,
	// 			node.LastData.ParentRSSI, node.LastData.Heartbeat, node.LastData.CC1110Version,
	// 			node.LastData.PICVersion, node.Strata_source_node_address, node.Name,
	// 			node.Net_object_dict_name, node.Layer_id, node.Layer_name, node.Net_object_type, node.Sector_name,
	// 			node.Surface_underground, name)
	// 		if err != nil {
	// 			log.Error("Error", slog.String("Ошибка при сохранении узла в БД", err.Error()))
	// 		} else {
	// 			// sql.Scan()
	// 			log.Info("Узел сохранен в БД")
	// 			// fmt.Println(sql)
	// 		}
	// 		sql.Close()
	// 	}
	// }
}

func saveStaff(db *db.SQLDatabase, log *slog.Logger) {

	// insertStaffSQL := `
	// 	INSERT INTO info.all_nodes_c_first_time (source_node_address,net_object_type,mine_name,createddate,note)
	// 	VALUES ($1,$2,$3,$4,$5)
	// `

	// INSERT INTO info.staff_not_location (tabel,"name","timestamp",strong_node,string_node_name,horizont,"object")
	// VALUES (11,'vv',111,2133442,'bbb','bbb','vol')
	dateNow := time.Now().UnixMilli()

	sql := `INSERT INTO info.staff_not_location (tabel,"name","timestamp",strong_node,strong_node_name,horizont,"object", external_id, loc)
	 		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`

	arrayTablesForTrunc := []string{"info.staff_not_location"}
	for _, val := range arrayTablesForTrunc {
		truncTable := fmt.Sprintf("TRUNCATE TABLE %s restart identity", val)
		_, err := db.Exec(truncTable)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при очистке таблицы персонала", err.Error()))
		} else {
			log.Info("Таблица персонала очищена" + val)
		}
	}

	for name, staff := range apiStaffResponses {
		// log.Info("name: ", slog.String("name", name))
		// staff.NotLocation(staff)

		for _, val := range staff.Data {
			if ((dateNow - val.Timestamp) > 900000) && val.Timestamp != 0 {
				// fmt.Println("Staff ID: ", val.SourceNodeAddress, " - not location")
				sql, err := db.Query(sql, val.TabelNumber, val.FirstName+" "+val.LastName, val.Timestamp, val.LoudestNode, val.LoudestNodeName, val.LayerName, name, val.SourceNodeAddress, val.Sector)

				if err != nil {
					log.Error("Error", slog.String("id:", strconv.Itoa(val.SourceNodeAddress)), slog.String("Ошибка при сохранении фонаря в БД node.staff_not_location", err.Error()))
				} else {
					// log.Info("Фонарь сохранен в БД")
					sql.Close()
				}

			}
		}
	}
}

// getAllNodesAdmin предназначена для получения данных по узлам из МаинПаса
func getAllNodesAdmin(apiClient []*api.APIClient, log *slog.Logger, cfg *config.Config) {
	for _, apiClient := range apiClient {
		resp, err := nodes.GetNodesAdminMP(apiClient, log, cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении данных для клиента ", err.Error()))
		} else {
			resp.Name = apiClient.NameMine
			nodesAdmin[apiClient.NameMine] = resp
			fmt.Println("nodesAdmin: ", nodesAdmin)
		}
	}
}

// GetNodesBDBatTmp предназначена для получения данных по узлам из БД из таблицы со временными данными по ЭП
func GetNodesBDBatTmp(db *db.SQLDatabase, log *slog.Logger) {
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
		var nodeAdmin nodes.NodesAdminDBBat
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
}

// addNodesToBD предназначена для добавления узлов во временную таблицу для расчета разрядки ЭП
func addNodesToBD(nodesDB []*nodes.NodesAdminDBBat, nodesApi map[string]*nodes.RespNodeAdmin, db *db.SQLDatabase, log *slog.Logger) {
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

func getAllGas(apiClients []*api.APIClient, log *slog.Logger, cfg *config.Config) {
	var wg sync.WaitGroup
	var mu sync.Mutex

	GasMap = make(map[string]*gas.ResponseGasData)

	for _, apiClient := range apiClients {
		wg.Add(1)
		go func(client *api.APIClient) {
			defer wg.Done()
			cfgMany := &config.ApiConfig{}
			apiResponse, err := gas.GetGasData(client, cfg)
			if err != nil {
				log.Error("Error", slog.String("Ошибка при получении данных по газу для клиента "+client.NameMine, err.Error()))
				return
			}
			for _, val := range cfg.Api {
				if val.Name == client.NameMine {
					if val.Many {
						cfgMany = &val
						break
					}
				}
			}
			mu.Lock()
			if !cfgMany.Many {
				GasMap[client.NameMine] = apiResponse
			} else {
				for _, cfgVal := range cfgMany.ManyName {
					apiRespLayer := &gas.ResponseGasData{}
					for _, val := range apiResponse.Data.Data {
						if val.LayerID == cfgVal.Id {
							apiRespLayer.Data.Data = append(apiRespLayer.Data.Data, val)
						}
					}

					GasMap[cfgVal.Name] = apiRespLayer
				}
			}
			mu.Unlock()
		}(apiClient)
	}
	wg.Wait()
}

func gasWork(apiClients []*api.APIClient, log *slog.Logger, cfg *config.Config, database *db.SQLDatabase) {
	var err error
	getAllGas(apiClients, log, cfg)
	GasDataBD, err = gas.CalcAlarm(GasMap, cfg, log)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при расчете данных по газоанализаторам", err.Error()))
	}
	GasMap = nil
	gas.SaveGasBD(database, log, GasDataBD)
	gas.DeleteGasBD(database, log, cfg)
}

func treeWork(apiClients []*api.APIClient, log *slog.Logger, db *db.SQLDatabase, cfg *config.Config) {
	// var err error
	log.Info("Начало работы с деревом узлов")
	for _, apiapiClients := range apiClients {
		cfgMany := &config.ApiConfig{}
		apiResponse, err := tree.GetTree(apiapiClients, cfg)
		if err != nil {
			log.Error("Error", slog.String("Ошибка при получении данных для клиента ", err.Error()))
			continue
		} else {
			for _, val := range cfg.Api {
				if val.Name == apiapiClients.NameMine {
					if val.Many {
						cfgMany = &val
						break
					}
				}
			}
			if !cfgMany.Many {
				TreeNodesMap[apiapiClients.NameMine] = apiResponse

			} else {
				for _, cfgVal := range cfgMany.ManyName {
					apiRespLayer := &tree.NodeData{}
					for _, val := range apiResponse.Data {
						if val.Self.LayerID == cfgVal.Id {
							node := tree.Node{
								Self:   val.Self,
								Parent: val.Parent,
								RSSI:   val.RSSI,
								Hops:   val.Hops,
							}
							apiRespLayer.Data = append(apiRespLayer.Data, node)
						}
					}
					TreeNodesMap[cfgVal.Name] = apiRespLayer
				}

			}
			// TreeNodes = apiapiClients.NameMine
		}
	}
	log.Info("Сохранение дерева узлов в БД")
	err := tree.SavaTree(db, TreeNodesMap)
	if err != nil {
		log.Error("Error", slog.String("Ошибка при сохранении данных по дереву", err.Error()))
	} else {
		log.Info("Дерево успешно сохранено в БД")
	}
}

// функция для проверки раъзряда ЭП на узлах с использованием mutex
func checkBattery(log *slog.Logger, database *db.SQLDatabase, cfg *config.Config) {
	var err error

	// mu.Lock()
	// if isRunning {
	// 	fmt.Println("Функция checkBattery уже выполняется, повторный запуск невозможен.")
	// 	mu.Unlock()
	// 	return
	// }
	// isRunning = true
	// mu.Unlock()
	getAllNodesAdmin(apiClients, log, cfg)
	addNodesToBD(nodesAdminMy, nodesAdmin, database, log)
	nodesAdminMy = nil
	GetNodesBDBatTmp(database, log)

	maxRetries := 9
	for retries := 0; retries < maxRetries; retries++ {
		log.Info("Попытка получения истории узлов (checkBattery): ", slog.Int("Попытка ", retries+1))
		err = nodes.GetHistoryOneNode(apiClients, nodesAdminMy, database, log, cfg)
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
	}
}

func startAPP(database *db.SQLDatabase, log *slog.Logger, cfg *config.Config) {
	// var err error
	//Получение токенов на всех клиентов объявленных в конфиге
	getAllTokens(apiClients, log, cfg)
	//получение данных для всех клиентов
	getAllNodes(apiClients, log, cfg)

	// fmt.Println("lampForNode: ", lampForNode)
	// временнр ---
	GetNodesBDBatTmp(database, log)
	getAllNodesAdmin(apiClients, log, cfg)
	addNodesToBD(nodesAdminMy, nodesAdmin, database, log)
	nodesAdminMy = nil
	GetNodesBDBatTmp(database, log)

	//получение данных по персоналу
	getAllStaff(apiClients, log, cfg)

	gasWork(apiClients, log, cfg, database)
	//сохранение данных в БД

	treeWork(apiClients, log, database, cfg)

	// for key, val := range noda {
	// 	fmt.Println("key noda = ", key)
	// 	val.NotWorkingNodesCFromA()
	// }

	saveNodes(database, log)
	go saveStaff(database, log)
	//-----------
	//временный код для вывода инфы по объектам
	// for key, node := range noda {
	// 	fmt.Printf("noda[%s].nodeC: %d\n", key, len(node.NodeC))
	// 	fmt.Printf("noda[%s].nodeA: %d\n", key, len(node.NodeA))
	// 	fmt.Printf("noda[%s].nodeNWC: %d\n", key, len(node.NotWorkingC))
	// 	fmt.Printf("noda[%s].nodeNWA: %d\n", key, len(node.NotWorkingA))
	// 	fmt.Printf("noda[%s].CforA: %d\n", key, len(node.AforC))
	// 	// fmt.Printf()
	// 	// fmt.Println(node.NodeCBat25)
	// 	// fmt.Println(node.AforC)
	// 	// for key2, ac := range node.AforC {
	// 	// 	fmt.Println(key2)
	// 	// 	for _, ch := range ac {
	// 	// 		fmt.Printf(" ид: %d. время: %d, RSSI: %d, родитель: %d. \n", ch.SourceNodeAddress, ch.Heartbeat, ch.ParentRSSI, ch.RoutingParent)
	// 	// 	}
	// 	// 	fmt.Println()
	// 	// }
	// 	// for _, val := range apiStaffResponses {
	// 	// 	for _, val2 := range val.Data {
	// 	// 		fmt.Println(val2.FirstName, " ", val2.LastName)
	// 	// 	}
	// 	// }
	// }

}

func withCORS(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		handler(w, r)
	}
}
