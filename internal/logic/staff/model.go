package staff

import "time"

//json
/*

// {
//     "id": 267432,
//     "created": "2025-01-21T12:39:21.146114Z",
//     "modificated_date": "2025-01-21T15:30:02.011+03:00",
//     "human_id": 5,
//     "first_name": "Андрей",
//     "middle_name": "Юрьевич",
//     "last_name": "Кульбаба",
//     "tabel_number": "1113275",
//     "alias": null,
//     "shift": null,
//     "moving_not_moving": "MOVING",
//     "birthdate": null,
//     "source_node_address": 9048845,
//     "strata_node_address": 660237,
//     "network_object_name": "660237-Кульбаба А.Ю.(1113275)  уч-2",
//     "network_object_id": 35,
//     "sector": "Вент. сбойка 21-ю пл.Четв.",
//     "layer_id": 1,
//     "timestamp": 1737462602011,
//     "battery_voltage": 39,
//     "refresh_rate": 50,
//     "lat": -87.82669524932733,
//     "lng": 38.814566036661084,
//     "alt": 0,
//     "network_object_owner": null,
//     "click_timestamp": 0,
//     "battery_percentage": 70,
//     "loudest_node": 304534,
//     "loudest_node_name": "C766-304534_3п",
//     "type_name": "Луч-4 МС",
//     "surface_underground": "UNDERGROUND",
//     "position": "Unknown Employee Type",
//     "service": "Day",
//     "unread_messages": 0,
//     "rssi": -39,
//     "surfDuration": 6676,
//     "underDuration": 9612,
//     "states": [
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_ASSIGNED",
//             "criticality": 0,
//             "group": "assignment",
//             "create_date": 1737459853578
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_TAGLAMP_CONNECTION_OK",
//             "criticality": 0,
//             "group": "lamp_connection",
//             "create_date": 1737459853579
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_ALARM_OFF",
//             "criticality": 0,
//             "group": "alarm",
//             "create_date": 1737459853579
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_BATTERY_OK",
//             "criticality": 0,
//             "group": "tag_battery",
//             "create_date": 1737459853579
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_MOVING",
//             "criticality": 0,
//             "group": "motion",
//             "create_date": 1737461466948
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "CO_NORMAL",
//             "criticality": 0,
//             "group": "sensor_co",
//             "create_date": 1737459894162
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_VISIT_OK",
//             "criticality": 0,
//             "group": "visit",
//             "create_date": 1737459926134
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "SENSOR_AS_EXPECTED",
//             "criticality": 0,
//             "group": "sensor",
//             "create_date": 1737459927833
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_TOO_MANY",
//             "criticality": 1,
//             "group": "tag_connection",
//             "create_date": 1737460024585
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "TAG_LOCATION_NORMAL_SPEED",
//             "criticality": 0,
//             "group": "moving",
//             "create_date": 1737459937153
//         },
//         {
//             "source_node_address": 9048845,
//             "state": "PEL_CH4_NORMAL",
//             "criticality": 0,
//             "group": "sensor_pel_ch4",
//             "create_date": 1737459967243
//         }
//     ],
//     "last_sens": [
//         {
//             "source_node_address": 9048845,
//             "gas_reading": 0,
//             "sensor_module_type": "sensor_co",
//             "unit_of_measurement": "PPM",
//             "battery_voltage": 39,
//             "battery_percentage": 70,
//             "timestamp": 1737462591209,
//             "alarm_level": 0
//         },
//         {
//             "source_node_address": 9048845,
//             "gas_reading": 0.15,
//             "sensor_module_type": "sensor_pel_ch4",
//             "unit_of_measurement": "%",
//             "battery_voltage": 39,
//             "battery_percentage": 70,
//             "timestamp": 1737462590386,
//             "alarm_level": 0
//         }
//     ],
//     "calc_nodes": [
//         {
//             "address": 304534,
//             "rssi": -39
//         },
//         {
//             "address": 302748,
//             "rssi": -62
//         }
//     ],
//     "shiftDuration": 16288,
//     "shiftExcess": false,
//     "layer_name": "Совмещенный К"
// }

*/

// State представляет состояние узла
type State struct {
	SourceNodeAddress int    `json:"source_node_address"`
	State             string `json:"state"`
	Criticality       int    `json:"criticality"`
	Group             string `json:"group"`
	CreateDate        int64  `json:"create_date"`
}

// LastSens представляет последние данные сенсора
type LastSens struct {
	SourceNodeAddress int     `json:"source_node_address"`
	GasReading        float64 `json:"gas_reading"`
	SensorModuleType  string  `json:"sensor_module_type"`
	UnitOfMeasurement string  `json:"unit_of_measurement"`
	BatteryVoltage    int     `json:"battery_voltage"`
	BatteryPercentage int     `json:"battery_percentage"`
	Timestamp         int64   `json:"timestamp"`
	AlarmLevel        int     `json:"alarm_level"`
}

// CalcNode представляет расчетный узел
type CalcNode struct {
	Address int `json:"address"`
	RSSI    int `json:"rssi"`
}

// Staff представляет данные о сотруднике
type Staff struct {
	ID                 int        `json:"id"`
	Created            time.Time  `json:"created"`
	ModifiedDate       time.Time  `json:"modificated_date"`
	HumanID            int        `json:"human_id"`
	FirstName          string     `json:"first_name"`
	MiddleName         string     `json:"middle_name"`
	LastName           string     `json:"last_name"`
	TabelNumber        string     `json:"tabel_number"`
	Alias              *string    `json:"alias"`
	Shift              *string    `json:"shift"`
	MovingNotMoving    string     `json:"moving_not_moving"`
	Birthdate          *time.Time `json:"birthdate"`
	SourceNodeAddress  int        `json:"source_node_address"`
	StrataNodeAddress  int        `json:"strata_node_address"`
	NetworkObjectName  string     `json:"network_object_name"`
	NetworkObjectID    int        `json:"network_object_id"`
	Sector             string     `json:"sector"`
	LayerID            int        `json:"layer_id"`
	Timestamp          int64      `json:"timestamp"`
	BatteryVoltage     int        `json:"battery_voltage"`
	RefreshRate        int        `json:"refresh_rate"`
	Lat                float64    `json:"lat"`
	Lng                float64    `json:"lng"`
	Alt                int        `json:"alt"`
	NetworkObjectOwner *string    `json:"network_object_owner"`
	ClickTimestamp     int64      `json:"click_timestamp"`
	BatteryPercentage  int        `json:"battery_percentage"`
	LoudestNode        int        `json:"loudest_node"`
	LoudestNodeName    string     `json:"loudest_node_name"`
	TypeName           string     `json:"type_name"`
	SurfaceUnderground string     `json:"surface_underground"`
	Position           string     `json:"position"`
	Service            string     `json:"service"`
	UnreadMessages     int        `json:"unread_messages"`
	RSSI               int        `json:"rssi"`
	SurfDuration       int        `json:"surfDuration"`
	UnderDuration      int        `json:"underDuration"`
	States             []State    `json:"states"`
	LastSens           []LastSens `json:"last_sens"`
	CalcNodes          []CalcNode `json:"calc_nodes"`
	ShiftDuration      int        `json:"shiftDuration"`
	ShiftExcess        bool       `json:"shiftExcess"`
	LayerName          string     `json:"layer_name"`
}

type RespStaff struct {
	Name string
	Ok   bool
	Data []Staff
}

type StaffForDB struct {
	Name string
	Data []Staff
}

type LampAdmin struct {
	SourceNodeAddress int `json:"source_node_address"`
}

//структура для API мониторинга данные из БД stratmaster (на выход)
type RespStaffNotLocation struct {
	ExternalID     int    `json:"external_id"`      // ID метки
	Tabel          string `json:"tabel"`            // Табельный номер
	NameStaff      string `json:"name"`             // ФИО сотрудника
	TimeStamp      int64  `json:"timestamp"`        // Время последнего обновления метки
	Horizont       string `json:"horizont"`         // Горизонт
	StrongNode     int    `json:"strong_node"`      // Сильнейший узел
	StrongNodeName string `json:"strong_node_name"` // Имя сильнейшего узла
	Object         string `json:"object"`           // Имя объекта
	Loc            string `json:"loc"`              //Участок
}

//Используется для формирования данных в эксель
type StaffNotLocForExel struct {
	Id                int
	Name              string
	ExternalId        int64
	LastHardbitInt    int64
	LastHardbitString string
	Horizont          string
	Loc               string
}

type StaffOfNodeForExel struct {
	Id           int
	LampID       int64  // ID метки
	LayerName    string // Имя слоя
	Name         string // ФИО сотрудника
	Tabel        string // Табельный номер
	DateString   string // Дата в виде строки
	DateInt      int64  // Дата в виде int64
	NodeName     string // Имя узла
	Specific     string // Специфика ?
	PositionName string // Имя должности
	Service      string // подразделение / служба
}
