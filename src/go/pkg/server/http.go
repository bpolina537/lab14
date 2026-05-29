package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/pipeline"
	"github.com/bpolina537/lab14/src/go/pkg/transport/arrowipc"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

func New(addr string, store *arrowipc.Store, metrics *pipeline.Metrics, logger *slog.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write([]byte(
			"air_quality_collected_measurements " + int64ToString(metrics.CollectedMeasurements.Load()) + "\n" +
				"air_quality_published_windows " + int64ToString(metrics.PublishedWindows.Load()) + "\n" +
				"air_quality_failed_fetches " + int64ToString(metrics.FailedFetches.Load()) + "\n",
		))
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"collected_measurements": metrics.CollectedMeasurements.Load(),
			"published_windows":      metrics.PublishedWindows.Load(),
			"failed_fetches":         metrics.FailedFetches.Load(),
			"arrow_records":          len(store.Snapshot()),
		})
	})
	mux.HandleFunc("GET /arrow", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apache.arrow.stream")
		if err := store.WriteArrow(w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})
	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		logger: logger,
	}
}

func (s *Server) Start() {
	go func() {
		s.logger.Info("http server started", "addr", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("http server failed", "error", err)
		}
	}()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func int64ToString(value int64) string {
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	negative := value < 0
	if negative {
		value = -value
	}
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
