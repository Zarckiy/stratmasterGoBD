package gas

import "stratmastergodb/internal/config"

// обработать ответ
// 							распределить по типу датчика
// 							проверить на превышения
// 							превышения задавать в конфиге шахты
// возвращать запись для БД с учетом показаний по газу
func CalcAlarm(gas map[string]*ResponseGasData, cfgMy *config.Config) ([]GasDataBD, error) {
	GD := GasDataBD{}
	AllGD := []GasDataBD{}
	for _, valCfg := range cfgMy.Api {
		for nameObj, valResponseData := range gas {
			if nameObj == valCfg.Name {
				for _, valRespData := range valResponseData.Data.Data {
					for keyCma, valCma := range valCfg.Cma {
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
	}

	return AllGD, nil
}

// func AddGasBD() {

// }
