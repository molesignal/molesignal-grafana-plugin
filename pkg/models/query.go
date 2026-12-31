package models

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// QueryType names what a query reads. The values are stored in dashboards
// and alert rules: they only ever gain new members.
type QueryType string

const (
	QueryTypePromQL       QueryType = "promql"
	QueryTypeSQL          QueryType = "sql"
	QueryTypeLogs         QueryType = "logs"
	QueryTypeLogsVolume   QueryType = "logs_volume"
	QueryTypeLogsContext  QueryType = "logs_context"
	QueryTypeTrace        QueryType = "trace"
	QueryTypeTraceSearch  QueryType = "trace_search"
	QueryTypeRED          QueryType = "red"
	QueryTypeServiceGraph QueryType = "service_graph"
	QueryTypeAnnotations  QueryType = "annotations"
)

// Query is the model a panel, an Explore pane or an alert rule stores. Fields
// are only added, never renamed: dashboards keep this JSON for years.
type Query struct {
	QueryType QueryType `json:"queryType"`
	// Expr is the PromQL, the SQL, or the field query of logs and traces.
	Expr string `json:"expr"`

	// Stream is the logs stream of a logs query, or the stream a SQL
	// statement is planned against; StreamType is the latter's type.
	Stream     string `json:"stream"`
	StreamType string `json:"streamType"`

	// Format is how a SQL answer is shaped: table, time_series or logs.
	Format string `json:"format"`

	Instant      bool   `json:"instant"`
	LegendFormat string `json:"legendFormat"`
	MinStep      string `json:"minStep"`
	Exemplars    bool   `json:"exemplars"`

	TraceID string `json:"traceId"`

	// Measure is what a RED query draws: rate, errors, error_ratio, p50, p95 or p99.
	Measure   string `json:"measure"`
	Breakdown string `json:"breakdown"`
	Scope     string `json:"scope"`

	Sort  string `json:"sort"`
	Limit int    `json:"limit"`

	// Clusters are the federated clusters the query reaches; the
	// datasource's default when empty.
	Clusters []string `json:"clusters"`

	// ContextTimestamp and ContextDirection are set by the log context of
	// Explore: the moment of a log line in microseconds, and backward or
	// forward from it.
	ContextTimestamp int64  `json:"contextTimestamp"`
	ContextDirection string `json:"contextDirection"`

	// Source is what an annotation query reads: annotations, deployments or
	// incidents. Service and Tag narrow it.
	Source  string `json:"source"`
	Service string `json:"service"`
	Tag     string `json:"tag"`
}

// ReadQuery reads the model of a query; the request's query type stands in
// when the model has none.
func ReadQuery(query backend.DataQuery) (Query, error) {
	var model Query

	if len(query.JSON) > 0 {
		if err := json.Unmarshal(query.JSON, &model); err != nil {
			return model, fmt.Errorf("read query: %w", err)
		}
	}

	if model.QueryType == "" {
		model.QueryType = QueryType(query.QueryType)
	}

	if model.QueryType == "" {
		model.QueryType = QueryTypePromQL
	}

	return model, nil
}

var durationPart = regexp.MustCompile(`(\d+(?:\.\d+)?)(ms|s|m|h|d|w|y)`)

// ParseDuration reads a Prometheus-style duration such as `30s`, `5m` or
// `1h30m`, or a bare number of seconds.
func ParseDuration(text string) (time.Duration, error) {
	if text == "" {
		return 0, fmt.Errorf("empty duration")
	}

	if seconds, err := strconv.ParseFloat(text, 64); err == nil {
		return time.Duration(seconds * float64(time.Second)), nil
	}

	units := map[string]time.Duration{
		"ms": time.Millisecond,
		"s":  time.Second,
		"m":  time.Minute,
		"h":  time.Hour,
		"d":  24 * time.Hour,
		"w":  7 * 24 * time.Hour,
		"y":  365 * 24 * time.Hour,
	}

	var total time.Duration
	consumed := 0

	for _, match := range durationPart.FindAllStringSubmatchIndex(text, -1) {
		if match[0] != consumed {
			return 0, fmt.Errorf("invalid duration %q", text)
		}

		amount, err := strconv.ParseFloat(text[match[2]:match[3]], 64)

		if err != nil {
			return 0, fmt.Errorf("invalid duration %q", text)
		}

		total += time.Duration(amount * float64(units[text[match[4]:match[5]]]))
		consumed = match[1]
	}

	if consumed != len(text) || total <= 0 {
		return 0, fmt.Errorf("invalid duration %q", text)
	}

	return total, nil
}
