package request

type GetDefectData struct {
	OperationName string `json:"OperationName"`
	StartTime     string `json:"StartTime"`
	EndTime       string `json:"EndTime"`
}
