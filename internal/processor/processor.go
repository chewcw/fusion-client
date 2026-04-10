package processor

import (
	"context"
	"time"

	"fusion-client/internal/handlers"
	"fusion-client/internal/models/request"
	"fusion-client/internal/models/response"
	"fusion-client/internal/services"
)

type Processor interface {
	Process(ctx context.Context) error
}

type PollingProcessor struct {
	client    *services.FusionServiceClient
	dbHandler handlers.DataHandler
	forwarder handlers.DataForwarder
	interval  time.Duration
}

func NewPollingProcessor(client *services.FusionServiceClient, dbHandler handlers.DataHandler, forwarder handlers.DataForwarder) *PollingProcessor {
	return &PollingProcessor{
		client:    client,
		dbHandler: dbHandler,
		forwarder: forwarder,
		interval:  client.GetInterval(),
	}
}

func (p *PollingProcessor) Process(ctx context.Context) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := p.fetchAndProcess(ctx); err != nil {
				continue
			}
		}
	}
}

func (p *PollingProcessor) fetchAndProcess(ctx context.Context) error {
	now := time.Now()
	startTime := now.Add(-p.interval)

	req := request.GetCurrentDataByOperation{
		OperationName: "",
		StartTime:     startTime.Format(time.RFC3339),
		EndTime:       now.Format(time.RFC3339),
	}

	resp, err := p.client.GetCurrentDataByOperation(ctx, req)
	if err != nil {
		return err
	}

	if len(resp.ReturnObject.StationList) == 0 {
		return nil
	}

	return nil
}

type EventDrivenProcessor struct {
	client    *services.FusionServiceClient
	dbHandler handlers.DataHandler
	forwarder handlers.DataForwarder
}

func NewEventDrivenProcessor(client *services.FusionServiceClient, dbHandler handlers.DataHandler, forwarder handlers.DataForwarder) *EventDrivenProcessor {
	return &EventDrivenProcessor{
		client:    client,
		dbHandler: dbHandler,
		forwarder: forwarder,
	}
}

func (p *EventDrivenProcessor) Process(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (p *EventDrivenProcessor) OnDataReceived(ctx context.Context, data response.CurrentDataOperationResp) error {
	return nil
}
