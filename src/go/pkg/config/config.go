package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/models"
)

type Config struct {
	OpenAQBaseURL      string
	OpenAQAPIKey       string
	HTTPTimeout        time.Duration
	CollectionInterval time.Duration
	WindowDuration     time.Duration
	OutputPath         string
	InstanceID         string
	StaticShardIndex   int
	StaticShardCount   int
	EtcdEndpoints      []string
	EtcdKeyPrefix      string
	EtcdLeaseTTL       time.Duration
	NATSURL            string
	NATSSubject        string
	HTTPAddr           string
	Sources            []models.Source
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		OpenAQBaseURL:      getEnv("OPENAQ_BASE_URL", "https://api.openaq.org/v2/measurements"),
		OpenAQAPIKey:       os.Getenv("OPENAQ_API_KEY"),
		HTTPTimeout:        getDuration("HTTP_TIMEOUT", 5*time.Second),
		CollectionInterval: getDuration("COLLECTION_INTERVAL", 15*time.Second),
		WindowDuration:     getDuration("WINDOW_DURATION", 60*time.Second),
		OutputPath:         getEnv("OUTPUT_PATH", "data/air_quality_windows.jsonl"),
		InstanceID:         getEnv("INSTANCE_ID", hostnameFallback()),
		StaticShardIndex:   getInt("SHARD_INDEX", 0),
		StaticShardCount:   getInt("SHARD_COUNT", 1),
		EtcdEndpoints:      splitCSV(os.Getenv("ETCD_ENDPOINTS")),
		EtcdKeyPrefix:      getEnv("ETCD_KEY_PREFIX", "/lab14/air-quality/collectors/"),
		EtcdLeaseTTL:       getDuration("ETCD_LEASE_TTL", 30*time.Second),
		NATSURL:            os.Getenv("NATS_URL"),
		NATSSubject:        getEnv("NATS_SUBJECT", "air.quality.windows"),
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		Sources:            parseSources(os.Getenv("OPENAQ_SOURCES")),
	}
	if cfg.WindowDuration <= 0 {
		return Config{}, errors.New("WINDOW_DURATION must be positive")
	}
	if cfg.CollectionInterval <= 0 {
		return Config{}, errors.New("COLLECTION_INTERVAL must be positive")
	}
	if cfg.StaticShardCount <= 0 {
		return Config{}, errors.New("SHARD_COUNT must be positive")
	}
	if cfg.StaticShardIndex < 0 || cfg.StaticShardIndex >= cfg.StaticShardCount {
		return Config{}, errors.New("SHARD_INDEX must be in range [0, SHARD_COUNT)")
	}
	if len(cfg.Sources) == 0 {
		return Config{}, errors.New("OPENAQ_SOURCES produced no sources")
	}
	return cfg, nil
}

func parseSources(raw string) []models.Source {
	if strings.TrimSpace(raw) == "" {
		raw = "London|London Marylebone Road|pm25;Paris|FR04329|pm10;Berlin|DEBE010|no2;Madrid|ES0118A|o3"
	}
	parts := splitCSV(raw)
	sources := make([]models.Source, 0, len(parts))
	for _, part := range parts {
		fields := strings.Split(part, "|")
		if len(fields) != 3 {
			continue
		}
		source := models.Source{
			City:      strings.TrimSpace(fields[0]),
			Location:  strings.TrimSpace(fields[1]),
			Parameter: strings.TrimSpace(fields[2]),
		}
		if source.City != "" && source.Location != "" && source.Parameter != "" {
			sources = append(sources, source)
		}
	}
	return sources
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(raw string) []string {
	chunks := strings.Split(raw, ",")
	values := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		value := strings.TrimSpace(chunk)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

func hostnameFallback() string {
	name, err := os.Hostname()
	if err != nil || strings.TrimSpace(name) == "" {
		return "collector-local"
	}
	return name
}
