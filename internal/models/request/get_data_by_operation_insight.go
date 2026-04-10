package request

type GetDataByOperationInsight struct {
	OperationName string `json:"OperationName"`
	StartTime     string `json:"StartTime"`
	EndTime       string `json:"EndTime"`
}
