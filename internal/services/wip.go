package services

import (
	"context"
	"time"

	"fusion-client/internal/config"
	"fusion-client/internal/http"
	"fusion-client/internal/models/request"
	"fusion-client/internal/models/response"

	"github.com/rs/zerolog"
)

type WipServiceClient struct {
	httpClient *http.Client
	cfg        *config.Config
	logger     zerolog.Logger
}

func NewWipServiceClient(cfg *config.Config, logger zerolog.Logger) *WipServiceClient {
	client := http.NewClient(
		cfg.Service.BaseURL,
		cfg.Service.GetTimeout(),
		http.WithRetryCount(cfg.Service.RetryCount),
		http.WithLogger(logger),
	)

	return &WipServiceClient{
		httpClient: client,
		cfg:        cfg,
		logger:     logger,
	}
}

func (c *WipServiceClient) GetCurrentDataByOperation(ctx context.Context, req request.GetCurrentDataByOperation) (*response.GetCurrentDataByOperationResponse, error) {
	c.logger.Info().Str("endpoint", "getCurrentDataByOperation").Msg("calling API")

	var resp response.GetCurrentDataByOperationResponse
	err := c.httpClient.Post(ctx, c.cfg.Endpoints.GetCurrentDataByOperation, req, &resp)
	if err != nil {
		c.logger.Error().Err(err).Str("endpoint", "getCurrentDataByOperation").Msg("API call failed")
		return nil, err
	}

	c.logger.Info().Str("endpoint", "getCurrentDataByOperation").Int("returnCode", resp.ReturnCode).Msg("API call successful")
	return &resp, nil
}

func (c *WipServiceClient) GetDataByOperationInsight(ctx context.Context, req request.GetDataByOperationInsight) (*response.GetDataByOperationInsightResponse, error) {
	c.logger.Info().Str("endpoint", "getDataByOperationInsight").Msg("calling API")

	var resp response.GetDataByOperationInsightResponse
	err := c.httpClient.Post(ctx, c.cfg.Endpoints.GetDataByOperationInsight, req, &resp)
	if err != nil {
		c.logger.Error().Err(err).Str("endpoint", "getDataByOperationInsight").Msg("API call failed")
		return nil, err
	}

	c.logger.Info().Str("endpoint", "getDataByOperationInsight").Int("returnCode", resp.ReturnCode).Msg("API call successful")
	return &resp, nil
}

func (c *WipServiceClient) GetMoAndOperationInfoByTime(ctx context.Context, req request.GetMoAndOperationInfoByTime) (*response.GetMoAndOperationInfoByTimeResponse, error) {
	c.logger.Info().Str("endpoint", "getMoAndOperationInfoByTime").Msg("calling API")

	var resp response.GetMoAndOperationInfoByTimeResponse
	err := c.httpClient.Post(ctx, c.cfg.Endpoints.GetMoAndOperationInfoByTime, req, &resp)
	if err != nil {
		c.logger.Error().Err(err).Str("endpoint", "getMoAndOperationInfoByTime").Msg("API call failed")
		return nil, err
	}

	c.logger.Info().Str("endpoint", "getMoAndOperationInfoByTime").Int("returnCode", resp.ReturnCode).Msg("API call successful")
	return &resp, nil
}

func (c *WipServiceClient) GetWipDataByTime(ctx context.Context, req request.GetWipDataByTime) (*response.GetWipDataByTimeResponse, error) {
	c.logger.Info().Str("endpoint", "getWipDataByTime").Msg("calling API")

	var resp response.GetWipDataByTimeResponse
	err := c.httpClient.Post(ctx, c.cfg.Endpoints.GetWipDataByTime, req, &resp)
	if err != nil {
		c.logger.Error().Err(err).Str("endpoint", "getWipDataByTime").Msg("API call failed")
		return nil, err
	}

	c.logger.Info().Str("endpoint", "getWipDataByTime").Int("returnCode", resp.ReturnCode).Msg("API call successful")
	return &resp, nil
}

func (c *WipServiceClient) GetDefectData(ctx context.Context, req request.GetDefectData) (*response.GetDefectDataResponse, error) {
	c.logger.Info().Str("endpoint", "getDefectData").Msg("calling API")

	var resp response.GetDefectDataResponse
	err := c.httpClient.Post(ctx, c.cfg.Endpoints.GetDefectData, req, &resp)
	if err != nil {
		c.logger.Error().Err(err).Str("endpoint", "getDefectData").Msg("API call failed")
		return nil, err
	}

	c.logger.Info().Str("endpoint", "getDefectData").Int("returnCode", resp.ReturnCode).Msg("API call successful")
	return &resp, nil
}

func (c *WipServiceClient) Close() {
	c.httpClient.Close()
}

func (c *WipServiceClient) GetInterval() time.Duration {
	return time.Duration(c.cfg.Service.IntervalSeconds) * time.Second
}
