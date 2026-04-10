package request

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetWipDataByTime_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_wip_data_by_time.json")
	assert.NoError(t, err)

	var req GetWipDataByTime
	err = json.Unmarshal(data, &req)
	assert.NoError(t, err)
	assert.Equal(t, "", req.OperationName)
}
