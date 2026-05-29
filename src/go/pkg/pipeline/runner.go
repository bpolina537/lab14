package pipeline

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/aggregator"
	"github.com/bpolina537/lab14/src/go/pkg/collector"
	"github.com/bpolina537/lab14/src/go/pkg/coordination"
	"github.com/bpolina537/lab14/src/go/pkg/models"
	"github.com/bpolina537/lab14/src/go/pkg/transport/arrowipc"
	"github.com/bpolina537/lab14/src/go/pkg/transport/natsstream"
)

type Metrics struct {
	CollectedMeasurements atomic.Int64
	PublishedWindows      atomic.Int64
	FailedFetches         atomic.Int64
}

type Runner struct {
	config      RunnerConfig
	client      collector.MeasurementClient
	coordinator coordination.Coordinator
	fileWriter  *JSONLWriter
	publisher   natsstream.Publisher
	arrowStore  *arrowipc.Store
	aggregator  *aggregator.WindowAggregator
	metrics     *Metrics
	logger      *slog.Logger
}

type RunnerConfig struct {
	CollectionInterval time.Duration
	FetchTimeout       time.Duration
	Sources            []models.Source
}

func NewRunner(
	config RunnerConfig,
	client collector.MeasurementClient,
	coordinator coordination.Coordinator,
	fileWriter *JSONLWriter,
	publisher natsstream.Publisher,
	arrowStore *arrowipc.Store,
	aggregator *aggregator.WindowAggregator,
	metrics *Metrics,
	logger *slog.Logger,
) *Runner {
	return &Runner{
		config:      config,
		client:      client,
		coordinator: coordinator,
		fileWriter:  fileWriter,
		publisher:   publisher,
		arrowStore:  arrowStore,
		aggregator:  aggregator,
		metrics:     metrics,
		logger:      logger,
	}
}

func (r *Runner) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.config.CollectionInterval)
	defer ticker.Stop()
	if err := r.collectOnce(ctx); err != nil {
		r.logger.Warn("initial collection failed", "error", err)
	}
	for {
		select {
		case <-ctx.Done():
			return r.flush(ctx)
		case <-ticker.C:
			if err := r.collectOnce(ctx); err != nil {
				r.logger.Warn("collection tick failed", "error", err)
			}
		}
	}
}

func (r *Runner) collectOnce(ctx context.Context) error {
	assigned, err := r.coordinator.Assign(ctx, r.config.Sources)
	if err != nil {
		return err
	}
	if len(assigned) == 0 {
		r.logger.Info("no sources assigned to this collector")
		return nil
	}

	measurementCh := make(chan models.Measurement, len(assigned)*2)
	var wg sync.WaitGroup
	for _, source := range assigned {
		wg.Add(1)
		go func(source models.Source) {
			defer wg.Done()
			fetchCtx, cancel := context.WithTimeout(ctx, r.config.FetchTimeout)
			defer cancel()
			measurements, err := r.client.FetchLatest(fetchCtx, source)
			if err != nil {
				r.metrics.FailedFetches.Add(1)
				r.logger.Warn("source fetch failed", "source", source.Key(), "error", err)
				return
			}
			for _, measurement := range measurements {
				measurementCh <- measurement
			}
		}(source)
	}
	go func() {
		wg.Wait()
		close(measurementCh)
	}()

	var collected int64
	for measurement := range measurementCh {
		collected++
		for _, aggregate := range r.aggregator.Add(measurement) {
			if err := r.publish(ctx, aggregate); err != nil {
				return err
			}
		}
	}
	r.metrics.CollectedMeasurements.Add(collected)
	return nil
}

func (r *Runner) flush(ctx context.Context) error {
	var joined error
	for _, aggregate := range r.aggregator.FlushAll() {
		if err := r.publish(ctx, aggregate); err != nil {
			joined = errors.Join(joined, err)
		}
	}
	return joined
}

func (r *Runner) publish(ctx context.Context, aggregate models.WindowAggregate) error {
	if err := r.fileWriter.Write(ctx, aggregate); err != nil {
		return err
	}
	if err := r.publisher.Publish(ctx, aggregate); err != nil {
		return err
	}
	r.arrowStore.Add(aggregate)
	r.metrics.PublishedWindows.Add(1)
	return nil
}
