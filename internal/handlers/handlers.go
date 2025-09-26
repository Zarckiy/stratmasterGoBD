package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logger"
	"stratmastergodb/internal/logic/gas"
	"stratmastergodb/internal/logic/nodes"
	"stratmastergodb/internal/logic/reports"
	"stratmastergodb/internal/logic/staff"
	"stratmastergodb/internal/logic/tree"
	"stratmastergodb/internal/zabbix"
	"strconv"
	"time"
)

// CalculationHandler обрабатывает запрос на расчет фонаря для узла
// и возвращает результат в формате JSON и формирует файл для выгрузки
func CalculationHandler(apcl []*api.APIClient, log *slog.Logger, cfg *config.Config, w http.ResponseWriter, r *http.Request) {

	// Получение параметров из запроса
	object := r.URL.Query().Get("object")
	nodeIDStr := r.URL.Query().Get("nodeID")
	tsFrom := r.URL.Query().Get("tsFrom")
	tsTo := r.URL.Query().Get("tsTo")

	// Проверка обязательных параметров
	if nodeIDStr == "" || tsFrom == "" || tsTo == "" || object == "" {
		http.Error(w, "Missing required query parameters: nodeID, tsFrom, tsTo", http.StatusBadRequest)
		return
	}

	// Преобразование nodeID в int
	nodeID, err := strconv.Atoi(nodeIDStr)
	if err != nil {
		http.Error(w, "Invalid nodeID parameter", http.StatusBadRequest)
		return
	}
	I := 0
	for i, val := range apcl {
		if val.NameMine == object {
			I = i
		}
	}

	lampForNodeMAP, err := staff.CalculationLampForNode(apcl[I], nodeID, tsFrom, tsTo, cfg)
	if err != nil {
		log.Error("Ошибка при расчете фонаря для узла", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при расчете фонаря для узла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := ResponseLampForNode{
		Ok:   true,
		Data: lampForNodeMAP,
	}

	reports.GenerateReportsLampOFNode(lampForNodeMAP, log, cfg, I, nodeID)

	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("Ошибка при отправке ответа", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}

// CalculationGasNowHandler обрабатывает запрос на получение данных по газам
func CalculationGasNowHandler(gasData []gas.GasDataBD, log *slog.Logger, w http.ResponseWriter, r *http.Request) {

	response := ResponseGas{
		Ok:   true,
		Data: gasData,
	}

	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("Ошибка при отправке ответа", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}

// GasDataToExcelHandler формирует Excel-файл из GasDataBD и отправляет его клиенту
func RespGasDataToExcelHandler(cfg *config.Config, log *slog.Logger, w http.ResponseWriter, r *http.Request) {
	// Имя ZIP-файла, который нужно отдать
	zipFileName := "Reports_gas_" + time.Now().Format("02-01-2006") + ".zip"

	// Открываем ZIP-файл
	zipFile, err := os.Open(zipFileName)
	if err != nil {
		http.Error(w, "Ошибка при открытии ZIP-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer zipFile.Close()

	// Устанавливаем заголовки для скачивания файла
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+zipFileName+`"`)

	// Отправляем содержимое файла клиенту
	if _, err := io.Copy(w, zipFile); err != nil {
		http.Error(w, "Ошибка при отправке ZIP-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// RespNodeTree обрабатывает HTTP-запрос для получения структуры дерева узлов из базы данных.
// Ожидает следующие параметры запроса:
// - nodeID: ID узла (обязательный).
// - tsFrom: Начальная временная метка для фильтрации данных (обязательный).
// - tsTo: Конечная временная метка для фильтрации данных (обязательный).
// - object: Необязательный параметр для указания типа объекта.
//
// Функция выполняет следующие шаги:
// 1. Проверяет наличие обязательных параметров запроса (nodeID, tsFrom, tsTo).
// 2. Выполняет запрос к базе данных для получения данных дерева узлов с использованием переданных параметров.
// 3. Формирует JSON-ответ с полученными данными.
// 4. Отправляет JSON-ответ клиенту.
//
// Если возникает ошибка при проверке параметров, запросе к базе данных или кодировании ответа,
// клиенту отправляется соответствующий HTTP-ответ с ошибкой.
//
// Параметры:
// - db: Указатель на экземпляр SQLDatabase для операций с базой данных.
// - log: Указатель на экземпляр slog.Logger для логирования ошибок.
// - cfg: Указатель на объект конфигурации (в данной функции не используется).
// - w: HTTP-ответ для отправки ответа.
// - r: HTTP-запрос, содержащий параметры запроса.
//
// Ответ:
// - В случае успеха: JSON-объект с полученными данными дерева узлов.
// - В случае ошибки: HTTP-ответ с соответствующим сообщением об ошибке и кодом состояния.
func RespNodeTreeHandler(db *db.SQLDatabase, log *slog.Logger, cfg *config.Config, w http.ResponseWriter, r *http.Request) {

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
	var nodeData []tree.NodeTreeDB
	var err error

	// Получение параметров из запроса
	nodeIDStr := r.URL.Query().Get("nodeID")
	tsFrom := r.URL.Query().Get("tsFrom")
	tsTo := r.URL.Query().Get("tsTo")
	obj := r.URL.Query().Get("object")
	// Проверка обязательных параметров
	if nodeIDStr == "" || tsFrom == "" || tsTo == "" {
		http.Error(w, "Missing required query parameters: nodeID, tsFrom, tsTo", http.StatusBadRequest)
		return
	}

	nodeData, err = tree.SelectNodeTree(db, obj, tsFrom, tsTo)
	if err != nil {
		log.Error("Ошибка при получении данных из базы", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при получении данных из базы: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// Проверка наличия данных
	// if len(nodeData) == 0 {
	// 	log.Info("Нет данных для отображения", slog.String("nodeID", nodeIDStr), slog.String("tsFrom", tsFrom), slog.String("tsTo", tsTo))
	// 	http.Error(w, "Нет данных для отображения", http.StatusNotFound)
	// 	return
	// }

	response := tree.ResponseNodeTree{
		Ok:   true,
		Data: nodeData,
	}

	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("Ошибка при отправке ответа", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}
func RespNodeNowHandler(nodess map[string]*nodes.Nodes, w http.ResponseWriter, r *http.Request) {
	response := nodes.ResponseNodeNow{
		Ok:   true,
		Data: nodess,
	}

	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}

}

func RespStaffNowVarHandler(staffApi map[string]*staff.RespStaff, log *slog.Logger, w http.ResponseWriter, r *http.Request) {
	respStaff := make(map[string][]staff.RespStaffNotLocation)

	for key, val := range staffApi {
		for _, valStaff := range val.Data {
			var notLoc staff.RespStaffNotLocation
			notLoc.NotLocation(valStaff, key)
			if notLoc.ExternalID != 0 {
				respStaff[key] = append(respStaff[key], notLoc)
			}
		}

	}
	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(respStaff); err != nil {
		log.Error("Ошибка при отправке ответа", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}

// func RespStaffNowHandler(db *db.SQLDatabase, log *slog.Logger, w http.ResponseWriter, r *http.Request) {
// 	resp, err := staff.GetNotLoccationStaffBD(db, log)
// 	if err != nil {
// 		log.Error("Ошибка при получении данных из базы", slog.String("error", err.Error()))
// 		http.Error(w, "Ошибка при получении данных из базы: "+err.Error(), http.StatusInternalServerError)
// 	}

// 	// Отправка ответа в формате JSON
// 	w.Header().Set("Content-Type", "application/json")
// 	if err := json.NewEncoder(w).Encode(resp); err != nil {
// 		log.Error("Ошибка при отправке ответа", slog.String("error", err.Error()))
// 		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
// 	}
// }

// отдать готовый zip файл с отчетами
func RespNodeReportsExcelHandler(w http.ResponseWriter, r *http.Request) {
	// Имя ZIP-файла, который нужно отдать
	zipFileName := "Reports_node_" + time.Now().Format("02-01-2006") + ".zip"

	// Открываем ZIP-файл
	zipFile, err := os.Open(zipFileName)
	if err != nil {
		http.Error(w, "Ошибка при открытии ZIP-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer zipFile.Close()

	// Устанавливаем заголовки для скачивания файла
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+zipFileName+`"`)

	// Отправляем содержимое файла клиенту
	if _, err := io.Copy(w, zipFile); err != nil {
		http.Error(w, "Ошибка при отправке ZIP-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

func RespLampOfNodeExcelHandler(w http.ResponseWriter, r *http.Request) {
	// Имя Excel-файла, который нужно отдать
	xlsxFileName := "Report_nodeloc.xlsx"

	// Открываем Excel-файл
	xlsxFile, err := os.Open(xlsxFileName)
	if err != nil {
		http.Error(w, "Ошибка при открытии Excel-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer xlsxFile.Close()

	// Устанавливаем заголовки для скачивания файла
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+xlsxFileName+`"`)

	// Отправляем содержимое файла клиенту
	if _, err := io.Copy(w, xlsxFile); err != nil {
		http.Error(w, "Ошибка при отправке Excel-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func RespBatsExelHandler(w http.ResponseWriter, r *http.Request) {
	// Имя ZIP-файла, который нужно отдать
	zipFileName := "Reports_bat_" + time.Now().Format("02-01-2006") + ".zip"

	// Открываем ZIP-файл
	zipFile, err := os.Open(zipFileName)
	if err != nil {
		http.Error(w, "Ошибка при открытии ZIP-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer zipFile.Close()

	// Устанавливаем заголовки для скачивания файла
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+zipFileName+`"`)

	// Отправляем содержимое файла клиенту
	if _, err := io.Copy(w, zipFile); err != nil {
		http.Error(w, "Ошибка при отправке ZIP-файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func RespConfigHandler(cfg *config.Config, w http.ResponseWriter, r *http.Request) {
	cfgResp := config.Config{}

	for _, val := range cfg.Api {
		if val.Many {
			for _, many := range val.ManyName {
				cfgResp.Api = append(cfgResp.Api, config.ApiConfig{
					Name:      many.Name,
					NameRus:   many.NameRus,
					Adress:    val.Adress,
					Https:     val.Https,
					User:      val.User,
					Password:  val.Password,
					Cma:       val.Cma,
					TimeZone:  val.TimeZone,
					Connected: val.Connected,
					Many:      val.Many,
					ManyName:  val.ManyName,
				})
			}
		} else {
			cfgResp.Api = append(cfgResp.Api, config.ApiConfig{
				Name:      val.Name,
				NameRus:   val.NameRus,
				Adress:    val.Adress,
				Https:     val.Https,
				User:      val.User,
				Password:  val.Password,
				Cma:       val.Cma,
				TimeZone:  val.TimeZone,
				Connected: val.Connected,
				Many:      val.Many,
				ManyName:  val.ManyName,
			})
		}
	}
	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(cfgResp.Api); err != nil {
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}

func RespZabbixProblemUPSHandler(zabbixClients map[string]zabbix.ZabbixClient, log *slog.Logger, w http.ResponseWriter, r *http.Request) {

	zabbixIbpProblems, err := zabbix.GetAllProblemsZabbixIBP(context.Background(), zabbixClients, log)
	if err != nil {
		log.Error("при получении данных по ибп в хендлере", slog.String("", err.Error()))
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(zabbixIbpProblems); err != nil {
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}

func RespzabbixCountProblemUPSHandleer() {

}
