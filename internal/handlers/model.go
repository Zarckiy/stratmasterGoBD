package handlers

import (
	"stratmastergodb/internal/logic/gas"
	"stratmastergodb/internal/logic/staff"
)

type ResponseLampForNode struct {
	Ok   bool                            `json:"ok"`
	Data map[int]map[int]*staff.ListItem `json:"data"`
}
type ResponseGas struct {
	Ok   bool            `json:"ok"`
	Data []gas.GasDataBD `json:"data"`
}
