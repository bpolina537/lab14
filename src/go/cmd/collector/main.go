package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/aggregator"
	"github.com/bpolina537/lab14/src/go/pkg/collector"
	"github.com/bpolina537/lab14/src/go/pkg/config"
	"github.com/bpolina537/lab14/src/go/pkg/coordination"
	"github.com/bpolina537/lab14/src/go/pkg/pipeline"
	"github.com/bpolina537/lab14/src/go/pkg/server"
	"github.com/bpolina537/lab14/src/go/pkg/transport/arrowipc"
	"github.com/bpolina537/lab14/src/go/pkg/transport/natsstream"
)

func main() {
	if err := run(); err != nil {
		slog.Error("collector stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return err
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	coordinator := buildCoordinator(rootCtx, cfg, logger)
	defer closeWithLog("coordinator", coordinator.Close, logger)

	fileWriter, err := pipeline.NewJSONLWriter(cfg.OutputPath)
	if err != nil {
		return err
	}
	defer closeWithLog("jsonl_writer", fileWriter.Close, logger)

	publisher := buildPublisher(cfg, logger)
	defer closeWithLog("publisher", publisher.Close, logger)

	arrowStore := arrowipc.NewStore(5000)
	metrics := &pipeline.Metrics{}
	httpServer := server.New(cfg.HTTPAddr, arrowStore, metrics, logger)
	httpServer.Start()

	openAQClient := collector.NewOpenAQClient(cfg.OpenAQBaseURL, cfg.OpenAQAPIKey, cfg.HTTPTimeout, logger)
	client := collector.NewResilientClient(openAQClient, collector.NewSyntheticClient(time.Now), logger)
	runner := pipeline.NewRunner(
		pipeline.RunnerConfig{CollectionInterval: cfg.CollectionInterval, FetchTimeout: cfg.HTTPTimeout, Sources: cfg.Sources},
		client,
		coordinator,
		fileWriter,
		publisher,
		arrowStore,
		aggregator.NewWindowAggregator(cfg.WindowDuration),
		metrics,
		logger,
	)

	runErr := runner.Run(rootCtx)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		runErr = errors.Join(runErr, err)
	}
	return runErr
}

func buildCoordinator(ctx context.Context, cfg config.Config, logger *slog.Logger) coordination.Coordinator {
	if len(cfg.EtcdEndpoints) == 0 {
		return coordination.NewStaticCoordinator(cfg.StaticShardIndex, cfg.StaticShardCount)
	}
	etcdCoordinator, err := coordination.NewEtcdCoordinator(cfg.EtcdEndpoints, cfg.InstanceID, cfg.EtcdKeyPrefix, cfg.EtcdLeaseTTL, logger)
	if err != nil {
		logger.Warn("etcd initialization failed, falling back to static shards", "error", err)
		return coordination.NewStaticCoordinator(cfg.StaticShardIndex, cfg.StaticShardCount)
	}
	if _, err := etcdCoordinator.Assign(ctx, cfg.Sources); err != nil {
		logger.Warn("etcd registration failed, falling back to static shards", "error", err)
		_ = etcdCoordinator.Close()
		return coordination.NewStaticCoordinator(cfg.StaticShardIndex, cfg.StaticShardCount)
	}
	return etcdCoordinator
}

func buildPublisher(cfg config.Config, logger *slog.Logger) natsstream.Publisher {
	if cfg.NATSURL == "" {
		return natsstream.NoopPublisher{}
	}
	publisher, err := natsstream.NewNATSPublisher(cfg.NATSURL, cfg.NATSSubject, cfg.HTTPTimeout)
	if err != nil {
		logger.Warn("NATS unavailable, continuing without stream publishing", "error", err)
		return natsstream.NoopPublisher{}
	}
	return publisher
}

func closeWithLog(name string, closeFn func() error, logger *slog.Logger) {
	if err := closeFn(); err != nil {
		logger.Warn("resource close failed", "resource", name, "error", err)
	}
}
