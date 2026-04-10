package response

type GetDefectDataResponse struct {
	ReturnCode    int          `json:"ReturnCode"`
	ReturnMessage string       `json:"ReturnMessage"`
	ReturnObject  []DefectItem `json:"ReturnObject"`
}

type DefectItem struct {
	MoNumber   string      `json:"MoNumber"`
	Operation  string      `json:"Operation"`
	Equipment  string      `json:"Equipment"`
	DefectCode string      `json:"DefectCode"`
	DefectDesc string      `json:"DefectDesc"`
	Qty        int         `json:"Qty"`
	Cause      []CauseInfo `json:"Cause"`
}

type CauseInfo struct {
	CauseCode string `json:"CauseCode"`
	CauseDesc string `json:"CauseDesc"`
	CauseQty  int    `json:"CauseQty"`
}
