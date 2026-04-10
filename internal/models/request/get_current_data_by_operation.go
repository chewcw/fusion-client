package request

type GetCurrentDataByOperation struct {
	OperationName string `json:"OperationName"`
	StartTime     string `json:"StartTime"`
	EndTime       string `json:"EndTime"`
}
