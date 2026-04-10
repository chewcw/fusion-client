package handlers

import (
	"context"

	"fusion-client/internal/models/response"
)

type DataForwarder interface {
	ForwardWIPData(ctx context.Context, data interface{}) error
	ForwardDefectData(ctx context.Context, data interface{}) error
	ForwardMoOperationInfo(ctx context.Context, data []response.MoOperationInfo) error
	ForwardWipData(ctx context.Context, data []response.WipDataItem) error
}

type StubForwarder struct{}

func NewStubForwarder() *StubForwarder {
	return &StubForwarder{}
}

func (f *StubForwarder) ForwardWIPData(ctx context.Context, data interface{}) error {
	return nil
}

func (f *StubForwarder) ForwardDefectData(ctx context.Context, data interface{}) error {
	return nil
}

func (f *StubForwarder) ForwardMoOperationInfo(ctx context.Context, data []response.MoOperationInfo) error {
	return nil
}

func (f *StubForwarder) ForwardWipData(ctx context.Context, data []response.WipDataItem) error {
	return nil
}
