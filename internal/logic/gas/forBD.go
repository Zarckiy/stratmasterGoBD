package gas

import (
	"fmt"
	"log/slog"
	"runtime/debug"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"strconv"
	"time"
)

func SaveGasBD(bd *db.SQLDatabase, log *slog.Logger, gasData []GasDataBD) error {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
			)
		}
	}()
	log.Info("Начало сохранения данных по газам в БД")
	timeNow := time.Now().Unix() * 1000
	for _, val := range gasData {
		if val.Timestamp < (timeNow - 20000) {
			continue
		}
		query := `INSERT INTO info.gas (external_id, timestamp, name_staff, type_gas, value, node_id, object_name) VALUES ($1, $2, $3, $4, $5, $6, $7)`
		_, err := bd.Exec(query,
			val.ExternalID,
			val.Timestamp,
			val.NameStaff,
			val.TypeGas,
			val.Value,
			val.NodeID,
			val.ObjectName)
		if err != nil {
			log.Error("Ошибка записи данных в БД по газам", "error", err)
			return err
		}
	}
	log.Info("Данные по газам успешно сохранены в БД")
	return nil
}

func DeleteGasBD(bd *db.SQLDatabase, log *slog.Logger, cfg *config.Config) error {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
			)
		}
	}()
	query := `DELETE FROM info.gas WHERE timestamp < EXTRACT(EPOCH FROM NOW())::bigint - ` + strconv.Itoa(cfg.App.TimeHistoryGas)
	_, err := bd.Exec(query)
	if err != nil {
		log.Error("Ошибка при удалении данных по газам", "error", err)
		return err
	}
	return nil
}

func SelectGasBD(bd *db.SQLDatabase, log *slog.Logger, cfg *config.Config) ([]GasDataBD, error) {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
			)
		}
	}()
	query := `SELECT external_id, timestamp, name_staff, type_gas, value, node_id, object_name FROM info.gas WHERE timestamp > (EXTRACT(EPOCH FROM NOW())::bigint - ` + strconv.Itoa(cfg.App.ReportGas) + `)*1000 order by timestamp`
	fmt.Println(query)
	rows, err := bd.Query(query)
	if err != nil {
		log.Error("Ошибка при выборе данных по газам", "error", err)
		return nil, err
	}
	defer rows.Close()

	var gasData []GasDataBD
	for rows.Next() {
		var data GasDataBD
		if err := rows.Scan(&data.ExternalID, &data.Timestamp, &data.NameStaff, &data.TypeGas, &data.Value, &data.NodeID, &data.ObjectName); err != nil {
			log.Error("Ошибка при чтении данных по газам", "error", err)
			return nil, err
		}
		gasData = append(gasData, data)
	}
	return gasData, nil
}

func DivisionGasByObject(gasData []GasDataBD) map[string][]GasDataBD {
	gasDataMap := make(map[string][]GasDataBD)
	for _, val := range gasData {
		gasDataMap[val.ObjectName] = append(gasDataMap[val.ObjectName], val)
	}
	return gasDataMap
}
