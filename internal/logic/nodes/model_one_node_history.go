package nodes

import "time"

// NodeHistory представляет историю одного узла
type NodeHistory struct {
	EventDate                          time.Time `json:"eventDate"`
	SequenceNumber                     int       `json:"sequenceNumber"`
	CommunicationNodeBatteryVoltage    int       `json:"communicationNodeBatteryVoltage"`
	SourceNodeAddress                  int       `json:"sourceNodeAddress"`
	SourceNodeRoutingRootAddress       int       `json:"sourceNodeRoutingRootAddress"`
	SourceNodeRoutingParentAddress     int       `json:"sourceNodeRoutingParentAddress"`
	RoutingParentNodeRSSI              int       `json:"routingParentNodeRSSI"`
	NeighborTableFull                  int       `json:"neighborTableFull"`
	NeighborTableCount                 int       `json:"neighborTableCount"`
	CurrentNumberHopsToRoutingRootNode int       `json:"currentNumberHopsToRoutingRootNode"`
	SourceNodeTimingRootAddress        int       `json:"sourceNodeTimingRootAddress"`
	SourceNodeTimingParentAddress      int       `json:"sourceNodeTimingParentAddress"`
	TimingParentNodeRSSI               int       `json:"timingParentNodeRSSI"`
	CurrentNumberHopsToTimingRootNode  int       `json:"currentNumberHopsToTimingRootNode"`
	LostRoutingParents                 int       `json:"lostRoutingParents"`
	LostTimingParents                  int       `json:"lostTimingParents"`
	RoutingChangeParents               int       `json:"routingChangeParents"`
	TimingChangeParents                int       `json:"timingChangeParents"`
	RoutingParentAboveRSSI             int       `json:"routingParentAboveRSSI"`
	TimingParentAboveRSSI              int       `json:"timingParentAboveRSSI"`
	QueueOverflowCount                 int       `json:"queueOverflowCount"`
	NetEntryCount                      int       `json:"netEntryCount"`
	MinimumNumberOfIdleSlots           int       `json:"minimumNumberOfIdleSlots"`
	ListenDuringTransmit               int       `json:"listenDuringTransmit"`
	NetEntryReason                     int       `json:"netEntryReason"`
	GrandparentBlocked                 int       `json:"grandparentBlocked"`
	ParentTimeoutExpired               int       `json:"parentTimeoutExpired"`
	CycleDetection                     int       `json:"cycleDetection"`
	NoIdleSlots                        int       `json:"noIdleSlots"`
	CC1110VersionNumber                string    `json:"cc1110VersionNumber"`
	PICVersionNumber                   string    `json:"picversionNumber"`
	NumberOfHeartbeatsSinceLastReset   int       `json:"numberOfHeartbeatsSinceLastReset"`
	LayerID                            int       `json:"layerId"`
	Lat                                float64   `json:"lat"`
	Lng                                float64   `json:"lng"`
	Alt                                float64   `json:"alt"`
	BatteryPercentage                  int       `json:"batteryPercentage"`
	States                             []string  `json:"states"`
	InsDt                              string    `json:"insDt"`
	PacketSequenceNumber               int       `json:"packetSequenceNumber"`
	RSSIDistance                       int       `json:"rssiDistance"`
	ParentLatitude                     float64   `json:"ParentLatitude"`
	ParentLongitude                    float64   `json:"parentLongitude"`
	ParentAltitude                     float64   `json:"parentAltitude"`
	MapDistance                        float64   `json:"mapDistance"`
	ParentLayerID                      int       `json:"parentLayerId"`
	ParentTimingLayerID                int       `json:"parentTimingLayerId"`
	ParentTimingLatitude               float64   `json:"parentTimingLatitude"`
	ParentTimingLongitude              float64   `json:"parentTimingLongitude"`
	ParentTimingAltitude               float64   `json:"parentTimingAltitude"`
	EventDateTS                        int64     `json:"eventDateTS"`
}

// NodeHistoryResponse представляет ответ с историей узла
type NodeHistoryResponse struct {
	Ok   bool            `json:"ok"`
	Data NodeHistoryData `json:"data"`
}

// NodeHistoryData представляет данные истории узла
type NodeHistoryData struct {
	List         []NodeHistory `json:"list"`
	TotalRecords int           `json:"total_records"`
}
