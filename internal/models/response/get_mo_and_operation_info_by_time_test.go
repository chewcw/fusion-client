package response

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetMoAndOperationInfoByTimeResponse_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_mo_and_operation_info_by_time.json")
	assert.NoError(t, err)

	var resp GetMoAndOperationInfoByTimeResponse
	err = json.Unmarshal(data, &resp)
	assert.NoError(t, err)
	assert.Equal(t, 0, resp.ReturnCode)
	assert.Len(t, resp.ReturnObject, 1)
	assert.Equal(t, "Running", resp.ReturnObject[0].MoStatus)
}
