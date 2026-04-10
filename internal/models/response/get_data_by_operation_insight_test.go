package response

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetDataByOperationInsightResponse_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_data_by_operation_insight.json")
	assert.NoError(t, err)

	var resp GetDataByOperationInsightResponse
	err = json.Unmarshal(data, &resp)
	assert.NoError(t, err)
	assert.Equal(t, 0, resp.ReturnCode)
	assert.Equal(t, "Assembly", resp.ReturnObject.Operation)
}
