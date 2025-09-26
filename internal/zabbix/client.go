package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/logger"
	"strconv"
)

type ZabbixAPIClient interface {
	GetZabbixVersion(ctx context.Context) (*ZabbixVersion, error)
	Login(username, password string) error
}

// NewClient — конструктор нового клиента
func NewClient(baseURL string) *ZabbixClient {
	return &ZabbixClient{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

//TODO: использовать версию для формирования запроса если
// в конфиге присвоить версию zabbix в отдельном поле

// Login — метод для авторизации в Zabbix
func (z *ZabbixClient) Login(username, password string, ver string) error {
	var request Request
	nVer, err := common.ParseVersion("6.0.1")
	if err != nil {
		return err
	}

	verssion, err := common.ParseVersion(ver)
	if err != nil {
		return err
	}

	if verssion.GreaterOrEqual(nVer) {
		request = Request{
			JsonRPC: "2.0",
			Method:  "user.login",
			Params: map[string]string{
				"username": username,
				"password": password,
			},
			ID: 1,
		}
	} else {
		request = Request{
			JsonRPC: "2.0",
			Method:  "user.login",
			Params: map[string]string{
				"user":     username,
				"password": password,
			},
			ID: 1,
		}
	}

	response, err := z.sendRequest(request)
	if err != nil {
		return err
	}

	if response.Error != nil {
		return fmt.Errorf("ошибка авторизации: %s (%d)", response.Error.Message, response.Error.Code)
	}

	z.token = response.Result.(string)
	return nil
}

// sendRequest — метод для отправки запроса к Zabbix API
func (z *ZabbixClient) sendRequest(req Request) (*Response, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := z.client.Post(z.baseURL, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response Response
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetHosts — метод для получения списка хостов
func (z *ZabbixClient) GetHosts(ctx context.Context) ([]*Host, error) {
	request := Request{
		JsonRPC: "2.0",
		Method:  "host.get",
		Params: map[string]interface{}{
			"output": "extend",
		},
		ID:   2,
		Auth: z.token,
	}

	response, err := z.sendRequest(request)
	if err != nil {
		return nil, err
	}

	if response.Error != nil {
		return nil, fmt.Errorf("ошибка получения хостов: %s (%d)", response.Error.Message, response.Error.Code)
	}

	rawHosts := response.Result.([]interface{})

	hosts := make([]*Host, len(rawHosts))
	for i, rawHost := range rawHosts {
		hostMap := rawHost.(map[string]interface{})
		host := &Host{
			HostID: hostMap["hostid"].(string),
			Name:   hostMap["name"].(string),
		}
		hosts[i] = host
	}

	return hosts, nil
}

// GetGroups - метод для получения ID группы заданной в конфиге для ИБП
// TODO подготовить конфиг и переписать под использование переменных для фильтра по группам
func (z *ZabbixClient) GetGroups(ctx context.Context) ([]*Group, error) {

	request := Request{
		JsonRPC: "2.0",
		Method:  "hostgroup.get",
		Params: map[string]interface{}{
			"output": "extend",
			"filter": map[string]string{
				"name": "UPS_ILMA",
			},
		},
		ID:   2,
		Auth: z.token,
	}

	response, err := z.sendRequest(request)
	if err != nil {
		return nil, err
	}

	if response.Error != nil {
		return nil, fmt.Errorf("ошибка получения групп: %s (%d)", response.Error.Message, response.Error.Code)
	}

	rawGroups := response.Result.([]interface{})

	groups := make([]*Group, len(rawGroups))
	for i, rawGroup := range rawGroups {
		groupMap := rawGroup.(map[string]interface{})
		groupId, err := strconv.Atoi(groupMap["groupid"].(string))
		if err != nil {
			return nil, err
		}
		group := &Group{
			GroupID: groupId,
			Name:    groupMap["name"].(string),
		}
		groups[i] = group
	}

	return groups, nil
}

// GetProblem метод для получения проблем из Zabbix
// TODO подготовить конфиг и переписать под использование переменных для фильтра по группам
// ID группы необходимо получить из метода GetGroups
func (z *ZabbixClient) GetProblem(ctx context.Context, upsGroup int) ([]*Event, error) {

	log := logger.GetLogger()

	request := Request{
		JsonRPC: "2.0",
		Method:  "problem.get",
		Params: map[string]interface{}{
			"output":     "extend",
			"groupids":   upsGroup,
			"severities": []int{4, 5},
		},
		ID:   2,
		Auth: z.token,
	}

	response, err := z.sendRequest(request)
	if err != nil {

		log.Error("Error", slog.String("при запросе", err.Error()))
	}

	if response.Error != nil {
		return nil, fmt.Errorf("ошибка получения групп: %s (%d)", response.Error.Message, response.Error.Code)
	}

	rawProblems := response.Result.([]interface{})

	problems := make([]*Event, len(rawProblems))
	for i, rawProblem := range rawProblems {
		problemMap := rawProblem.(map[string]interface{})
		eventId, err := strconv.Atoi(problemMap["eventid"].(string))
		if err != nil {
			return nil, err
		}
		shortName, err := common.SetNameUps(problemMap["name"].(string))
		if err != nil {
			log.Error("Error", slog.String("При преоброзовании имени коммутатора", err.Error()))
			shortName = problemMap["name"].(string)
		}
		//TODO заполнить остальные поля структуры Event дополнить саму структуру
		problem := &Event{
			EventID:       eventId,
			Name:          problemMap["name"].(string),
			Source:        problemMap["source"].(string),
			Object:        problemMap["object"].(string),
			ObjectID:      problemMap["objectid"].(string),
			NS:            problemMap["ns"].(string),
			Clock:         problemMap["clock"].(string),
			REventID:      problemMap["r_eventid"].(string),
			RClock:        problemMap["r_clock"].(string),
			RNS:           problemMap["r_ns"].(string),
			CorrelationID: problemMap["correlationid"].(string),
			UserID:        problemMap["userid"].(string),
			ShortName:     shortName,
		}
		problems[i] = problem
	}

	return problems, nil
}

// GetZabbixVersion - метод для получения версии Zabbix
func (z ZabbixClient) GetZabbixVersion(ctx context.Context) (*ZabbixVersion, error) {

	request := Request{
		JsonRPC: "2.0",
		Method:  "apiinfo.version",
		Params:  []string{},
		ID:      1,
	}

	response, err := z.sendRequest(request)
	if err != nil {
		return nil, err
	}

	if response.Error != nil {
		return nil, fmt.Errorf("ошибка получения версии Zabbix: %s (%d)", response.Error.Message, response.Error.Code)
	}

	var zabbixVersion ZabbixVersion

	versionStr, ok := response.Result.(string)

	if !ok {
		return nil, fmt.Errorf("не удалось преобразовать версию Zabbix в строку")
	}

	zabbixVersion.Version = versionStr

	return &zabbixVersion, nil
}

// TODO функция для построения request для запроса в zabbix
func BuildZabbixRequest(token string, params ...string) Request {
	switch params[0] {
	case "login":
		request := Request{
			JsonRPC: "2.0",
			Method:  "user.login",
			Params: map[string]string{
				"username": params[1],
				"password": params[2],
			},
			ID: 1,
		}
		return request
	case "problem":
		request := Request{
			JsonRPC: "2.0",
			Method:  "problem.get",
			Params: map[string]interface{}{
				"output":   "extend",
				"groupids": params[1],
			},
			ID:   2,
			Auth: token,
		}
		return request
	default:
		return Request{
			JsonRPC: "2.0",
			Method:  "",
			Params:  map[string]interface{}{},
			ID:      2,
			Auth:    token,
		}
	}

}
