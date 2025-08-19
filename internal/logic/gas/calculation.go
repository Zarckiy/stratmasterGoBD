package gas

import (
	"log/slog"
	"runtime/debug"
	"stratmastergodb/internal/config"
)

// обработать ответ
//
//	распределить по типу датчика
//	проверить на превышения
//	превышения задавать в конфиге шахты
//
// возвращать запись для БД с учетом показаний по газу
func CalcAlarm(gas map[string]*ResponseGasData, cfgMy *config.Config, log *slog.Logger) ([]GasDataBD, error) {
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
	log.Info("Начало обработки данных по газу")
	// GD := GasDataBD{}
	AllGD := []GasDataBD{}

	for _, valCfg := range cfgMy.Api {
		if !valCfg.Many {
			AllGDtmp := calcAlarmForOne(gas, valCfg.Name, valCfg.Cma, log)
			AllGD = append(AllGD, AllGDtmp...)
		} else {
			for _, cfgName := range valCfg.ManyName {
				AllGDtmp := calcAlarmForOne(gas, cfgName.Name, valCfg.Cma, log)
				AllGD = append(AllGD, AllGDtmp...)
			}
		}
	}

	// for _, valCfg := range cfgMy.Api {
	// 	for nameObj, valResponseData := range gas {
	// 		if nameObj == valCfg.Name {
	// 			for _, valRespData := range valResponseData.Data.Data {
	// 				for keyCma, valCma := range valCfg.Cma {
	// 					if valRespData.SensorModuleType == keyCma {
	// 						if valRespData.GasReading >= valCma {
	// 							GD.ExternalID = valRespData.SourceNodeAddress
	// 							GD.Timestamp = valRespData.Timestamp
	// 							GD.NameStaff = valRespData.NetObjectName
	// 							GD.TypeGas = valRespData.SensorModuleType
	// 							GD.Value = valRespData.GasReading
	// 							GD.NodeID = valRespData.LayerName
	// 							GD.ObjectName = nameObj
	// 							AllGD = append(AllGD, GD)
	// 							GD = GasDataBD{}
	// 						}
	// 					}
	// 				}
	// 			}
	// 		} else {
	// 			if valCfg.Many {
	// 				for _, cfgName := range valCfg.ManyName {
	// 					if nameObj == cfgName.Name {
	// 						for _, valRespData := range valResponseData.Data.Data {
	// 							for keyCma, valCma := range valCfg.Cma {
	// 								if valRespData.SensorModuleType == keyCma {
	// 									if valRespData.GasReading >= valCma {
	// 										GD.ExternalID = valRespData.SourceNodeAddress
	// 										GD.Timestamp = valRespData.Timestamp
	// 										GD.NameStaff = valRespData.NetObjectName
	// 										GD.TypeGas = valRespData.SensorModuleType
	// 										GD.Value = valRespData.GasReading
	// 										GD.NodeID = valRespData.LayerName
	// 										GD.ObjectName = nameObj
	// 										AllGD = append(AllGD, GD)
	// 										GD = GasDataBD{}
	// 									}
	// 								}
	// 							}
	// 						}
	// 					}
	// 				}
	// 			}
	// 		}

	// 	}
	// }

	return AllGD, nil
}

func calcAlarmForOne(gas map[string]*ResponseGasData, nameObject string, ams map[string]float32, log *slog.Logger) []GasDataBD {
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

	GD := GasDataBD{}

	AllGD := []GasDataBD{}

	log.Info("Начало обработки данных по газу для одного объекта", "nameObject", nameObject)

	for nameObj, valResponseData := range gas {
		if nameObj == nameObject {
			for _, valRespData := range valResponseData.Data.Data {
				for keyCma, valCma := range ams {
					if valRespData.SensorModuleType == keyCma {
						if valRespData.GasReading >= valCma {
							GD.ExternalID = valRespData.SourceNodeAddress
							GD.Timestamp = valRespData.Timestamp
							GD.NameStaff = valRespData.NetObjectName
							GD.TypeGas = valRespData.SensorModuleType
							GD.Value = valRespData.GasReading
							GD.NodeID = valRespData.LayerName
							GD.ObjectName = nameObj
							AllGD = append(AllGD, GD)
							GD = GasDataBD{}
						}
					}
				}
			}
		}
	}

	log.Info("Обработка данных по газу для одного объекта завершена", "nameObject", nameObject, "count", len(AllGD))

	return AllGD
}

// func calcAlarmForMany() {

// }

// func AddGasBD() {

// }
