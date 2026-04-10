package response

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetWipDataByTimeResponse_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_wip_data_by_time.json")
	assert.NoError(t, err)

	var resp GetWipDataByTimeResponse
	err = json.Unmarshal(data, &resp)
	assert.NoError(t, err)
	assert.Equal(t, 0, resp.ReturnCode)
	assert.Len(t, resp.ReturnObject, 1)
	assert.Equal(t, "5101-202512002", resp.ReturnObject[0].MoNumber)
}
