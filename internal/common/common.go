package common

import (
	"fmt"
	"stratmastergodb/internal/config"
)

// generateURL генерирует URL для запроса в зависимости от флага.
// флаги могут быть:
//
//	nodes - для узлов
//	staff - для персонала
//	gas - для газа
//	oneNodeHistory - для истории 1 узла через запятую указываются:
//	 1 - id узла,
//	 2 - дата начала(должна соответствовать дате прошлого запуска если есть),
//	 3 - дата на сейчас,
//	 4 - кол-во страниц,
//	 5 - кол-во строк на странице
//	nodesAdmin - для выборки всех узлов из админки
//	lampFromAdmin для выбора всех меток из админки
//	lampHistoryFromMap - для истории меток из мапы через запятую указываются доп параметры:
//	 1 - id метки,
//	 2 - дата начала поиска,
//	 3 - дата окончания поиска,
//	 4 - страница,
//	 5 - кол-во строк на странице
//
// TODO определить эндпоинт для газа и персонала
func GenerateURL(url string, flag string, flagHttps bool, optionalParams ...string) (string, error) {
	firstUrl := "http://"
	if flagHttps {
		firstUrl = "https://"
	}
	switch flag {
	case "nodes":
		return firstUrl + "map." + url + "/api/v1/node-object/mapped", nil
	case "staff":
		return firstUrl + "map." + url + "/api/v1/sessions/staff", nil
	case "gas":
		return firstUrl + "map." + url + "/api/v1/sensor/list?page=1&size=10000", nil
	case "nodesAdmin":
		return firstUrl + "adminapi." + url + "/v1/api/net-object", nil
	case "oneNodeHistory":
		if len(optionalParams) > 0 {
			return firstUrl + "map." + url + "/api/v1/history/hb?sna=" + optionalParams[0] + "&timestampFrom=" + optionalParams[1] + "&timestampTo=" + optionalParams[2] + "&page=" + optionalParams[3] + "&size=" + optionalParams[4], nil
		} else {
			return "", fmt.Errorf("необходимо указать id узла, дату начала, дату окончания и кол-во записей обработки в одном цикле")
		}
		//http://map.minepass.rpm/api/v1/history/tag?sna=30262&ts_from=1743620400000&ts_to=1743706799000&size=200&page=1

		//TODO по результату ответа от Володи сформировать правильный URL c использованием firstUrl
	case "lampFromAdmin":
		return firstUrl + "adminapi." + url + "/v1/api/net-object", nil
	case "lampHistoryFromMap":
		if len(optionalParams) > 0 {
			return firstUrl + "map." + url + "/api/v1/history/tag?sna=" + optionalParams[0] + "&ts_from=" + optionalParams[1] + "&ts_to=" + optionalParams[2] + "&size=" + optionalParams[4] + "&page=" + optionalParams[3], nil
		} else {
			return "", fmt.Errorf("необходимо указать id метки, дату начала, дату окончания и кол-во записей обработки в одном цикле")
		}
	case "tree":
		return firstUrl + "map." + url + "/api/v1/node-object/tree/routing", nil
	default:

		return "", fmt.Errorf("не возможно корректно сформировать URL для флага: %s", flag)
	}
}

func GenerateNameForGas(cfg *config.Config) error {
	for _, val := range cfg.Api {
		for key, valGas := range val.Cma {
			switch key {
			case "CH4":
				// key = "sensor_pel_ch4"
				val.Cma["sensor_pel_ch4"] = valGas
				delete(val.Cma, "CH4")
			case "CO":
				// key = "sensor_co"
				val.Cma["sensor_co"] = valGas
				delete(val.Cma, "CO")
			case "CO2":
				// key = "sensor_ir_co2"
				val.Cma["sensor_ir_co2"] = valGas
				delete(val.Cma, "CO2")
			case "O2":
				// key = "sensor_o2"
				val.Cma["sensor_o2"] = valGas
				delete(val.Cma, "O2")
				// default:
				// 	return fmt.Errorf("не возможно корректно сформировать имя для газа: %s", key)
			}
		}
	}
	return fmt.Errorf("не возможно корректно сформировать имя для газа: %s", "неизвестный газ")
}
