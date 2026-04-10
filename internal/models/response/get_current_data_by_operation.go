package response

type GetCurrentDataByOperationResponse struct {
	ReturnCode    int                      `json:"ReturnCode"`
	ReturnMessage string                   `json:"ReturnMessage"`
	ReturnObject  CurrentDataOperationResp `json:"ReturnObject"`
}

type CurrentDataOperationResp struct {
	Operation   string             `json:"Operation"`
	StationList []StationEquipment `json:"StationList"`
}
