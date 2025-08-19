package staff

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime/debug"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logger"
	"sync"
	"time"
)

func (s *RespStaffNotLocation) NotLocation(apistaf Staff, key string) {
	dateNow := time.Now().UnixMilli()

	if apistaf.Timestamp < dateNow-3600000 && apistaf.Timestamp > 0 {
		s.ExternalID = apistaf.StrataNodeAddress
		s.Tabel = apistaf.TabelNumber
		s.Horizont = apistaf.LayerName
		s.Loc = apistaf.Sector
		s.NameStaff = apistaf.LastName + " " + apistaf.FirstName + " " + apistaf.MiddleName
		s.Object = key
		s.StrongNode = apistaf.LoudestNode
		s.StrongNodeName = apistaf.LoudestNodeName
		s.TimeStamp = apistaf.Timestamp

	}

}

// GetDataStaff предназначена для получения данных по персоналу на данный момент зарегистрированного в системе для
// подсчета меток не на связи из системы MinePass
func GetDataStaff(apcl *api.APIClient, cfg *config.Config) (*RespStaff, error) {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log := logger.GetLogger()
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
				"additional_context", "Подробности контекста",
			)
		}
	}()
	resp := &RespStaff{}
	var respBody []byte
	var log = logger.GetLogger()
	log.Info("Начало получения данных по меткам на данный момент")
	if apcl.Token != "" {

		url, err := common.GenerateURL(apcl.URL, "staff", apcl.Https)
		if err != nil {
			return nil, err
		}
		log.Info(url)

		retriers := 5
		for i := 0; i < retriers; i++ {
			respBody, err = api.MakeGetRequest(apcl, url, cfg)
			if err != nil {
				log.Warn("Ошибка при получении данных по меткам: ",
					slog.String("Ошибка", err.Error()),
					slog.String("->", "выполняется повторная попытка"),
					slog.String("объект", apcl.NameMine),
				)
				time.Sleep(2 * time.Second)
			} else {
				break
			}
		}

		//fmt.Println(string(respBody))
		err = json.Unmarshal(respBody, &resp)
		if err != nil {
			return nil, err
		}
		log.Info("Получены данные по меткам на данный момент")
		return resp, nil
	} else {
		return nil, fmt.Errorf("токен не получен получение даных не возможно")
	}
}

func (s *ResponseBodyHumanAdminMP) getHumanAdminMP(apcl *api.APIClient, cfg *config.Config) error {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log := logger.GetLogger()
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
				"additional_context", "Подробности контекста",
			)
		}
	}()
	url, err := common.GenerateURL(apcl.URL, "human", apcl.Https)
	if err != nil {
		return err
	}
	// Отправляем GET-запрос на URL
	respBody, err := api.MakeGetRequest(apcl, url, cfg)
	if err != nil {
		return err
	}

	var raw ResponseBodyHumanAdminMPRaw
	err = json.Unmarshal(respBody, &raw)
	if err != nil {
		return err
	}

	body, count, err := ParseResponseBodyHumanAdminMP(&raw)
	if err != nil {
		return err
	}

	s.StatusCode = raw.StatusCode
	s.Message = raw.Message
	s.Body = body
	s.Count = count
	s.InternalCode = raw.InternalCode

	return nil
}
func ParseResponseBodyHumanAdminMP(raw *ResponseBodyHumanAdminMPRaw) (body []HumanBody, count int, err error) {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log := logger.GetLogger()
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
				"additional_context", "Подробности контекста",
			)
		}
	}()
	// Первый элемент — массив HumanBody
	if len(raw.Body) < 2 {
		return nil, 0, fmt.Errorf("ожидается минимум два элемента в body")
	}
	// Преобразуем первый элемент к []HumanBody через json.Marshal/json.Unmarshal
	bodyBytes, err := json.Marshal(raw.Body[0])
	if err != nil {
		return nil, 0, fmt.Errorf("ошибка маршалинга body[0]: %w", err)
	}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return nil, 0, fmt.Errorf("ошибка анмаршалинга body[0]: %w", err)
	}

	// Второй элемент — число
	countFloat, ok := raw.Body[1].(float64)
	if !ok {
		return nil, 0, fmt.Errorf("body[1] не является числом")
	}
	return body, int(countFloat), nil
}

// func (s *RespStaff) GetLocOfNode(externalID int64) (*RespStaff, error){

// }
// getAllLampAdmin выбрать все метки из матадмина
func (s *ResponseLampAdmin) getAllLampAdmin(apcl *api.APIClient, cfg *config.Config) error {
	// Получаем данные по всем меткам из матадмина
	// Формируем URL для запроса
	url, err := common.GenerateURL(apcl.URL, "lampFromAdmin", apcl.Https)
	if err != nil {
		return err
	}
	fmt.Println(url)

	// Отправляем GET-запрос на URL
	respBody, err := api.MakeGetRequest(apcl, url, cfg)
	if err != nil {
		return err
	}

	err = json.Unmarshal(respBody, &s)
	if err != nil {
		return err
	}

	return nil
}

// getAllLampMapByID за определенное время для расчта нахждения под узлом
func (s *ResponseStaffHistory) getAllLampMapByID(apcl *api.APIClient, id string, tsFrom string, tsTo string, page string, size string, cfg *config.Config) error {
	// Получаем данные по всем меткам из матадмина
	// Формируем URL запроса для формирования списка меток под узлом

	url, err := common.GenerateURL(apcl.URL, "lampHistoryFromMap", apcl.Https, id, tsFrom, tsTo, page, size)
	if err != nil {
		return err
	}
	fmt.Println(url)

	// Отправляем GET-запрос на URL
	respBody, err := api.MakeGetRequest(apcl, url, cfg)
	if err != nil {
		return err
	}

	err = json.Unmarshal(respBody, &s)
	if err != nil {
		return err
	}

	return nil
}

func CalculationLampForNode(apcl *api.APIClient, node int, tsFrom string, tsTo string, cfg *config.Config) (lampListItem map[int]map[int]*ListItem, err error) {

	log := logger.GetLogger()
	lampAdmin := &ResponseLampAdmin{}
	lampListItem = make(map[int]map[int]*ListItem)
	humanList := &ResponseBodyHumanAdminMP{}

	err = lampAdmin.getAllLampAdmin(apcl, cfg)
	if err != nil {
		log.Error("Ошибка получения данных по меткам из админки: ", slog.String("error", err.Error()))
		return nil, err
	}

	err = humanList.getHumanAdminMP(apcl, cfg)
	if err != nil {
		return nil, err
	}

	type lampTask struct {
		val Body // Используйте правильный тип элемента lampAdmin.Body
	}

	tasks := make(chan lampTask)
	var wg sync.WaitGroup
	numWorkers := 16
	var mu sync.Mutex // Для защиты lampListItem

	worker := func() {
		defer wg.Done()
		lampMap := &ResponseStaffHistory{}
		for task := range tasks {
			val := task.val
			if len(val.HumanNetObjects) > 0 {
				err := lampMap.getAllLampMapByID(apcl, fmt.Sprint(val.SourceNodeAddress), tsFrom, tsTo, "1", "2000", cfg)
				if err != nil {
					log.Error("Ошибка получения данных по меткам из мапа: ", slog.String("error", err.Error()))
				}
				if len(lampMap.Data.List) > 0 {
					fmt.Println(val.SourceNodeAddress)
					i := 0
					for _, valLampMap := range lampMap.Data.List {
						for _, calcNodes := range valLampMap.CalcNodes {
							if calcNodes == node {
								fmt.Println("ID метки: ", val.SourceNodeAddress, " - ID узла: ", node, "Время:", valLampMap.Timestamp)
								mu.Lock()
								if lampListItem[val.SourceNodeAddress] == nil {
									lampListItem[val.SourceNodeAddress] = make(map[int]*ListItem)

								}
								lampListItem[val.SourceNodeAddress][i] = &valLampMap
								for _, human := range humanList.Body {
									if human.HumanNetObjects[0].NetObject.SourceNodeAddress == val.SourceNodeAddress {
										lampListItem[val.SourceNodeAddress][i].Human.PositionName = &human.HumanStates[0].Position.Name
										lampListItem[val.SourceNodeAddress][i].Human.Sector = human.HumanStates[0].Service.Name
									}
								}

								mu.Unlock()
								i++
							}
						}
					}
				}
			}
		}
	}

	// Запуск воркеров
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker()
	}

	// Отправка задач
	for _, val := range lampAdmin.Body {
		tasks <- lampTask{val: val}
	}
	close(tasks)

	wg.Wait()
	return lampListItem, nil
}

func GetNotLoccationStaffBD(bd *db.SQLDatabase, log *slog.Logger) ([]RespStaffNotLocation, error) {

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
	OP := "GetNotLoccationStaffBD"
	var resp []RespStaffNotLocation
	var err error
	// Получаем данные по всем меткам из матадмина
	// Формируем URL для запроса
	sql := `SELECT snl.external_id , snl.tabel, snl."name", snl."timestamp", snl.horizont, snl.strong_node, snl.strong_node_name, snl."object", snl.loc
			FROM info.staff_not_location AS snl`

	rows, err := bd.Query(sql)
	if err != nil {
		log.Error("Ошибка при выборе данных по газам "+OP, "error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var data RespStaffNotLocation
		if err := rows.Scan(&data.ExternalID, &data.Tabel, &data.NameStaff, &data.TimeStamp, &data.Horizont, &data.StrongNode, &data.StrongNodeName, &data.Object, &data.Loc); err != nil {
			log.Error("Ошибка при чтении данных по газам", "error", err)
			return nil, err
		}
		resp = append(resp, data)
	}

	return resp, nil
}

func DivisionLampByObject(lampData []RespStaffNotLocation) map[string][]RespStaffNotLocation {
	lampDataMap := make(map[string][]RespStaffNotLocation)
	for _, val := range lampData {
		lampDataMap[val.Object] = append(lampDataMap[val.Object], val)
	}
	return lampDataMap
}
