package response

type GetMoAndOperationInfoByTimeResponse struct {
	ReturnCode    int               `json:"ReturnCode"`
	ReturnMessage string            `json:"ReturnMessage"`
	ReturnObject  []MoOperationInfo `json:"ReturnObject"`
}

type MoOperationInfo struct {
	MoNumber        string          `json:"MoNumber"`
	MoStatus        string          `json:"MoStatus"`
	ActualStartTime string          `json:"ActualStartTime"`
	ActualEndTime   string          `json:"ActualEndTime"`
	PartNo          string          `json:"PartNo"`
	Flag            *string         `json:"Flag"`
	OperationList   []OperationInfo `json:"OperationList"`
}

type OperationInfo struct {
	OperationID    string          `json:"OperationID"`
	OperationName  string          `json:"OperationName"`
	OperationDesc  string          `json:"OperationDesc"`
	OperationOrder int             `json:"OperationOrder"`
	OperationStdWT float64         `json:"OperationStdWT"`
	QtyPass        int             `json:"QtyPass"`
	QtyNG          int             `json:"QtyNG"`
	QtyScrapped    int             `json:"QtyScrapped"`
	EquipmentList  []EquipmentInfo `json:"EquipmentList"`
}

type EquipmentInfo struct {
	EquipmentCode  string `json:"EquipmentCode"`
	EquipmentDesc  string `json:"EquipmentDesc"`
	EquipmentStdWT string `json:"EquipmentStdWT"`
	QtyPass        int    `json:"QtyPass"`
	QtyNG          int    `json:"QtyNG"`
	QtyScrapped    int    `json:"QtyScrapped"`
}
