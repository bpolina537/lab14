package aggregator

import (
	"math"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/models"
)

type WindowAggregator struct {
	windowSize time.Duration
	windows    map[string]*bucket
}

type bucket struct {
	start        time.Time
	end          time.Time
	sourceKey    string
	city         string
	location     string
	parameter    string
	unit         string
	count        int64
	sum          float64
	minValue     float64
	maxValue     float64
	latitudeSum  float64
	longitudeSum float64
}

func NewWindowAggregator(windowSize time.Duration) *WindowAggregator {
	return &WindowAggregator{
		windowSize: windowSize,
		windows:    make(map[string]*bucket),
	}
}

func (a *WindowAggregator) Add(measurement models.Measurement) []models.WindowAggregate {
	windowStart := measurement.Timestamp.Truncate(a.windowSize)
	windowEnd := windowStart.Add(a.windowSize)
	key := measurement.SourceKey + "|" + windowStart.Format(time.RFC3339Nano)
	current, ok := a.windows[key]
	if !ok {
		current = &bucket{
			start:     windowStart,
			end:       windowEnd,
			sourceKey: measurement.SourceKey,
			city:      measurement.City,
			location:  measurement.Location,
			parameter: measurement.Parameter,
			unit:      measurement.Unit,
			minValue:  math.Inf(1),
			maxValue:  math.Inf(-1),
		}
		a.windows[key] = current
	}
	current.count++
	current.sum += measurement.Value
	current.minValue = math.Min(current.minValue, measurement.Value)
	current.maxValue = math.Max(current.maxValue, measurement.Value)
	current.latitudeSum += measurement.Latitude
	current.longitudeSum += measurement.Longitude

	return a.FlushExpired(measurement.Timestamp)
}

func (a *WindowAggregator) FlushExpired(now time.Time) []models.WindowAggregate {
	ready := make([]models.WindowAggregate, 0)
	for key, current := range a.windows {
		if !now.Before(current.end) {
			ready = append(ready, current.aggregate())
			delete(a.windows, key)
		}
	}
	return ready
}

func (a *WindowAggregator) FlushAll() []models.WindowAggregate {
	ready := make([]models.WindowAggregate, 0, len(a.windows))
	for key, current := range a.windows {
		ready = append(ready, current.aggregate())
		delete(a.windows, key)
	}
	return ready
}

func (b *bucket) aggregate() models.WindowAggregate {
	avg := 0.0
	latitude := 0.0
	longitude := 0.0
	if b.count > 0 {
		avg = b.sum / float64(b.count)
		latitude = b.latitudeSum / float64(b.count)
		longitude = b.longitudeSum / float64(b.count)
	}
	return models.WindowAggregate{
		WindowStart: b.start,
		WindowEnd:   b.end,
		SourceKey:   b.sourceKey,
		City:        b.city,
		Location:    b.location,
		Parameter:   b.parameter,
		Unit:        b.unit,
		Count:       b.count,
		MinValue:    b.minValue,
		MaxValue:    b.maxValue,
		AvgValue:    avg,
		Latitude:    latitude,
		Longitude:   longitude,
	}
}
