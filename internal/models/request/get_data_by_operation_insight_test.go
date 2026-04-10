package request

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetDataByOperationInsight_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_data_by_operation_insight.json")
	assert.NoError(t, err)

	var req GetDataByOperationInsight
	err = json.Unmarshal(data, &req)
	assert.NoError(t, err)
	assert.Equal(t, "Assembly", req.OperationName)
	assert.Equal(t, "2025-12-17T00:00:00+08:00", req.StartTime)
	assert.Equal(t, "2025-12-18T00:00:00+08:00", req.EndTime)
}
