package molesignal

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Query runs SQL or PromQL through `POST /api/v1/query`, reaching the
// federated clusters named.
func (c *Client) Query(ctx context.Context, request QueryRequest, clusters []string) (*QueryResult, error) {
	params := url.Values{}

	if len(clusters) > 0 {
		params.Set("clusters", strings.Join(clusters, ","))
	}

	// The organization comes from the token; the body must still name one.
	if request.OrgID == "" {
		request.OrgID = "-"
	}

	var result QueryResult

	if err := c.post(ctx, "/query", params, request, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Exemplars reads the exemplars of a PromQL query between two moments in
// epoch seconds.
func (c *Client) Exemplars(ctx context.Context, query string, start, end float64) ([]ExemplarSeries, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("start", strconv.FormatFloat(start, 'f', 3, 64))
	params.Set("end", strconv.FormatFloat(end, 'f', 3, 64))

	var body struct {
		Data []ExemplarSeries `json:"data"`
	}

	if err := c.get(ctx, "/prometheus/api/v1/query_exemplars", params, &body); err != nil {
		return nil, err
	}

	return body.Data, nil
}

// Logs reads the first page of a log read, newest first.
func (c *Client) Logs(ctx context.Context, request LogsRequest) (*LogPage, error) {
	var page LogPage

	if err := c.post(ctx, "/web/logs", nil, request, &page); err != nil {
		return nil, err
	}

	return &page, nil
}

// LogHistogram counts the records of a log read in buckets.
func (c *Client) LogHistogram(ctx context.Context, request LogHistogramRequest) (*LogHistogram, error) {
	var histogram LogHistogram

	if err := c.post(ctx, "/web/logs/histogram", nil, request, &histogram); err != nil {
		return nil, err
	}

	return &histogram, nil
}

// LogFieldStats describes the values of a field of a log read.
func (c *Client) LogFieldStats(ctx context.Context, request FieldStatsRequest) (*FieldStats, error) {
	var stats FieldStats

	if err := c.post(ctx, "/web/logs/field-stats", nil, request, &stats); err != nil {
		return nil, err
	}

	return &stats, nil
}

// SearchAround reads the records around a moment of a stream.
func (c *Client) SearchAround(ctx context.Context, request SearchAroundRequest) (*SearchAroundResult, error) {
	var result SearchAroundResult

	if err := c.post(ctx, "/query/search_around", nil, request, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Trace reads the spans of one trace that began in the window.
func (c *Client) Trace(ctx context.Context, traceID string, from, to int64) (*Trace, error) {
	params := url.Values{}
	params.Set("from", strconv.FormatInt(from, 10))
	params.Set("to", strconv.FormatInt(to, 10))

	var trace Trace

	if err := c.get(ctx, "/web/trace/"+url.PathEscape(traceID), params, &trace); err != nil {
		return nil, err
	}

	return &trace, nil
}

// Traces reads the first page of the traces a field query matches.
func (c *Client) Traces(ctx context.Context, query TraceListParams) (*TracePage, error) {
	params := url.Values{}
	params.Set("from", strconv.FormatInt(query.From, 10))
	params.Set("to", strconv.FormatInt(query.To, 10))
	setNonEmpty(params, "expression", query.Expression)
	setNonEmpty(params, "sort", query.Sort)

	if query.Limit > 0 {
		params.Set("limit", strconv.Itoa(query.Limit))
	}

	var page TracePage

	if err := c.get(ctx, "/web/traces", params, &page); err != nil {
		return nil, err
	}

	return &page, nil
}

// RED reads the rate, errors and duration of the requests a field query matches.
func (c *Client) RED(ctx context.Context, query REDParams) (*RED, error) {
	var red RED

	if err := c.get(ctx, "/web/traces/red", redParams(query), &red); err != nil {
		return nil, err
	}

	return &red, nil
}

// REDBreakdown reads the same figures for each value of `query.By`.
func (c *Client) REDBreakdown(ctx context.Context, query REDParams) (*REDBreakdown, error) {
	params := redParams(query)
	params.Set("by", query.By)

	var breakdown REDBreakdown

	if err := c.get(ctx, "/web/traces/red/breakdown", params, &breakdown); err != nil {
		return nil, err
	}

	return &breakdown, nil
}

func redParams(query REDParams) url.Values {
	params := url.Values{}
	params.Set("from", strconv.FormatInt(query.From, 10))
	params.Set("to", strconv.FormatInt(query.To, 10))
	params.Set("bucketMicros", strconv.FormatInt(query.BucketMicros, 10))
	params.Set("originMicros", strconv.FormatInt(query.OriginMicros, 10))
	setNonEmpty(params, "expression", query.Expression)
	setNonEmpty(params, "scope", query.Scope)

	return params
}

// ServiceGraph reads the calls between services in the window.
func (c *Client) ServiceGraph(ctx context.Context, from, to int64, service string) (*ServiceGraph, error) {
	params := url.Values{}
	params.Set("from", strconv.FormatInt(from, 10))
	params.Set("to", strconv.FormatInt(to, 10))
	setNonEmpty(params, "service", service)

	var graph ServiceGraph

	if err := c.get(ctx, "/traces/service_graph", params, &graph); err != nil {
		return nil, err
	}

	return &graph, nil
}

// Version reads the build of the MoleSignal answering.
func (c *Client) Version(ctx context.Context) (*Version, error) {
	var version Version

	if err := c.get(ctx, "/version", nil, &version); err != nil {
		return nil, err
	}

	return &version, nil
}

// Capabilities reads what the token may do.
func (c *Client) Capabilities(ctx context.Context) (*Capabilities, error) {
	var capabilities Capabilities

	if err := c.get(ctx, "/iam/capabilities", nil, &capabilities); err != nil {
		return nil, err
	}

	return &capabilities, nil
}

// Streams lists the streams of the organization with their fields.
func (c *Client) Streams(ctx context.Context) ([]Stream, error) {
	var streams []Stream

	if err := c.get(ctx, "/streams", nil, &streams); err != nil {
		return nil, err
	}

	return streams, nil
}

// Metrics reads a page of the metric catalog, names containing `filter`.
func (c *Client) Metrics(ctx context.Context, filter string, limit int, cursor string) (*MetricPage, error) {
	params := url.Values{}
	setNonEmpty(params, "q", filter)
	setNonEmpty(params, "cursor", cursor)

	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}

	var page MetricPage

	if err := c.get(ctx, "/metrics/catalog", params, &page); err != nil {
		return nil, err
	}

	return &page, nil
}

// ResolveVariable reads the values a `label_values(...)` or SQL variable takes.
func (c *Client) ResolveVariable(ctx context.Context, request VariableRequest) (*VariableValues, error) {
	var values VariableValues

	if err := c.post(ctx, "/dashboards/variables/resolve", nil, request, &values); err != nil {
		return nil, err
	}

	return &values, nil
}

// Capability reads one of the public function catalogs of the query
// editors: `promql` or `sql`.
func (c *Client) Capability(ctx context.Context, language string) (json.RawMessage, error) {
	var raw json.RawMessage

	if err := c.get(ctx, "/query/"+url.PathEscape(language)+"/capabilities", nil, &raw); err != nil {
		return nil, err
	}

	return raw, nil
}

// Annotations reads the annotations of the window, narrowed by stream and tag.
func (c *Client) Annotations(ctx context.Context, from, to int64, stream, tag string) ([]Annotation, error) {
	params := url.Values{}
	params.Set("from", strconv.FormatInt(from, 10))
	params.Set("to", strconv.FormatInt(to, 10))
	setNonEmpty(params, "stream", stream)
	setNonEmpty(params, "tag", tag)

	var annotations []Annotation

	if err := c.get(ctx, "/annotations", params, &annotations); err != nil {
		return nil, err
	}

	return annotations, nil
}

// Deployments reads the deployments of the window, of one service when named.
func (c *Client) Deployments(ctx context.Context, from, to int64, service string) ([]Deployment, error) {
	params := url.Values{}
	params.Set("from", strconv.FormatInt(from, 10))
	params.Set("to", strconv.FormatInt(to, 10))
	setNonEmpty(params, "service", service)

	var deployments []Deployment

	if err := c.get(ctx, "/apm/deployments", params, &deployments); err != nil {
		return nil, err
	}

	return deployments, nil
}

// Incidents reads the incidents of the last `window`, the active ones
// included.
func (c *Client) Incidents(ctx context.Context, window time.Duration) ([]Incident, error) {
	params := url.Values{}
	params.Set("scope", "all")
	params.Set("window", strconv.FormatInt(window.Microseconds(), 10))

	var incidents []Incident

	if err := c.get(ctx, "/alerts/incidents", params, &incidents); err != nil {
		return nil, err
	}

	return incidents, nil
}

func setNonEmpty(params url.Values, key, value string) {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		params.Set(key, trimmed)
	}
}
