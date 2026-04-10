package response

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCurrentDataByOperationResponse_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_current_data_by_operation.json")
	assert.NoError(t, err)

	var resp GetCurrentDataByOperationResponse
	err = json.Unmarshal(data, &resp)
	assert.NoError(t, err)
	assert.Equal(t, 0, resp.ReturnCode)
	assert.Equal(t, "OK", resp.ReturnMessage)
	assert.Equal(t, "Assembly", resp.ReturnObject.Operation)
	assert.Len(t, resp.ReturnObject.StationList, 1)
	assert.Equal(t, "RFA-500-01", resp.ReturnObject.StationList[0].EquipmentCode)
}
