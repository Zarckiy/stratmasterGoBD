package nodes

import "database/sql"

type RespNodeAdmin struct {
	Name string          `json:"name"`
	Ok   string          `json:"message"`
	Data []NodesAdminAPI `json:"body"`
}

type NodesAdminAPI struct {
	ID                      int                  `json:"id"`
	CreatedDate             string               `json:"createdDate" db:"created_date"`
	ModificatedDate         string               `json:"modificatedDate"`
	IP                      string               `json:"ip"`
	Name                    string               `json:"name"`
	Port                    string               `json:"port"`
	SourceNodeAddress       int                  `json:"sourceNodeAddress" db:"source_node_address"`
	Status                  string               `json:"status"`
	Sector                  string               `json:"sector"`
	StrataSourceNodeAddress int                  `json:"strataSourceNodeAddress"`
	MapNetObj               []MapNetObj          `json:"mapNetObj"`
	NetworkObjectState      []NetworkObjectState `json:"networkObjectState"`
	HumanNetObjects         []interface{}        `json:"humanNetObjects"`
	EquipmentNetObject      []interface{}        `json:"equipmentNetObject"`
}

type MapNetObj struct {
	ID                 int     `json:"id"`
	CreatedDate        string  `json:"createdDate"`
	ModificatedDate    string  `json:"modificatedDate"`
	DateFrom           string  `json:"dateFrom"`
	DateTo             *string `json:"dateTo"`
	GeoPoint           Point   `json:"point"`
	SurfaceUnderground string  `json:"surfaceUnderground"`
	NetworkObjectID    int     `json:"networkObjectId"`
}

type GeoPoint struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates"`
}

type NetworkObjectState struct {
	ID                int               `json:"id"`
	CreatedDate       string            `json:"createdDate"`
	ModificatedDate   string            `json:"modificatedDate"`
	DateFrom          string            `json:"dateFrom"`
	DateTo            *string           `json:"dateTo"`
	ObjectType        string            `json:"objectType"`
	NetworkObjectType NetworkObjectType `json:"networkObjectType"`
}

type NetworkObjectType struct {
	ID                    int         `json:"id"`
	CreatedDate           string      `json:"createdDate"`
	ModificatedDate       string      `json:"modificatedDate"`
	BatHa                 int         `json:"batHa"`
	BatLa                 int         `json:"batLa"`
	BatMax                int         `json:"batMax"`
	BatMin                int         `json:"batMin"`
	Conf                  bool        `json:"conf"`
	Hb                    bool        `json:"hb"`
	Locat                 bool        `json:"locat"`
	Msg                   bool        `json:"msg"`
	MustBeMaster          *string     `json:"mustBeMaster"`
	Name                  string      `json:"name"`
	Code                  string      `json:"code"`
	LostPeriods           int         `json:"lostPeriods"`
	InitialRefreshRate    int         `json:"initialRefreshRate"`
	IsMotionSensorEnabled bool        `json:"isMotionSensorEnabled"`
	HasSensors            bool        `json:"hasSensors"`
	Sensors               interface{} `json:"sensors"`
}

type NodesAdminDBBat struct {
	SourceNodeAddress int            `db:"source_node_address"`
	FirstDate         sql.NullInt64  `db:"first_date"`
	BatVolFirst       sql.NullInt64  `db:"bat_valot_first"`
	CalcDate          sql.NullInt64  `db:"calc_date"`
	NotWorkTime       sql.NullInt64  `db:"not_work_time"`
	BatVolSecond      sql.NullInt64  `db:"bat_valot_second"`
	SecondDate        sql.NullInt64  `db:"second_date"`
	MineName          sql.NullString `db:"mine_name"`
	Note              sql.NullString `db:"note"`
}
