package common

import (
	"fmt"
	"regexp"
	"stratmastergodb/internal/config"
	"strconv"
	"strings"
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
			return firstUrl + "map." + url + "/api/v1/history/tag?sna=" + optionalParams[0] + "&ts_from=" + optionalParams[1] + "&ts_to=" + optionalParams[2] + "&size=" + optionalParams[4] + "&page=" + optionalParams[3], nil
		} else {
			return "", fmt.Errorf("необходимо указать id метки, дату начала, дату окончания и кол-во записей обработки в одном цикле")
		}
	case "tree":
		return firstUrl + "map." + url + "/api/v1/node-object/tree/routing", nil
	case "human":
		return firstUrl + "adminapi." + url + "/v1/api/human?page=1&size=2000&sort=undefined&sortValue=undefined&search=", nil
	default:

		return "", fmt.Errorf("не возможно корректно сформировать URL для флага: %s", flag)
	}
}

func GenerateNameForGas(cfg *config.Config) error {
	var unknownGases []string
	processedKeys := make(map[string]bool) // Хранилище для отслеживания обработанных ключей

	for _, val := range cfg.Api {
		for key, valGas := range val.Cma {
			// Пропускаем ключи, которые уже были обработаны
			if processedKeys[key] {
				continue
			}

			switch key {
			case "CH4":
				val.Cma["sensor_pel_ch4"] = valGas
				delete(val.Cma, "CH4")
				processedKeys["sensor_pel_ch4"] = true
			case "CO":
				val.Cma["sensor_co"] = valGas
				delete(val.Cma, "CO")
				processedKeys["sensor_co"] = true
			case "CO2":
				val.Cma["sensor_ir_co2"] = valGas
				delete(val.Cma, "CO2")
				processedKeys["sensor_ir_co2"] = true
			case "O2":
				val.Cma["sensor_o2"] = valGas
				delete(val.Cma, "O2")
				processedKeys["sensor_o2"] = true
			default:
				unknownGases = append(unknownGases, key)
			}
		}
	}

	if len(unknownGases) > 0 {
		return fmt.Errorf("не удалось обработать следующие газы: %v", unknownGases)
	}

	return nil
}

func DivisionByObject() {}

type Version struct {
	Major uint
	Minor uint
	Patch uint
}

func ParseVersion(versionString string) (*Version, error) {
	// Регулярное выражение для извлечения частей версии
	re := regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)
	match := re.FindStringSubmatch(versionString)

	if match == nil || len(match) != 4 {
		return nil, fmt.Errorf("invalid version format: %s", versionString)
	}

	// Приводим извлеченные строки к числам
	major, err := strconv.ParseUint(match[1], 10, 32)
	if err != nil {
		return nil, err
	}
	minor, err := strconv.ParseUint(match[2], 10, 32)
	if err != nil {
		return nil, err
	}
	patch, err := strconv.ParseUint(match[3], 10, 32)
	if err != nil {
		return nil, err
	}

	// Возвращаем структуру Version
	version := &Version{
		Major: uint(major),
		Minor: uint(minor),
		Patch: uint(patch),
	}

	return version, nil
}

// GreaterOrEqual сравнивает текущую версию с указанной и возвращает true, если текущая >= заданной
func (v *Version) GreaterOrEqual(other *Version) bool {
	if v.Major > other.Major {
		return true
	} else if v.Major < other.Major {
		return false
	}

	if v.Minor > other.Minor {
		return true
	} else if v.Minor < other.Minor {
		return false
	}

	return v.Patch >= other.Patch
}

// LessThan проверяет, меньше ли текущая версия заданной
func (v *Version) LessThan(other *Version) bool {
	return !(v.GreaterOrEqual(other))
}

// func DownloadMultipleFilesHandler(files []string, w http.ResponseWriter, r *http.Request) {
// 	// // Список файлов для скачивания
// 	// files := []string{
// 	// 	"file1.xlsx",
// 	// 	"file2.xlsx",
// 	// 	"file3.xlsx",
// 	// }

// 	// Устанавливаем заголовки для скачивания ZIP-архива
// 	w.Header().Set("Content-Type", "application/zip")
// 	w.Header().Set("Content-Disposition", `attachment; filename="report.zip"`)

// 	// Создаем ZIP-архив в ответе
// 	zipWriter := zip.NewWriter(w)
// 	defer zipWriter.Close()

// 	for _, file := range files {
// 		// Открываем файл
// 		f, err := os.Open(file)
// 		if err != nil {
// 			http.Error(w, "Ошибка при открытии файла: "+err.Error(), http.StatusInternalServerError)
// 			return
// 		}
// 		defer f.Close()

// 		// Создаем запись в ZIP-архиве
// 		wr, err := zipWriter.Create(file)
// 		if err != nil {
// 			http.Error(w, "Ошибка при создании записи в архиве: "+err.Error(), http.StatusInternalServerError)
// 			return
// 		}

// 		// Копируем содержимое файла в ZIP-архив
// 		if _, err := io.Copy(wr, f); err != nil {
// 			http.Error(w, "Ошибка при копировании файла в архив: "+err.Error(), http.StatusInternalServerError)
// 			return
// 		}
// 	}
// }

// TODO функция для присвоения имени коммутатору по его IP
// SetNameUps получает имя из Zabbix с IP адресом коммутатора возвращает например К28 необходимо поставить К и последнюю цифру из адреса
func SetNameUps(zabbixName string) (string, error) {

	// Регулярное выражение для поиска IPv4-адреса
	re := regexp.MustCompile(`(\d+\.\d+\.\d+\.\d+)`)
	match := re.FindStringSubmatch(zabbixName)

	if len(match) > 0 {
		// Берём найденный IP-адрес
		ip := match[0]
		// Разделяем IP-адрес на октеты
		octets := strings.Split(ip, ".")
		// Возвращаем формат KXX
		return fmt.Sprintf("K%s", octets[len(octets)-1]), nil
	}
	// ModbusUPS-450.1_MOXA1
	re = regexp.MustCompile(`(\d+\.\d)`)
	match = re.FindStringSubmatch(zabbixName)

	if len(match) > 0 {
		val := match[0]
		// Возвращаем формат KXX
		return fmt.Sprintf("K%s", val), nil
	}

	// fmt.Println(match)

	return "", fmt.Errorf("присвоение имени коммутатора не выполнено %s", zabbixName)
}
