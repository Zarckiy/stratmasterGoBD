package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// NewClient — конструктор нового клиента
func NewClient(baseURL string) *ZabbixClient {
	return &ZabbixClient{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

//TODO: написать проверу версии zabbix
// в конфиге присвоить версию zabbix в отдельном поле

// Login — метод для авторизации в Zabbix
func (z *ZabbixClient) Login(username, password string) error {
	request := Request{
		JsonRPC: "2.0",
		Method:  "user.login",
		Params: map[string]string{
			"username": username,
			"password": password,
		},
		ID: 1,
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
func (z *ZabbixClient) GetProblem(ctx context.Context) ([]*Event, error) {

	request := Request{
		JsonRPC: "2.0",
		Method:  "problem.get",
		Params: map[string]interface{}{
			"output": "extend",

			"groupids":   "26",
			"triggerids": []string{"24361"},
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

	rawProblems := response.Result.([]interface{})

	problems := make([]*Event, len(rawProblems))
	for i, rawProblem := range rawProblems {
		problemMap := rawProblem.(map[string]interface{})
		eventId, err := strconv.Atoi(problemMap["eventid"].(string))
		if err != nil {
			return nil, err
		}
		problem := &Event{
			EventID: eventId,
			Name:    problemMap["name"].(string),
		}
		problems[i] = problem
	}

	return problems, nil
}

// TODO дописать метод
func (z ZabbixClient) GetZabbixVersion(ctx context.Context) (*ZabbixVersion, error) {
	return nil, nil
}
