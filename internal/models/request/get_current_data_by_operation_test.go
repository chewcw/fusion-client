package request

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCurrentDataByOperation_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_current_data_by_operation.json")
	assert.NoError(t, err)

	var req GetCurrentDataByOperation
	err = json.Unmarshal(data, &req)
	assert.NoError(t, err)
	assert.Equal(t, "Assembly", req.OperationName)
	assert.Equal(t, "2026-03-31T10:00:00+08:00", req.StartTime)
	assert.Equal(t, "2026-03-31T10:30:00+08:00", req.EndTime)
}

func TestGetCurrentDataByOperation_MarshalJSON(t *testing.T) {
	req := GetCurrentDataByOperation{
		OperationName: "Assembly",
		StartTime:     "2026-03-31T10:00:00+08:00",
		EndTime:       "2026-03-31T10:30:00+08:00",
	}

	data, err := json.Marshal(req)
	assert.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	assert.NoError(t, err)
	assert.Equal(t, "Assembly", result["OperationName"])
	assert.Equal(t, "2026-03-31T10:00:00+08:00", result["StartTime"])
	assert.Equal(t, "2026-03-31T10:30:00+08:00", result["EndTime"])
}
