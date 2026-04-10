package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStubForwarder_ForwardWIPData(t *testing.T) {
	forwarder := NewStubForwarder()
	err := forwarder.ForwardWIPData(context.Background(), nil)
	assert.NoError(t, err)
}

func TestStubForwarder_ForwardDefectData(t *testing.T) {
	forwarder := NewStubForwarder()
	err := forwarder.ForwardDefectData(context.Background(), nil)
	assert.NoError(t, err)
}

func TestStubForwarder_ForwardMoOperationInfo(t *testing.T) {
	forwarder := NewStubForwarder()
	err := forwarder.ForwardMoOperationInfo(context.Background(), nil)
	assert.NoError(t, err)
}

func TestStubForwarder_ForwardWipData(t *testing.T) {
	forwarder := NewStubForwarder()
	err := forwarder.ForwardWipData(context.Background(), nil)
	assert.NoError(t, err)
}
