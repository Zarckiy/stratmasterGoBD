package common

import "fmt"

// generateURL генерирует URL для запроса в зависимости от флага.
// флаги могут быть: nodes, staff, gas
// nodes - для узлов
// staff - для персонала
// gas - для газа
//
// oneNodeHistory - для истории 1 узла через запятую указываются:
// id узла, дата начала(должна соответствовать дате прошлого запуска если есть), дата на сейчас,
// кол-во страниц,
// если есть необходимость то указать кол-во записей обработки в одном цикле
//
// nodesAdmin - для выборки всех узлов из админки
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
	case "lampFromAdmin":
		return firstUrl + "adminapi." + url + "/v1/api/net-object", nil
	case "lampHistoryFromMap":
		if len(optionalParams) > 0 {
			return firstUrl + "map." + url + "/api/v1/history/hb?sna=" + optionalParams[0] + "&timestampFrom=" + optionalParams[1] + "&timestampTo=" + optionalParams[2] + "&page=" + optionalParams[3] + "&size=" + optionalParams[4], nil
		} else {
			return "", fmt.Errorf("необходимо указать id метки, дату начала, дату окончания и кол-во записей обработки в одном цикле")
		}
	default:

		return "", fmt.Errorf("не возможно корректно сформировать URL для флага: %s", flag)
	}
}
