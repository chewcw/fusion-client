package response

type GetDataByOperationInsightResponse struct {
	ReturnCode    int                  `json:"ReturnCode"`
	ReturnMessage string               `json:"ReturnMessage"`
	ReturnObject  OperationInsightResp `json:"ReturnObject"`
}

type OperationInsightResp struct {
	Operation   string             `json:"Opration"`
	StationList []StationEquipment `json:"StationList"`
}
