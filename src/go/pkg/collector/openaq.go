package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/models"
)

type MeasurementClient interface {
	FetchLatest(ctx context.Context, source models.Source) ([]models.Measurement, error)
}

type OpenAQClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

type apiResponse struct {
	Results []apiMeasurement `json:"results"`
}

type apiMeasurement struct {
	Location    string         `json:"location"`
	City        string         `json:"city"`
	Parameter   string         `json:"parameter"`
	Unit        string         `json:"unit"`
	Value       float64        `json:"value"`
	Coordinates apiCoordinates `json:"coordinates"`
	Date        apiDate        `json:"date"`
}

type apiCoordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type apiDate struct {
	UTC   string `json:"utc"`
	Local string `json:"local"`
}

func NewOpenAQClient(baseURL string, apiKey string, timeout time.Duration, logger *slog.Logger) *OpenAQClient {
	return &OpenAQClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger: logger,
	}
}

func (c *OpenAQClient) FetchLatest(ctx context.Context, source models.Source) ([]models.Measurement, error) {
	requestURL, err := c.buildURL(source)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("openaq returned status %d", resp.StatusCode)
	}

	var decoded apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	if len(decoded.Results) == 0 {
		return nil, errors.New("openaq returned no measurements")
	}

	measurements := make([]models.Measurement, 0, len(decoded.Results))
	for _, item := range decoded.Results {
		timestamp, err := parseAPITime(item.Date.UTC)
		if err != nil {
			c.logger.Warn("skip measurement with invalid timestamp", "source", source.Key(), "error", err)
			continue
		}
		measurements = append(measurements, models.Measurement{
			SourceKey: source.Key(),
			City:      firstNonEmpty(item.City, source.City),
			Location:  firstNonEmpty(item.Location, source.Location),
			Parameter: firstNonEmpty(item.Parameter, source.Parameter),
			Unit:      firstNonEmpty(item.Unit, "unknown"),
			Value:     item.Value,
			Latitude:  item.Coordinates.Latitude,
			Longitude: item.Coordinates.Longitude,
			Timestamp: timestamp,
		})
	}
	if len(measurements) == 0 {
		return nil, errors.New("all OpenAQ measurements were invalid")
	}
	return measurements, nil
}

func (c *OpenAQClient) buildURL(source models.Source) (string, error) {
	parsed, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("limit", "5")
	query.Set("sort", "desc")
	query.Set("order_by", "datetime")
	query.Set("city", source.City)
	query.Set("location", source.Location)
	query.Set("parameter", source.Parameter)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

type ResilientClient struct {
	primary  MeasurementClient
	fallback MeasurementClient
	logger   *slog.Logger
}

func NewResilientClient(primary MeasurementClient, fallback MeasurementClient, logger *slog.Logger) *ResilientClient {
	return &ResilientClient{primary: primary, fallback: fallback, logger: logger}
}

func (c *ResilientClient) FetchLatest(ctx context.Context, source models.Source) ([]models.Measurement, error) {
	measurements, err := c.primary.FetchLatest(ctx, source)
	if err == nil {
		return measurements, nil
	}
	c.logger.Warn("OpenAQ fetch failed, using synthetic fallback", "source", source.Key(), "error", err)
	return c.fallback.FetchLatest(ctx, source)
}

type SyntheticClient struct {
	now func() time.Time
}

func NewSyntheticClient(now func() time.Time) *SyntheticClient {
	return &SyntheticClient{now: now}
}

func (c *SyntheticClient) FetchLatest(ctx context.Context, source models.Source) ([]models.Measurement, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	timestamp := c.now().UTC()
	phase := float64(timestamp.Unix()%3600) / 3600
	base := map[string]float64{"pm25": 17, "pm10": 34, "no2": 26, "o3": 42}[source.Parameter]
	if base == 0 {
		base = 20
	}
	value := base + math.Sin(phase*2*math.Pi)*base*0.18
	return []models.Measurement{{
		SourceKey: source.Key(),
		City:      source.City,
		Location:  source.Location,
		Parameter: source.Parameter,
		Unit:      "µg/m³",
		Value:     math.Round(value*100) / 100,
		Latitude:  55.75 + phase,
		Longitude: 37.61 + phase,
		Timestamp: timestamp,
	}}, nil
}

func parseAPITime(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, errors.New("empty timestamp")
	}
	timestamp, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, err
	}
	return timestamp.UTC(), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
