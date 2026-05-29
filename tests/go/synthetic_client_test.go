package go_tests

import (
	"context"
	"testing"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/collector"
	"github.com/bpolina537/lab14/src/go/pkg/models"
)

func TestSyntheticClientProducesValidMeasurement(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 5, 29, 12, 0, 0, 0, time.UTC)
	client := collector.NewSyntheticClient(func() time.Time { return now })

	measurements, err := client.FetchLatest(context.Background(), models.Source{
		City:      "Moscow",
		Location:  "station",
		Parameter: "pm25",
	})
	if err != nil {
		t.Fatalf("fetch synthetic measurement: %v", err)
	}
	if len(measurements) != 1 {
		t.Fatalf("expected one synthetic measurement, got %d", len(measurements))
	}
	measurement := measurements[0]
	if measurement.Timestamp.IsZero() || measurement.Timestamp.Location() != time.UTC {
		t.Fatalf("timestamp must be UTC and non-zero: %s", measurement.Timestamp)
	}
	if measurement.Value <= 0 {
		t.Fatalf("synthetic air quality value must be positive, got %f", measurement.Value)
	}
}
