package gas

type GasDataBD struct {
	ExternalID int64
	Timestamp  int64
	NameStaff  string
	TypeGas    string
	Value      float32
	NodeID     string // должно быть ID узла но API не отдает это значение взят временно Имя горизонта
	ObjectName string
}

type GasDataForExel struct {
	Id              int
	ExternalID      int64
	TimeStampString string
	NameStaff       string
	TypeGas         string
	Value           float32
	NodeID          string // должно быть ID узла но API не отдает это значение взят временно Имя горизонта

}
