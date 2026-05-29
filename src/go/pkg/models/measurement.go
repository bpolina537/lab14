package models

import "time"

type Source struct {
	City      string
	Location  string
	Parameter string
}

func (s Source) Key() string {
	return s.City + ":" + s.Location + ":" + s.Parameter
}

type Measurement struct {
	SourceKey string    `json:"source_key"`
	City      string    `json:"city"`
	Location  string    `json:"location"`
	Parameter string    `json:"parameter"`
	Unit      string    `json:"unit"`
	Value     float64   `json:"value"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}

type WindowAggregate struct {
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
	SourceKey   string    `json:"source_key"`
	City        string    `json:"city"`
	Location    string    `json:"location"`
	Parameter   string    `json:"parameter"`
	Unit        string    `json:"unit"`
	Count       int64     `json:"count"`
	MinValue    float64   `json:"min_value"`
	MaxValue    float64   `json:"max_value"`
	AvgValue    float64   `json:"avg_value"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
}
