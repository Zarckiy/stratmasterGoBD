package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/logic/gas"
	"stratmastergodb/internal/logic/staff"
	"strconv"
)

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

func CalculationGasNowHandler(gasData []gas.GasDataBD, log *slog.Logger, w http.ResponseWriter, r *http.Request) {
	// Получение параметров из запроса
	// nodeIDStr := r.URL.Query().Get("nodeID")
	// tsFrom := r.URL.Query().Get("tsFrom")
	// tsTo := r.URL.Query().Get("tsTo")

	// // Проверка обязательных параметров
	// if nodeIDStr == "" || tsFrom == "" || tsTo == "" {
	// 	http.Error(w, "Missing required query parameters: nodeID, tsFrom, tsTo", http.StatusBadRequest)
	// 	return
	// }

	// // Преобразование nodeID в int
	// nodeID, err := strconv.Atoi(nodeIDStr)
	// if err != nil {
	// 	http.Error(w, "Invalid nodeID parameter", http.StatusBadRequest)
	// 	return
	// }

	// gasData, err := staff.CalculationGas(apcl, nodeID, tsFrom, tsTo)
	// if err != nil {
	// 	log.Error("Ошибка при расчете газа", slog.String("error", err.Error()))
	// 	http.Error(w, "Ошибка при расчете газа: "+err.Error(), http.StatusInternalServerError)
	// 	return
	// }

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
