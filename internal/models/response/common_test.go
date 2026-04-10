package response

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIResponse_IsSuccess(t *testing.T) {
	resp := APIResponse{ReturnCode: 0}
	assert.True(t, resp.IsSuccess())

	resp2 := APIResponse{ReturnCode: 1}
	assert.False(t, resp2.IsSuccess())

	resp3 := APIResponse{ReturnCode: 500}
	assert.False(t, resp3.IsSuccess())
}
