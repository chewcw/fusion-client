package request

type GetMoAndOperationInfoByTime struct {
	OperationName string `json:"OperationName"`
	StartTime     string `json:"StartTime"`
	EndTime       string `json:"EndTime"`
}
