package zabbix

import (
	"net/http"
	"time"
)

// ZabbixClient — основной клиент для работы с Zabbix
type ZabbixClient struct {
	baseURL   string
	token     string
	ups_group int
	client    *http.Client
}

// Request — базовая структура запроса к Zabbix API
type Request struct {
	JsonRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
	ID      int         `json:"id"`
	Auth    string      `json:"auth,omitempty"`
}

// Response — базовая структура ответа от Zabbix API
type Response struct {
	Result interface{} `json:"result"`
	Error  *Error      `json:"error,omitempty"`
	ID     int         `json:"id"`
}

// Error — структура ошибки Zabbix API
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

// Host — структура, представляющая хост в Zabbix
type Host struct {
	HostID string `json:"hostid"`
	Name   string `json:"name"`
}

// Item — структура, представляющая элемент данных (item) в Zabbix
type Item struct {
	ItemID string `json:"itemid"`
	Key    string `json:"key_"`
	Value  float64
	Time   time.Time
}

// Trigger — структура, представляющая триггер в Zabbix
type Trigger struct {
	TriggerID string `json:"triggerid"`
	Name      string `json:"description"`
	State     string `json:"state"`
}

type Group struct {
	GroupID int    `json:"groupid"`
	Name    string `json:"name"`
}

// Acknowledgement — структура признака события
type Acknowledgement struct {
	AcknowledgeID string `json:"acknowledgeid"`
	UserID        string `json:"userid"`
	EventID       string `json:"eventid"`
	Clock         string `json:"clock"` // Время признания события (UNIX timestamp)
	Message       string `json:"message"`
	Action        string `json:"action"`
	OldSeverity   string `json:"old_severity"`
	NewSeverity   string `json:"new_severity"`
	SuppressUntil string `json:"suppress_until"` // UNIX timestamp
	TaskID        string `json:"taskid"`
}

// SuppressionData — структура данных подавления события
type SuppressionData struct {
	MaintenanceID string `json:"maintenanceid"`
	SuppressUntil string `json:"suppress_until"` // UNIX timestamp
	UserID        string `json:"userid"`
}

// Tag — структура тегов события
type Tag struct {
	Tag   string `json:"tag"`
	Value string `json:"value"`
}

// Event — главная структура события Zabbix
type Event struct {
	EventID         int               `json:"eventid"`
	Source          string            `json:"source"`
	Object          string            `json:"object"`
	ObjectID        string            `json:"objectid"`
	Clock           string            `json:"clock"`     // Время события (UNIX timestamp)
	NS              string            `json:"ns"`        // Нано-секунды события
	REventID        string            `json:"r_eventid"` // Родительское событие
	RClock          string            `json:"r_clock"`   // Время родственного события
	RNS             string            `json:"r_ns"`      // Нано-секунды родственного события
	CorrelationID   string            `json:"correlationid"`
	UserID          string            `json:"userid"`
	Name            string            `json:"name"`
	Acknowledged    string            `json:"acknowledged"`
	Severity        string            `json:"severity"`
	CauseEventID    string            `json:"cause_eventid"`
	OpData          string            `json:"opdata"`
	Acknowledges    []Acknowledgement `json:"acknowledges"`
	SuppressionData []SuppressionData `json:"suppression_data"`
	Suppressed      string            `json:"suppressed"`
	Tags            []Tag             `json:"tags"`
	ShortName       string
}

type ZabbixVersion struct {
	Version string `json:"result"`
}
