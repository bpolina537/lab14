package arrowipc

import (
	"io"
	"sync"

	"github.com/apache/arrow/go/v17/arrow"
	"github.com/apache/arrow/go/v17/arrow/array"
	"github.com/apache/arrow/go/v17/arrow/ipc"
	"github.com/apache/arrow/go/v17/arrow/memory"
	"github.com/bpolina537/lab14/src/go/pkg/models"
)

type Store struct {
	mu      sync.RWMutex
	records []models.WindowAggregate
	limit   int
}

func NewStore(limit int) *Store {
	return &Store{limit: limit}
}

func (s *Store) Add(record models.WindowAggregate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record)
	if s.limit > 0 && len(s.records) > s.limit {
		s.records = s.records[len(s.records)-s.limit:]
	}
}

func (s *Store) Snapshot() []models.WindowAggregate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := make([]models.WindowAggregate, len(s.records))
	copy(snapshot, s.records)
	return snapshot
}

func (s *Store) WriteArrow(w io.Writer) error {
	return WriteAggregates(w, s.Snapshot())
}

func WriteAggregates(w io.Writer, records []models.WindowAggregate) error {
	schema := arrow.NewSchema([]arrow.Field{
		{Name: "window_start", Type: arrow.BinaryTypes.String},
		{Name: "window_end", Type: arrow.BinaryTypes.String},
		{Name: "source_key", Type: arrow.BinaryTypes.String},
		{Name: "city", Type: arrow.BinaryTypes.String},
		{Name: "location", Type: arrow.BinaryTypes.String},
		{Name: "parameter", Type: arrow.BinaryTypes.String},
		{Name: "unit", Type: arrow.BinaryTypes.String},
		{Name: "count", Type: arrow.PrimitiveTypes.Int64},
		{Name: "min_value", Type: arrow.PrimitiveTypes.Float64},
		{Name: "max_value", Type: arrow.PrimitiveTypes.Float64},
		{Name: "avg_value", Type: arrow.PrimitiveTypes.Float64},
		{Name: "latitude", Type: arrow.PrimitiveTypes.Float64},
		{Name: "longitude", Type: arrow.PrimitiveTypes.Float64},
	}, nil)

	builder := array.NewRecordBuilder(memory.DefaultAllocator, schema)
	defer builder.Release()
	for _, record := range records {
		builder.Field(0).(*array.StringBuilder).Append(record.WindowStart.Format("2006-01-02T15:04:05Z07:00"))
		builder.Field(1).(*array.StringBuilder).Append(record.WindowEnd.Format("2006-01-02T15:04:05Z07:00"))
		builder.Field(2).(*array.StringBuilder).Append(record.SourceKey)
		builder.Field(3).(*array.StringBuilder).Append(record.City)
		builder.Field(4).(*array.StringBuilder).Append(record.Location)
		builder.Field(5).(*array.StringBuilder).Append(record.Parameter)
		builder.Field(6).(*array.StringBuilder).Append(record.Unit)
		builder.Field(7).(*array.Int64Builder).Append(record.Count)
		builder.Field(8).(*array.Float64Builder).Append(record.MinValue)
		builder.Field(9).(*array.Float64Builder).Append(record.MaxValue)
		builder.Field(10).(*array.Float64Builder).Append(record.AvgValue)
		builder.Field(11).(*array.Float64Builder).Append(record.Latitude)
		builder.Field(12).(*array.Float64Builder).Append(record.Longitude)
	}
	record := builder.NewRecord()
	defer record.Release()

	writer := ipc.NewWriter(w, ipc.WithSchema(schema))
	defer writer.Close()
	return writer.Write(record)
}
