package response

type APIResponse struct {
	ReturnCode    int         `json:"ReturnCode"`
	ReturnMessage string      `json:"ReturnMessage"`
	ReturnObject  interface{} `json:"ReturnObject"`
}

func (r *APIResponse) IsSuccess() bool {
	return r.ReturnCode == 0
}
