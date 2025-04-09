package staff

type ResponseLampAdmin struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Body       []Body `json:"body"`
}

type Body struct {
	ID                      int                  `json:"id"`
	CreatedDate             string               `json:"createdDate"`
	ModificatedDate         string               `json:"modificatedDate"`
	IP                      string               `json:"ip"`
	Name                    string               `json:"name"`
	Port                    string               `json:"port"`
	SourceNodeAddress       int                  `json:"sourceNodeAddress"`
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
	Point              Point   `json:"point"`
	SurfaceUnderground string  `json:"surfaceUnderground"`
	NetworkObjectID    int     `json:"networkObjectId"`
}

type Point struct {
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
	ID                    int     `json:"id"`
	CreatedDate           string  `json:"createdDate"`
	ModificatedDate       string  `json:"modificatedDate"`
	BatHa                 int     `json:"batHa"`
	BatLa                 int     `json:"batLa"`
	BatMax                int     `json:"batMax"`
	BatMin                int     `json:"batMin"`
	Conf                  bool    `json:"conf"`
	Hb                    bool    `json:"hb"`
	Locat                 bool    `json:"locat"`
	Msg                   bool    `json:"msg"`
	MustBeMaster          *string `json:"mustBeMaster"`
	Name                  string  `json:"name"`
	Code                  string  `json:"code"`
	LostPeriods           int     `json:"lostPeriods"`
	InitialRefreshRate    int     `json:"initialRefreshRate"`
	IsMotionSensorEnabled bool    `json:"isMotionSensorEnabled"`
	HasSensors            bool    `json:"hasSensors"`
	Sensors               *string `json:"sensors"`
}
