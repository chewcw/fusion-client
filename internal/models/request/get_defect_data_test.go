package request

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetDefectData_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_defect_data.json")
	assert.NoError(t, err)

	var req GetDefectData
	err = json.Unmarshal(data, &req)
	assert.NoError(t, err)
	assert.Equal(t, "", req.OperationName)
}
