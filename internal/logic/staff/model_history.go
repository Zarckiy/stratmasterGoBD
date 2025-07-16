package staff

type ResponseStaffHistory struct {
	Ok   bool `json:"ok"`
	Data Data `json:"data"`
}

type Data struct {
	List         []ListItem `json:"list"`
	TotalRecords int        `json:"total_records"`
}

type ListItem struct {
	Alarm              int           `json:"alarm"`
	Layer              Layer         `json:"layer"`
	BatteryVoltage     int           `json:"battery_voltage"`
	BatteryPercentage  int           `json:"battery_percentage"`
	Moving             int           `json:"moving"`
	Point              Location      `json:"point"`
	Sna                int           `json:"sna"`
	StrataSna          int           `json:"strata_sna"`
	RussoPoint         Location      `json:"russo_point"`
	Timestamp          int64         `json:"timestmap"`
	LoudestNodeName    string        `json:"loudest_node_name"`
	SectorName         string        `json:"sector_name"`
	MessageType        string        `json:"message_type"`
	ObjectID           int           `json:"object_id"`
	ObjectType         int           `json:"object_type"`
	ObjectName         string        `json:"object_name"`
	CalcNodes          []int         `json:"calc_nodes"`
	SurfaceUnderground string        `json:"surface_underground"`
	Nodes              []Node        `json:"nodes"`
	Human              Human         `json:"human"`
	LocalLocation      LocalLocation `json:"local_location"`
	NetObjectName      string        `json:"netobject_name"`
}

type Layer struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	IsShared bool   `json:"isShared"`
	MineID   int    `json:"mineId"`
}

type Location struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
	Alt int     `json:"alt"`
}

type Node struct {
	ID   int `json:"id"`
	RSSI int `json:"rssi"`
}

type Human struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	TabelNumber  string  `json:"tabel_number"`
	PositionName *string `json:"position_name"`
	Sector       string  `json:"sector"`
}

type LocalLocation struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z int     `json:"z"`
}

// структура для получения списка сотрудников
// используется для присвоения должности струднику при формировании отчета о положении работников под определенным узлом
// Структура для всего ответа
type ResponseBodyHumanAdminMP struct {
	StatusCode   int         `json:"statusCode"`
	Message      string      `json:"message"`
	Body         []HumanBody `json:"body"`  // массив массивов HumanBody
	Count        int         `json:"count"` // количество HumanBody
	InternalCode string      `json:"internalCode"`
}
type NetObject struct {
	ID                      int    `json:"id"`
	CreatedDate             string `json:"createdDate"`
	ModificatedDate         string `json:"modificatedDate"`
	IP                      string `json:"ip"`
	Name                    string `json:"name"`
	Port                    int    `json:"port"`
	SourceNodeAddress       int    `json:"sourceNodeAddress"`
	Status                  string `json:"status"`
	Sector                  string `json:"sector"`
	StrataSourceNodeAddress int    `json:"strataSourceNodeAddress"`
}

type HumanNetObject struct {
	ID              int       `json:"id"`
	CreatedDate     string    `json:"createdDate"`
	ModificatedDate string    `json:"modificatedDate"`
	DateFrom        string    `json:"dateFrom"`
	DateTo          *string   `json:"dateTo"`
	NetObject       NetObject `json:"netObject"`
}

type Service struct {
	ID          int     `json:"id"`
	DateFrom    string  `json:"dateFrom"`
	DateTo      *string `json:"dateTo"`
	Description *string `json:"description"`
	Ident       *string `json:"ident"`
	Name        string  `json:"name"`
	ParentID    *int    `json:"parentId"`
}

type Position struct {
	ID          int     `json:"id"`
	DateFrom    string  `json:"dateFrom"`
	DateTo      *string `json:"dateTo"`
	Description *string `json:"description"`
	Ident       *string `json:"ident"`
	Name        string  `json:"name"`
}

type HumanState struct {
	ID              int      `json:"id"`
	CreatedDate     string   `json:"createdDate"`
	ModificatedDate string   `json:"modificatedDate"`
	DateFrom        string   `json:"dateFrom"`
	DateTo          *string  `json:"dateTo"`
	Service         Service  `json:"service"`
	Position        Position `json:"position"`
}

type HumanBody struct {
	ID              int              `json:"id"`
	CreatedDate     string           `json:"createdDate"`
	ModificatedDate string           `json:"modificatedDate"`
	Alias           *string          `json:"alias"`
	Birthdate       *string          `json:"birthdate"`
	FirstName       string           `json:"firstName"`
	LastName        string           `json:"lastName"`
	MiddleName      string           `json:"middleName"`
	Shift           *string          `json:"shift"`
	TableNumber     string           `json:"tableNumber"`
	HumanNetObjects []HumanNetObject `json:"humanNetObjects"`
	HumanStates     []HumanState     `json:"humanStates"`
}

// структура для разбора ответа от сервера
// возможно в дальнейшем справят
type ResponseBodyHumanAdminMPRaw struct {
	StatusCode   int           `json:"statusCode"`
	Message      string        `json:"message"`
	Body         []interface{} `json:"body"` // массив: сначала [][]HumanBody, потом число
	InternalCode string        `json:"internalCode"`
}
