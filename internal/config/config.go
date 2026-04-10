package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Service   ServiceConfig   `mapstructure:"service"`
	Endpoints EndpointsConfig `mapstructure:"endpoints"`
	Handlers  HandlersConfig  `mapstructure:"handlers"`
	Logging   LoggingConfig   `mapstructure:"logging"`
}

type ServiceConfig struct {
	Name            string `mapstructure:"name"`
	BaseURL         string `mapstructure:"base_url"`
	TimeoutSeconds  int    `mapstructure:"timeout_seconds"`
	RetryCount      int    `mapstructure:"retry_count"`
	IntervalSeconds int    `mapstructure:"interval_seconds"`
}

type EndpointsConfig struct {
	GetCurrentDataByOperation   string `mapstructure:"getCurrentDataByOperation"`
	GetDataByOperationInsight   string `mapstructure:"getDataByOperationInsight"`
	GetMoAndOperationInfoByTime string `mapstructure:"getMoAndOperationInfoByTime"`
	GetWipDataByTime            string `mapstructure:"getWipDataByTime"`
	GetDefectData               string `mapstructure:"getDefectData"`
}

type HandlersConfig struct {
	Database  HandlerConfig `mapstructure:"database"`
	Forwarder HandlerConfig `mapstructure:"forwarder"`
}

type HandlerConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

func (s *ServiceConfig) GetTimeout() time.Duration {
	return time.Duration(s.TimeoutSeconds) * time.Second
}

func Load(configPath string) (*Config, error) {
	v := viper.New()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.AddConfigPath("./configs")
		v.AddConfigPath(".")
	}

	v.SetConfigType("yaml")

	err := v.ReadInConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}
