package response

type GetWipDataByTimeResponse struct {
	ReturnCode    int           `json:"ReturnCode"`
	ReturnMessage string        `json:"ReturnMessage"`
	ReturnObject  []WipDataItem `json:"ReturnObject"`
}

type WipDataItem struct {
	MoNumber         string  `json:"MoNumber"`
	OperationName    string  `json:"OperationName"`
	OperationID      string  `json:"OperationID"`
	OperationDesc    *string `json:"OperationDesc"`
	PartNumber       string  `json:"PartNumber"`
	CheckedInQty     int     `json:"CheckedInQty"`
	QtyPass          int     `json:"QtyPass"`
	QtyNG            int     `json:"QtyNG"`
	TotalDefectQty   int     `json:"TotalDefectQty"`
	TotalScrappedQty int     `json:"TotalScrappedQty"`
	ReworkQty        int     `json:"ReworkQty"`
	ReworkQtyPass    int     `json:"ReworkQtyPass"`
	ReworkQtyNG      int     `json:"ReworkQtyNG"`
	RemainingWT      int     `json:"RemainingWT"`
	EstimatedWT      *string `json:"EstimatedWT"`
	ScheduleOrder    int     `json:"ScheduleOrder"`
}
