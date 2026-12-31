package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// Settings are what one MoleSignal datasource instance is configured with.
// Every field has a default, so an instance saved with only a URL and a
// token works.
type Settings struct {
	// URL is the external address of MoleSignal, without `/api/v1`.
	URL string `json:"-"`
	// WebURL is where "Open in MoleSignal" links point; the URL when empty.
	WebURL string `json:"webUrl"`
	// TimeoutSeconds bounds one request to MoleSignal.
	TimeoutSeconds int `json:"timeoutSeconds"`
	// MaxConcurrent bounds the queries of one request run at once.
	MaxConcurrent int `json:"maxConcurrent"`
	// Clusters is the default list of federated clusters, comma separated.
	Clusters string `json:"clusters"`
	// ScrapeInterval is how often metrics arrive, for `$__rate_interval`.
	ScrapeInterval string `json:"scrapeInterval"`
	// LogsStream is the logs stream a new query starts on.
	LogsStream string `json:"logsStream"`
	// LogMessageField holds the line of a log record.
	LogMessageField string `json:"logMessageField"`
	// LogLevelField holds the level of a log record.
	LogLevelField string `json:"logLevelField"`
	// TraceIDField holds the trace a log record belongs to.
	TraceIDField string `json:"traceIdField"`

	// APIToken is the MoleSignal API token, from the secure settings.
	APIToken string `json:"-"`
	// UID and Name identify the instance, for links back to it.
	UID  string `json:"-"`
	Name string `json:"-"`
}

const (
	defaultTimeoutSeconds = 60
	defaultMaxConcurrent  = 10
	defaultScrapeInterval = 15 * time.Second
)

// LoadSettings reads an instance's settings and fills in the defaults.
func LoadSettings(source backend.DataSourceInstanceSettings) (*Settings, error) {
	settings := Settings{}

	if len(source.JSONData) > 0 {
		if err := json.Unmarshal(source.JSONData, &settings); err != nil {
			return nil, fmt.Errorf("read datasource settings: %w", err)
		}
	}

	settings.URL = strings.TrimRight(strings.TrimSpace(source.URL), "/")
	settings.APIToken = strings.TrimSpace(source.DecryptedSecureJSONData["apiToken"])
	settings.UID = source.UID
	settings.Name = source.Name

	if settings.TimeoutSeconds <= 0 {
		settings.TimeoutSeconds = defaultTimeoutSeconds
	}

	if settings.MaxConcurrent <= 0 {
		settings.MaxConcurrent = defaultMaxConcurrent
	}

	if settings.LogMessageField == "" {
		settings.LogMessageField = "message"
	}

	if settings.LogLevelField == "" {
		settings.LogLevelField = "level"
	}

	if settings.TraceIDField == "" {
		settings.TraceIDField = "trace_id"
	}

	settings.WebURL = strings.TrimRight(strings.TrimSpace(settings.WebURL), "/")

	if settings.WebURL == "" {
		settings.WebURL = settings.URL
	}

	return &settings, nil
}

// Validate says what keeps the instance from reaching MoleSignal.
func (s *Settings) Validate() error {
	if s.URL == "" {
		return errors.New("the MoleSignal URL is not set")
	}

	parsed, err := url.Parse(s.URL)

	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("the MoleSignal URL %q is not an http or https address", s.URL)
	}

	if s.APIToken == "" {
		return errors.New("the API token is not set")
	}

	return nil
}

// Scrape is how often metrics arrive: the configured interval, or 15s.
func (s *Settings) Scrape() time.Duration {
	if parsed, err := ParseDuration(s.ScrapeInterval); err == nil && parsed > 0 {
		return parsed
	}

	return defaultScrapeInterval
}

// DefaultClusters is the configured list of federated clusters.
func (s *Settings) DefaultClusters() []string {
	return SplitList(s.Clusters)
}

// SplitList splits a comma-separated list, leaving out blank items.
func SplitList(raw string) []string {
	var items []string

	for _, item := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			items = append(items, trimmed)
		}
	}

	return items
}
