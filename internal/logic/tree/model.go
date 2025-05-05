package tree

type NodeData struct {
	Ok   bool   `json:"ok"`
	Data []Node `json:"data"`
}

type Node struct {
	Self   Coordinates `json:"self"`
	Parent Coordinates `json:"parent"`
	RSSI   int         `json:"rssi"`
	Hops   int         `json:"hops"`
}

type Coordinates struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Alt     int     `json:"alt"`
	SNA     int     `json:"sna"`
	LayerID int     `json:"layer_id"`
}

type ResponseNodeTree struct {
	Ok   bool         `json:"ok"`
	Data []NodeTreeDB `json:"data"`
}
type NodeTreeDB struct {
	ExternalID    int
	IDParrent     int
	SelfLayerID   int
	ParentLayerID int
	RSSI          int
	Hops          int
	Timestamp     int
	ObjectName    string
}
