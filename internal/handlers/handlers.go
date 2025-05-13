package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logic/gas"
	"stratmastergodb/internal/logic/nodes"
	"stratmastergodb/internal/logic/staff"
	"stratmastergodb/internal/logic/tree"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
)

// CalculationHandler обрабатывает запрос на расчет фонаря для узла
// и возвращает результат в формате JSON
func CalculationHandler(apcl *api.APIClient, log *slog.Logger, w http.ResponseWriter, r *http.Request) {

	// Получение параметров из запроса
	nodeIDStr := r.URL.Query().Get("nodeID")
	tsFrom := r.URL.Query().Get("tsFrom")
	tsTo := r.URL.Query().Get("tsTo")

	// Проверка обязательных параметров
	if nodeIDStr == "" || tsFrom == "" || tsTo == "" {
		http.Error(w, "Missing required query parameters: nodeID, tsFrom, tsTo", http.StatusBadRequest)
		return
	}

	// Преобразование nodeID в int
	nodeID, err := strconv.Atoi(nodeIDStr)
	if err != nil {
		http.Error(w, "Invalid nodeID parameter", http.StatusBadRequest)
		return
	}

	lampForNodeMAP, err := staff.CalculationLampForNode(apcl, nodeID, tsFrom, tsTo)
	if err != nil {
		log.Error("Ошибка при расчете фонаря для узла", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при расчете фонаря для узла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := ResponseLampForNode{
		Ok:   true,
		Data: lampForNodeMAP,
	}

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
func GasDataToExcelHandler(db *db.SQLDatabase, cfg *config.Config, log *slog.Logger, w http.ResponseWriter, r *http.Request) {
	var gasData []gas.GasDataBD
	var gasDataMap map[string][]gas.GasDataBD
	var err error
	gasData, err = gas.SelectGasBD(db, log, cfg)
	if err != nil {
		log.Error("Ошибка при получении данных из базы", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при получении данных из базы: "+err.Error(), http.StatusInternalServerError)
		return
	}
	gasDataMap = gas.DivisionGasByObject(gasData)
	// Создаем новый Excel-файл
	f := excelize.NewFile()

	for objectName, dataMap := range gasDataMap {
		sheetName := "Газики для " + objectName
		f.SetSheetName("Sheet1", sheetName)
		headers := []string{"External ID", "Timestamp", "Name Staff", "Type Gas", "Value", "Node ID", "Object Name"}
		for i, header := range headers {
			col := string(rune('A'+i)) + "1"
			f.SetCellValue(sheetName, col, header)
		}

		// Заполняем данные
		for i, data := range dataMap {
			row := strconv.Itoa(i + 2) // строки начинаются со 2-й (1-я — заголовки)
			f.SetCellValue(sheetName, "A"+row, data.ExternalID)
			f.SetCellValue(sheetName, "B"+row, time.UnixMilli(data.Timestamp).Format("2006-01-02 15:04:05"))
			f.SetCellValue(sheetName, "C"+row, data.NameStaff)
			f.SetCellValue(sheetName, "D"+row, data.TypeGas)
			f.SetCellValue(sheetName, "E"+row, data.Value)
			f.SetCellValue(sheetName, "F"+row, data.NodeID)
			f.SetCellValue(sheetName, "G"+row, data.ObjectName)
		}
	}
	// Создаем заголовки для таблицы

	// Устанавливаем заголовки для скачивания файла
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="GasData.xlsx"`)

	// Отправляем файл клиенту
	if err := f.Write(w); err != nil {
		log.Error("Error writing Excel file", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при создании Excel файла", http.StatusInternalServerError)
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

func RespStaffNowHandler(db *db.SQLDatabase, log *slog.Logger, w http.ResponseWriter, r *http.Request) {
	resp, err := staff.GetNotLoccationStaffBD(db, log)
	if err != nil {
		log.Error("Ошибка при получении данных из базы", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при получении данных из базы: "+err.Error(), http.StatusInternalServerError)
	}

	// Отправка ответа в формате JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("Ошибка при отправке ответа", slog.String("error", err.Error()))
		http.Error(w, "Ошибка при отправке ответа: "+err.Error(), http.StatusInternalServerError)
	}
}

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
