package request

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetMoAndOperationInfoByTime_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_mo_and_operation_info_by_time.json")
	assert.NoError(t, err)

	var req GetMoAndOperationInfoByTime
	err = json.Unmarshal(data, &req)
	assert.NoError(t, err)
	assert.Equal(t, "", req.OperationName)
	assert.Equal(t, "2026-03-24T00:00:00+08:00", req.StartTime)
	assert.Equal(t, "2026-03-24T00:10:00+08:00", req.EndTime)
}
