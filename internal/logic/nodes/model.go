package nodes

///------------------из map
/*
// {
// 	"point": {
// 		"lat": 38.816204,
// 		"lon": -87.815555,
// 		"alt": 0
// 	},
// 	"id": 2683,
// 	"source_node_address": 19263,
// 	"strata_source_node_address": 19263,
// 	"name": "C224 19263",
// 	"net_object_dict_name": "Узел С",
// 	"layer_id": 1,
// 	"layer_name": "Общий",
// 	"net_object_type": "POINT_C",
// 	"sector_name": "СОШ гор. 20",
// 	"surface_underground": "UNDERGROUND",
// 	"states": [
// 		{
// 			"source_node_address": 19263,
// 			"state": "NODE_HB_BATTERY_OK",
// 			"criticality": 0,
// 			"group": "node_battery",
// 			"create_date": 1737008741888
// 		},
// 		{
// 			"source_node_address": 19263,
// 			"state": "NODE_HB_VERSION_OK",
// 			"criticality": 0,
// 			"group": "version",
// 			"create_date": 1737008741890
// 		},
// 		{
// 			"source_node_address": 19263,
// 			"state": "NODE_HB_TOO_FEW",
// 			"criticality": 1,
// 			"group": "node_connection",
// 			"create_date": 1737358375745
// 		}
// 	],
// 	"last_data": {
// 		"source_node_address": 19263,
// 		"bat_vol": 57,
// 		"bat_perc": 77,
// 		"root_node_address": 48278,
// 		"routing_hops_count": 9,
// 		"timing_hops_count": 9,
// 		"routing_parent": 16521,
// 		"timing_parent": 16521,
// 		"parent_rssi": -65,
// 		"heartbeat": 1737358375000,
// 		"cc1110_version_number": "1.4.3",
// 		"pic_version_number": "2.1.1"
// 	},
// 	"last_sens": null
// },
*/

// из админки
/*
// {
// 	"id": 2,
// 	"createdDate": "2024-08-14T10:01:16.509732Z",
// 	"modificatedDate": "2024-08-14T10:01:16.509732Z",
// 	"ip": "",
// 	"name": "New POINT_C #30097",
// 	"port": "0",
// 	"sourceNodeAddress": 30097,
// 	"status": "",
// 	"sector": "",
// 	"strataSourceNodeAddress": 30097,
// 	"mapNetObj": [
// 		{
// 			"id": 15,
// 			"createdDate": "2024-08-14T11:30:46.774477Z",
// 			"modificatedDate": "2024-08-14T11:30:46.774477Z",
// 			"dateFrom": "2024-08-14T11:30:46.774477Z",
// 			"dateTo": null,
// 			"point": {
// 				"type": "",
// 				"coordinates": null
// 			},
// 			"surfaceUnderground": "UNDERGROUND",
// 			"networkObjectId": 2
// 		}
// 	],
// 	"networkObjectState": [
// 		{
// 			"id": 3,
// 			"createdDate": "2024-08-14T10:01:16.510609Z",
// 			"modificatedDate": "2024-08-14T10:01:16.510609Z",
// 			"dateFrom": "2024-08-14T10:01:16.510609Z",
// 			"dateTo": null,
// 			"objectType": "POINT_C",
// 			"networkObjectType": {
// 				"id": 4,
// 				"createdDate": "2024-05-31T15:46:52.649218Z",
// 				"modificatedDate": "2024-08-29T10:12:59.926803Z",
// 				"batHa": 65,
// 				"batLa": 47,
// 				"batMax": 65,
// 				"batMin": 32,
// 				"conf": false,
// 				"hb": true,
// 				"locat": false,
// 				"msg": true,
// 				"mustBeMaster": null,
// 				"name": "Узел С",
// 				"code": "node_c",
// 				"lostPeriods": 4,
// 				"initialRefreshRate": 300,
// 				"isMotionSensorEnabled": false,
// 				"hasSensors": false,
// 				"sensors": null
// 			}
// 		}
// 	],
// 	"humanNetObjects": [],
// 	"equipmentNetObject": []
// },
*/

// Response представляет весь ответ JSON для узлов
type ResponseNode struct {
	Name string
	OK   bool       `json:"ok"`
	Data []DataItem `json:"data"`
}

// Point представляет географическую точку для узлов
type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
	Alt int     `json:"alt"`
}

// State представляет состояние объекта для узлов
type State struct {
	SourceNodeAddress int    `json:"source_node_address"`
	State             string `json:"state"`
	Criticality       int    `json:"criticality"`
	Group             string `json:"group"`
	CreateDate        int64  `json:"create_date"`
}

// LastData представляет последние данные объекта для узлов
type LastData struct {
	SourceNodeAddress int    `json:"source_node_address"`
	BatteryVoltage    int    `json:"bat_vol"`
	BatteryPercent    int    `json:"bat_perc"`
	RootNodeAddress   int    `json:"root_node_address"`
	RoutingHopsCount  int    `json:"routing_hops_count"`
	TimingHopsCount   int    `json:"timing_hops_count"`
	RoutingParent     int    `json:"routing_parent"`
	TimingParent      int    `json:"timing_parent"`
	ParentRSSI        int    `json:"parent_rssi"`
	Heartbeat         int64  `json:"heartbeat"`
	CC1110Version     string `json:"cc1110_version_number"`
	PICVersion        string `json:"pic_version_number"`
}

// DataItem представляет отдельный элемент данных для узлов
type DataItem struct {
	Points                     Point       `json:"point"`
	Id                         int         `json:"id"`
	Source_node_address        int         `json:"source_node_address"`
	Strata_source_node_address int         `json:"strata_source_node_address"`
	Name                       string      `json:"name"`
	Net_object_dict_name       string      `json:"net_object_dict_name"`
	Layer_id                   int         `json:"layer_id"`
	Layer_name                 string      `json:"layer_name"`
	Net_object_type            string      `json:"net_object_type"`
	Sector_name                string      `json:"sector_name"`
	Surface_underground        string      `json:"surface_underground"`
	States                     []State     `json:"states"`
	LastData                   LastData    `json:"last_data"`
	Last_sens                  *[]LastSens `json:"last_sens"`
}
type LastSens struct {
	Alarm_level         int     `json:"alarm_level"`
	Battery_percentage  int     `json:"battery_percentage"`
	Battery_voltage     int     `json:"battery_voltage"`
	Gas_reading         float64 `json:"gas_reading"`
	Sensor_module_type  string  `json:"string sensor_module_type"`
	Source_node_address int     `json:"source_node_address"`
	Timestamp           int     `json:"timestamp"`
	Unit_of_measurement string  `json:"unit_of_measurement"`
}

type NodeC struct {
	SourceNodeAddress       int    `db:"source_node_address"` //ид узла
	BatteryVoltage          int    //заряд батареи в вольтах
	BatteryPercent          int    //заряд батареи в процентах
	RootNodeAddress         int    //ид корневого узла
	RoutingHopsCount        int    //количество прыжков маршрутизации
	TimingHopsCount         int    //количество прыжков синхронизации
	RoutingParent           int    //ид родительского узла маршрутизации
	TimingParent            int    //ид родительского узла синхронизации
	ParentRSSI              int    //RSSI родительского узла
	Heartbeat               int64  //время последнего пинга
	CC1110Version           string //версия CC1110
	PICVersion              string //версия PIC
	Id                      int    //ид узла
	StrataSourceNodeAddress int    //ид узла по версии Strata
	Name                    string //имя узла
	Net_object_dict_name    string //название объекта сети
	Layer_id                int    //ид слоя
	Layer_name              string //	название слоя
	Net_object_type         string //тип объекта сети
	Sector_name             string //название сектора
	Surface_underground     string //поверхность/подземный
}
type NodeA struct {
	SourceNodeAddress       int    //ид узла
	BatteryVoltage          int    //заряд батареи в вольтах
	BatteryPercent          int    //заряд батареи в процентах
	RootNodeAddress         int    //ид корневого узла
	RoutingHopsCount        int    //количество прыжков маршрутизации
	TimingHopsCount         int    //количество прыжков синхронизации
	RoutingParent           int    //ид родительского узла маршрутизации
	TimingParent            int    //ид родительского узла синхронизации
	ParentRSSI              int    //RSSI родительского узла
	Heartbeat               int64  //время последнего пинга
	CC1110Version           string //версия CC1110
	PICVersion              string //версия PIC
	Id                      int    //ид узла
	StrataSourceNodeAddress int    //ид узла по версии Strata
	Name                    string //имя узла
	Net_object_dict_name    string //название объекта сети
	Layer_id                int    //ид слоя
	Layer_name              string //	название слоя
	Net_object_type         string //тип объекта сети
	Sector_name             string //название сектора
	Surface_underground     string //поверхность/подземный
}
type Nodes struct {
	NodeA       []NodeA
	NodeC       []NodeC
	NotWorkingA []NodeA
	NotWorkingC []NodeC
	AforC       map[int]*AforNodes
	NodeCBat    []NodeC
	NodeCBat25  []NodeC
	RelocationC []NodeC
}

type ChildNodes struct {
	SourceNodeAddress int   //ид узла ребенка
	Heartbeat         int64 //время последнего пинга
	ParentRSSI        int   //RSSI родительского узла
	RoutingParent     int   //ид родительского узла маршрутизации
}

type AforNodes struct {
	Name  string       //имя узла
	Child []ChildNodes //дети узла
}

type ResponseNodeNow struct {
	Ok   bool              `json:"ok"`
	Data map[string]*Nodes `json:"data"`
}

type BatForExel struct {
	Id          int
	Voltage     int
	SoursAdress int32
	Horizont    string
	Loc         string
}

type NodeNotWorkForExel struct {
	Id                int
	SourceNodeAddress int64
	NodeName          string
	LastHardbitString string
	LastHardbitInt    int64
	Horizont          string
	Loc               string
}

type NodeBatsForExel struct {
	Id                int
	SourceNodeAddress int64
	FirstDataInt      int64
	FirstDataString   string
	BatVolFirst       int
	SecondDateInt     int64
	SecondDateString  string
	BatVolSecond      int
	NotWorkTime       int64
	Object            string
	CalcDateInt       int64
	CalcDateString    string
	Note              string
}
