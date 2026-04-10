package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStubDataHandler_StoreWIPData(t *testing.T) {
	handler := NewStubDataHandler()
	err := handler.StoreWIPData(context.Background(), nil)
	assert.NoError(t, err)
}

func TestStubDataHandler_StoreDefectData(t *testing.T) {
	handler := NewStubDataHandler()
	err := handler.StoreDefectData(context.Background(), nil)
	assert.NoError(t, err)
}

func TestStubDataHandler_StoreMoOperationInfo(t *testing.T) {
	handler := NewStubDataHandler()
	err := handler.StoreMoOperationInfo(context.Background(), nil)
	assert.NoError(t, err)
}

func TestStubDataHandler_StoreWipData(t *testing.T) {
	handler := NewStubDataHandler()
	err := handler.StoreWipData(context.Background(), nil)
	assert.NoError(t, err)
}
