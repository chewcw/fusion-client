package response

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetDefectDataResponse_UnmarshalJSON(t *testing.T) {
	data, err := os.ReadFile("./testdata/get_defect_data.json")
	assert.NoError(t, err)

	var resp GetDefectDataResponse
	err = json.Unmarshal(data, &resp)
	assert.NoError(t, err)
	assert.Equal(t, 0, resp.ReturnCode)
	assert.Len(t, resp.ReturnObject, 1)
	assert.Equal(t, "B2", resp.ReturnObject[0].DefectCode)
	assert.Len(t, resp.ReturnObject[0].Cause, 2)
}
