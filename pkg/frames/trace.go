package frames

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// spanKinds are the OTLP span kinds by number, as the trace view names them.
var spanKinds = []string{"unspecified", "internal", "server", "client", "producer", "consumer"}

type keyValue struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type spanLog struct {
	Timestamp float64    `json:"timestamp"`
	Name      string     `json:"name"`
	Fields    []keyValue `json:"fields"`
}

type spanReference struct {
	TraceID string     `json:"traceID"`
	SpanID  string     `json:"spanID"`
	Tags    []keyValue `json:"tags"`
}

// TraceFrame turns the spans of a trace into the frame Grafana's trace view
// reads: times in milliseconds, attributes as key and value pairs.
func TraceFrame(trace *molesignal.Trace) *data.Frame {
	frame := data.NewFrame("Trace",
		data.NewField("traceID", nil, []string{}),
		data.NewField("spanID", nil, []string{}),
		data.NewField("parentSpanID", nil, []string{}),
		data.NewField("operationName", nil, []string{}),
		data.NewField("serviceName", nil, []string{}),
		data.NewField("kind", nil, []string{}),
		data.NewField("statusCode", nil, []int64{}),
		data.NewField("statusMessage", nil, []string{}),
		data.NewField("instrumentationLibraryName", nil, []string{}),
		data.NewField("instrumentationLibraryVersion", nil, []string{}),
		data.NewField("traceState", nil, []string{}),
		data.NewField("serviceTags", nil, []json.RawMessage{}),
		data.NewField("startTime", nil, []float64{}),
		data.NewField("duration", nil, []float64{}),
		data.NewField("logs", nil, []json.RawMessage{}),
		data.NewField("references", nil, []json.RawMessage{}),
		data.NewField("tags", nil, []json.RawMessage{}),
		data.NewField("warnings", nil, []json.RawMessage{}),
	)

	for _, span := range trace.Spans {
		parent := ""

		if span.ParentSpanID != nil {
			parent = *span.ParentSpanID
		}

		message := ""

		if span.StatusMessage != nil {
			message = *span.StatusMessage
		}

		kind := "unspecified"

		if span.Kind >= 0 && span.Kind < len(spanKinds) {
			kind = spanKinds[span.Kind]
		}

		frame.AppendRow(
			trace.TraceID,
			span.SpanID,
			parent,
			span.Operation,
			span.Service,
			kind,
			statusCode(span.Status),
			message,
			span.Scope.Name,
			span.Scope.Version,
			span.TraceState,
			encode(pairs(span.Resource.Attributes)),
			float64(span.StartTime)/1e3,
			float64(span.Duration)/1e3,
			encode(spanLogs(span.Events)),
			encode(references(span.Links)),
			encode(pairs(span.Attributes)),
			encode(warnings(span)),
		)
	}

	frame.Meta = &data.FrameMeta{PreferredVisualization: data.VisTypeTrace}

	return frame
}

func statusCode(status string) int64 {
	switch status {
	case "OK":
		return 1
	case "ERROR":
		return 2
	default:
		return 0
	}
}

func pairs(attributes map[string]any) []keyValue {
	keys := make([]string, 0, len(attributes))

	for key := range attributes {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	all := make([]keyValue, 0, len(keys))

	for _, key := range keys {
		all = append(all, keyValue{Key: key, Value: attributes[key]})
	}

	return all
}

func spanLogs(events []molesignal.SpanEvent) []spanLog {
	logs := make([]spanLog, 0, len(events))

	for _, event := range events {
		logs = append(logs, spanLog{
			Timestamp: float64(event.Time) / 1e3,
			Name:      event.Name,
			Fields:    pairs(event.Attributes),
		})
	}

	return logs
}

func references(links []molesignal.SpanLink) []spanReference {
	all := make([]spanReference, 0, len(links))

	for _, link := range links {
		all = append(all, spanReference{TraceID: link.TraceID, SpanID: link.SpanID, Tags: pairs(link.Attributes)})
	}

	return all
}

// warnings say what MoleSignal noticed about a span as it took it in.
func warnings(span molesignal.Span) []string {
	var said []string

	if span.Partial {
		said = append(said, "Some of this span's data was not received.")
	}

	if span.Late {
		said = append(said, "This span arrived late.")
	}

	if span.Duplicate {
		said = append(said, "This span was received more than once.")
	}

	if span.Conflict {
		said = append(said, "Copies of this span disagree.")
	}

	return said
}

func encode(value any) json.RawMessage {
	raw, err := json.Marshal(value)

	if err != nil {
		return json.RawMessage("null")
	}

	return raw
}

// TraceList turns trace summaries into a table; `traceLinks` go on the
// trace id.
func TraceList(page *molesignal.TracePage, traceLinks []data.DataLink) *data.Frame {
	ids := make([]string, 0, len(page.Items))
	services := make([]string, 0, len(page.Items))
	operations := make([]string, 0, len(page.Items))
	starts := make([]time.Time, 0, len(page.Items))
	durations := make([]float64, 0, len(page.Items))
	spans := make([]int64, 0, len(page.Items))
	errors := make([]int64, 0, len(page.Items))
	statuses := make([]string, 0, len(page.Items))
	codes := make([]*int64, 0, len(page.Items))

	for _, item := range page.Items {
		ids = append(ids, item.TraceID)
		services = append(services, item.Service)
		operations = append(operations, item.Operation)
		starts = append(starts, time.UnixMicro(item.StartTime).UTC())
		durations = append(durations, float64(item.Duration)/1e3)
		spans = append(spans, item.SpanCount)
		errors = append(errors, item.ErrorCount)
		statuses = append(statuses, item.Status)
		codes = append(codes, item.HTTPStatusCode)
	}

	id := data.NewField("traceID", nil, ids)
	id.Config = &data.FieldConfig{DisplayName: "Trace ID", Links: traceLinks}

	duration := data.NewField("duration", nil, durations)
	duration.Config = &data.FieldConfig{DisplayName: "Duration", Unit: "ms"}

	frame := data.NewFrame("Traces",
		id,
		data.NewField("service", nil, services).SetConfig(&data.FieldConfig{DisplayName: "Service"}),
		data.NewField("operation", nil, operations).SetConfig(&data.FieldConfig{DisplayName: "Operation"}),
		data.NewField("start", nil, starts).SetConfig(&data.FieldConfig{DisplayName: "Start"}),
		duration,
		data.NewField("spans", nil, spans).SetConfig(&data.FieldConfig{DisplayName: "Spans"}),
		data.NewField("errors", nil, errors).SetConfig(&data.FieldConfig{DisplayName: "Errors"}),
		data.NewField("status", nil, statuses).SetConfig(&data.FieldConfig{DisplayName: "Status"}),
		data.NewField("httpStatus", nil, codes).SetConfig(&data.FieldConfig{DisplayName: "HTTP status"}),
	)
	frame.Meta = &data.FrameMeta{PreferredVisualization: data.VisTypeTable}

	return frame
}
