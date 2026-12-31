package molesignal

// TimeRange is a window in epoch microseconds, as MoleSignal takes it.
type TimeRange struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

// StreamHint names the stream a SQL statement is planned against.
type StreamHint struct {
	Name       string `json:"name"`
	StreamType string `json:"streamType"`
}

// QueryRequest is the body of `POST /api/v1/query`.
type QueryRequest struct {
	OrgID     string      `json:"orgId"`
	Language  string      `json:"language"`
	Statement string      `json:"statement"`
	TimeRange TimeRange   `json:"timeRange"`
	Stream    *StreamHint `json:"stream,omitempty"`
	Limit     int         `json:"limit,omitempty"`
	// Step makes PromQL a range query, in microseconds.
	Step int64 `json:"step,omitempty"`
}

// QueryResult is a query's answer: named columns and rows of JSON values.
type QueryResult struct {
	Columns     []string `json:"columns"`
	Rows        [][]any  `json:"rows"`
	ScannedRows int64    `json:"scannedRows"`
	// Duration is how long the query took, in microseconds.
	Duration int64 `json:"duration"`
}

// ExemplarSeries are the exemplars of one series, in the Prometheus format.
type ExemplarSeries struct {
	SeriesLabels map[string]string `json:"seriesLabels"`
	Exemplars    []Exemplar        `json:"exemplars"`
}

// Exemplar is one sample that points at a trace.
type Exemplar struct {
	Labels    map[string]string `json:"labels"`
	Value     float64           `json:"value"`
	Timestamp float64           `json:"timestamp"`
}

// LogsRequest is what a log read matches; `Expression` is the field query.
type LogsRequest struct {
	Stream     string `json:"stream"`
	From       int64  `json:"from"`
	To         int64  `json:"to"`
	Expression string `json:"expression,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

// LogPage is a page of log records, newest first.
type LogPage struct {
	Items   []map[string]any `json:"items"`
	HasMore bool             `json:"hasMore"`
}

// LogHistogramRequest counts the records of a log read in buckets.
type LogHistogramRequest struct {
	Stream       string `json:"stream"`
	From         int64  `json:"from"`
	To           int64  `json:"to"`
	Expression   string `json:"expression,omitempty"`
	BucketMicros int64  `json:"bucketMicros"`
	OriginMicros int64  `json:"originMicros"`
}

// LogHistogram is a count of records per bucket, errors apart when `Split`.
type LogHistogram struct {
	BucketMicros int64             `json:"bucketMicros"`
	Buckets      []HistogramBucket `json:"buckets"`
	Split        bool              `json:"split"`
	Unavailable  string            `json:"unavailable"`
}

// HistogramBucket is one bar of a histogram.
type HistogramBucket struct {
	StartMicros int64 `json:"startMicros"`
	Total       int64 `json:"total"`
	Errors      int64 `json:"errors"`
}

// SearchAroundRequest asks for the records around one record.
type SearchAroundRequest struct {
	// EventTime is the moment of the record, in epoch microseconds.
	EventTime  int64  `json:"eventTime"`
	Stream     string `json:"stream"`
	StreamType string `json:"streamType"`
	Before     int    `json:"before"`
	After      int    `json:"after"`
}

// SearchAroundResult are the records at or before and after the moment.
type SearchAroundResult struct {
	Before QueryResult `json:"before"`
	After  QueryResult `json:"after"`
}

// Trace is the spans of one trace.
type Trace struct {
	TraceID    string `json:"traceId"`
	RootSpanID string `json:"rootSpanId"`
	Spans      []Span `json:"spans"`
	Truncated  bool   `json:"truncated"`
	Partial    bool   `json:"partial"`
}

// Span is one span of a trace, as MoleSignal normalizes it.
type Span struct {
	SpanID       string  `json:"spanId"`
	ParentSpanID *string `json:"parentSpanId"`
	Service      string  `json:"service"`
	Operation    string  `json:"operation"`
	// StartTime and EndTime are epoch microseconds; Duration is microseconds.
	StartTime     int64          `json:"startTime"`
	EndTime       int64          `json:"endTime"`
	Duration      int64          `json:"duration"`
	Kind          int            `json:"kind"`
	Status        string         `json:"status"`
	StatusMessage *string        `json:"statusMessage"`
	TraceState    string         `json:"traceState"`
	Resource      Resource       `json:"resource"`
	Scope         Scope          `json:"scope"`
	Attributes    map[string]any `json:"attributes"`
	Events        []SpanEvent    `json:"events"`
	Links         []SpanLink     `json:"links"`
	Partial       bool           `json:"partial"`
	Late          bool           `json:"late"`
	Duplicate     bool           `json:"duplicate"`
	Conflict      bool           `json:"conflict"`
}

// Resource is what produced a span.
type Resource struct {
	Attributes map[string]any `json:"attributes"`
}

// Scope is the instrumentation that recorded a span.
type Scope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// SpanEvent is a moment in a span.
type SpanEvent struct {
	// Time is the moment of the event, in epoch microseconds.
	Time       int64          `json:"time"`
	Name       string         `json:"name"`
	Attributes map[string]any `json:"attributes"`
}

// SpanLink points from a span at another.
type SpanLink struct {
	TraceID    string         `json:"trace_id"`
	SpanID     string         `json:"span_id"`
	Attributes map[string]any `json:"attributes"`
}

// TraceListParams are the parameters of `GET /api/v1/web/traces`.
type TraceListParams struct {
	From       int64
	To         int64
	Expression string
	Sort       string
	Limit      int
}

// TracePage is a page of trace summaries.
type TracePage struct {
	Items   []TraceSummary `json:"items"`
	HasMore bool           `json:"hasMore"`
}

// TraceSummary describes a trace by its root span.
type TraceSummary struct {
	TraceID   string `json:"traceId"`
	Service   string `json:"service"`
	Operation string `json:"operation"`
	// StartTime is epoch microseconds; Duration is microseconds.
	StartTime      int64  `json:"startTime"`
	Duration       int64  `json:"duration"`
	SpanCount      int64  `json:"spanCount"`
	ErrorCount     int64  `json:"errorCount"`
	Status         string `json:"status"`
	HTTPStatusCode *int64 `json:"httpStatusCode"`
}

// REDParams are the parameters of the RED reads.
type REDParams struct {
	From         int64
	To           int64
	Expression   string
	BucketMicros int64
	OriginMicros int64
	Scope        string
	By           string
}

// Figures are the rate, errors and duration of a set of requests.
type Figures struct {
	Requests int64  `json:"requests"`
	Errors   *int64 `json:"errors"`
	// P50Time, P95Time and P99Time are microseconds, with their fraction.
	P50Time *float64 `json:"p50Time"`
	P95Time *float64 `json:"p95Time"`
	P99Time *float64 `json:"p99Time"`
}

// REDBucket is the figures of one bucket.
type REDBucket struct {
	StartMicros int64 `json:"startMicros"`
	Figures
}

// RED is the figures of the requests a trace query matches.
type RED struct {
	BucketMicros int64       `json:"bucketMicros"`
	Total        Figures     `json:"total"`
	Buckets      []REDBucket `json:"buckets"`
	Unavailable  string      `json:"unavailable"`
}

// REDGroup is the figures of the requests with one value of a field.
type REDGroup struct {
	Value  *string     `json:"value"`
	Series []REDBucket `json:"series"`
	Figures
}

// REDBreakdown is the figures of each value of a field.
type REDBreakdown struct {
	Field        string     `json:"field"`
	BucketMicros int64      `json:"bucketMicros"`
	Groups       []REDGroup `json:"groups"`
	More         bool       `json:"more"`
	Unavailable  string     `json:"unavailable"`
}

// ServiceGraph is the calls between services in a window.
type ServiceGraph struct {
	Edges []GraphEdge `json:"edges"`
}

// GraphEdge is the calls from one service to another in one bucket of time.
type GraphEdge struct {
	ClientService string `json:"clientService"`
	ServerService string `json:"serverService"`
	RequestCount  int64  `json:"requestCount"`
	ErrorCount    int64  `json:"errorCount"`
	P50Us         *int64 `json:"p50_us"`
	P95Us         *int64 `json:"p95_us"`
	P99Us         *int64 `json:"p99_us"`
}

// Version is the build of the MoleSignal answering.
type Version struct {
	Version string `json:"version"`
	Edition string `json:"edition"`
}

// Capabilities are what the token may do in its organization.
type Capabilities struct {
	OrganizationID string   `json:"organizationId"`
	Permissions    []string `json:"permissions"`
}

// Stream is a stream of the organization with its fields.
type Stream struct {
	Name       string `json:"name"`
	StreamType string `json:"streamType"`
	Schema     struct {
		Fields []StreamField `json:"fields"`
	} `json:"schema"`
}

// StreamField is one field of a stream.
type StreamField struct {
	Name     string `json:"name"`
	DataType string `json:"dataType"`
	Indexed  bool   `json:"indexed"`
}

// MetricPage is a page of the metric catalog.
type MetricPage struct {
	Items      []Metric `json:"items"`
	NextCursor *string  `json:"nextCursor"`
}

// Metric is a metric of the catalog: its kind and the labels it carries.
type Metric struct {
	Name       string   `json:"name"`
	MetricType string   `json:"metricType"`
	Labels     []string `json:"labels"`
}

// VariableRequest resolves the values of a dashboard variable.
type VariableRequest struct {
	Variable  VariableSpec `json:"variable"`
	TimeRange TimeRange    `json:"timeRange"`
	Limit     int          `json:"limit,omitempty"`
}

// VariableSpec is a `label_values(metric, label)` query or a SQL statement.
type VariableSpec struct {
	Name   string      `json:"name"`
	Query  string      `json:"query"`
	Kind   string      `json:"kind"`
	Stream *StreamHint `json:"stream,omitempty"`
}

// VariableValues are the values a variable takes.
type VariableValues struct {
	Values []string `json:"values"`
}

// FieldStatsRequest describes the values of a field of a log read.
type FieldStatsRequest struct {
	Stream     string `json:"stream"`
	From       int64  `json:"from"`
	To         int64  `json:"to"`
	Expression string `json:"expression,omitempty"`
	Field      string `json:"field"`
}

// FieldStats are the commonest values of a field.
type FieldStats struct {
	Kind string `json:"kind"`
	Top  []struct {
		Value string `json:"value"`
		Count int64  `json:"count"`
	} `json:"top"`
}

// Annotation is a note on a span of time.
type Annotation struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     *string  `json:"description"`
	Tags            []string `json:"tags"`
	TimeStartMicros int64    `json:"timeStartMicros"`
	TimeEndMicros   int64    `json:"timeEndMicros"`
	StreamName      *string  `json:"streamName"`
}

// Deployment is a change rolled out to a service.
type Deployment struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	Service     string  `json:"service"`
	Environment string  `json:"environment"`
	Version     string  `json:"version"`
	Status      string  `json:"status"`
	Description *string `json:"description"`
	DeployedAt  int64   `json:"deployedAt"`
}

// Incident is an alert incident.
type Incident struct {
	ID               string            `json:"id"`
	Status           string            `json:"status"`
	Severity         string            `json:"severity"`
	Summary          string            `json:"summary"`
	Labels           map[string]string `json:"labels"`
	AffectedServices []string          `json:"affectedServices"`
	CreatedAt        int64             `json:"createdAt"`
	ResolvedAt       *int64            `json:"resolvedAt"`
}
