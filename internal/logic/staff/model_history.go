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
	ID          int    `json:"id"`
	Name        string `json:"name"`
	TabelNumber string `json:"tabel_number"`
}

type LocalLocation struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z int     `json:"z"`
}
