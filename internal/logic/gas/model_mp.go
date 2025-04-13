package gas

// ResponseGasData представляет корневую структуру ответа
type ResponseGasData struct {
	Ok   bool `json:"ok"`
	Data struct {
		Data       []GasData `json:"data"`
		TotalCount int       `json:"totalCount"`
	} `json:"data"`
}

// GasData представляет данные о газовом сенсоре
type GasData struct {
	SourceNodeAddress       int64   `json:"sourceNodeAddress"`
	CreateDate              string  `json:"createDate"`
	GasReading              float32 `json:"gasReading"`
	SensorModuleType        string  `json:"sensorModuleType"`
	UnitOfMeasurement       string  `json:"unitOfMeasurement"`
	BatteryVoltage          int     `json:"batteryVoltage"`
	ExternalVoltage         int     `json:"externalVoltage"`
	Longitude               float64 `json:"longitude"`
	Latitude                float64 `json:"latitude"`
	LayerID                 int     `json:"layerId"`
	ExternalBattery         int     `json:"externalBattery"`
	BatteryPercentage       int     `json:"batteryPercentage"`
	Timestamp               int64   `json:"timestamp"`
	ObjectType              string  `json:"objectType"`
	NetObjectType           string  `json:"netObjectType"`
	NetObjectName           string  `json:"netObjectName"`
	AlarmType               string  `json:"alarm_type"`
	SensorType              string  `json:"sensor_type"`
	StrataSourceNodeAddress int64   `json:"strataSourceNodeAddress"`
	AlarmLevel              int     `json:"alarm_level"`
	States                  []State `json:"states"`
	ID                      string  `json:"id"`
	LayerName               string  `json:"layer_name"`
}

// State представляет состояние сенсора
type State struct {
	SourceNodeAddress int64  `json:"source_node_address"`
	State             string `json:"state"`
	Criticality       int    `json:"criticality"`
	Group             string `json:"group"`
	CreateDate        int64  `json:"create_date"`
}
