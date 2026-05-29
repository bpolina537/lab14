package go_tests

import (
	"testing"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/aggregator"
	"github.com/bpolina537/lab14/src/go/pkg/models"
)

func TestWindowAggregatorFlushesTumblingWindow(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 5, 29, 9, 0, 0, 0, time.UTC)
	agg := aggregator.NewWindowAggregator(time.Minute)

	firstFlush := agg.Add(measurementAt(base, 10))
	if len(firstFlush) != 0 {
		t.Fatalf("first measurement must not flush current window")
	}
	_ = agg.Add(measurementAt(base.Add(10*time.Second), 20))
	flushed := agg.Add(measurementAt(base.Add(time.Minute), 40))

	if len(flushed) != 1 {
		t.Fatalf("expected one flushed window, got %d", len(flushed))
	}
	window := flushed[0]
	if window.Count != 2 {
		t.Fatalf("expected two samples in flushed window, got %d", window.Count)
	}
	if window.MinValue > window.AvgValue || window.AvgValue > window.MaxValue {
		t.Fatalf("average must be inside min/max range: %+v", window)
	}
	if window.WindowEnd.Sub(window.WindowStart) != time.Minute {
		t.Fatalf("unexpected window duration: %s", window.WindowEnd.Sub(window.WindowStart))
	}
}

func TestWindowAggregatorFlushAllReturnsPendingWindows(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 5, 29, 9, 0, 0, 0, time.UTC)
	agg := aggregator.NewWindowAggregator(time.Minute)

	_ = agg.Add(measurementAt(base, 10))
	_ = agg.Add(measurementAt(base.Add(30*time.Second), 12))
	flushed := agg.FlushAll()

	if len(flushed) != 1 {
		t.Fatalf("expected one pending window, got %d", len(flushed))
	}
	if flushed[0].Count != 2 {
		t.Fatalf("expected pending window count to match samples, got %d", flushed[0].Count)
	}
	if secondFlush := agg.FlushAll(); len(secondFlush) != 0 {
		t.Fatalf("flush all must drain internal state, got %d windows", len(secondFlush))
	}
}

func measurementAt(timestamp time.Time, value float64) models.Measurement {
	return models.Measurement{
		SourceKey: "London:Road:pm25",
		City:      "London",
		Location:  "Road",
		Parameter: "pm25",
		Unit:      "ug/m3",
		Value:     value,
		Latitude:  51.5,
		Longitude: -0.1,
		Timestamp: timestamp,
	}
}
