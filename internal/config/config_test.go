package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConfig_GetTimeout(t *testing.T) {
	cfg := &Config{
		Service: ServiceConfig{
			TimeoutSeconds: 30,
		},
	}

	duration := cfg.Service.GetTimeout()
	assert.Equal(t, 30*time.Second, duration)
}

func TestServiceConfig_GetTimeout(t *testing.T) {
	sc := ServiceConfig{TimeoutSeconds: 45}
	assert.Equal(t, 45*time.Second, sc.GetTimeout())
}
