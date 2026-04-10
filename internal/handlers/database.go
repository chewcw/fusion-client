package handlers

import (
	"context"

	"fusion-client/internal/models/response"
)

type DataHandler interface {
	StoreWIPData(ctx context.Context, data interface{}) error
	StoreDefectData(ctx context.Context, data interface{}) error
	StoreMoOperationInfo(ctx context.Context, data []response.MoOperationInfo) error
	StoreWipData(ctx context.Context, data []response.WipDataItem) error
}

type StubDataHandler struct{}

func NewStubDataHandler() *StubDataHandler {
	return &StubDataHandler{}
}

func (h *StubDataHandler) StoreWIPData(ctx context.Context, data interface{}) error {
	return nil
}

func (h *StubDataHandler) StoreDefectData(ctx context.Context, data interface{}) error {
	return nil
}

func (h *StubDataHandler) StoreMoOperationInfo(ctx context.Context, data []response.MoOperationInfo) error {
	return nil
}

func (h *StubDataHandler) StoreWipData(ctx context.Context, data []response.WipDataItem) error {
	return nil
}
