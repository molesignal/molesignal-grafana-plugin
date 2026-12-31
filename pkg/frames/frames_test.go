package frames

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

func answer(t *testing.T, raw string) *molesignal.QueryResult {
	t.Helper()

	var result molesignal.QueryResult

	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatalf("answer: %v", err)
	}

	return &result
}

func TestPromQLRangeGroupsRowsIntoSeries(t *testing.T) {
	result := answer(t, `{"columns":["_timestamp","value","service"],"rows":[
		[1790000060000000, 2.0, "api"],
		[1790000000000000, 1.0, "api"],
		[1790000000000000, 5.0, "web"],
		[1790000060000000, null, "web"]
	]}`)

	frames, err := PromQLRange(result, "{{service}} rps", "rate(x[1m])")

	if err != nil {
		t.Fatal(err)
	}

	if len(frames) != 2 {
		t.Fatalf("want 2 series, got %d", len(frames))
	}

	api := frames[0]

	if got := api.Fields[1].Config.DisplayNameFromDS; got != "api rps" {
		t.Errorf("legend: got %q", got)
	}

	first, _ := api.Fields[0].ConcreteAt(0)

	if !first.(time.Time).Equal(time.UnixMicro(1790000000000000)) {
		t.Errorf("points are not in time order: %v", first)
	}

	if value, ok := frames[1].Fields[1].ConcreteAt(1); ok {
		t.Errorf("a null value should stay null, got %v", value)
	}

	if frames[0].Meta.Type != data.FrameTypeTimeSeriesMulti {
		t.Errorf("frame type: %s", frames[0].Meta.Type)
	}
}

func TestSeriesNameDefaultsToMetricAndLabels(t *testing.T) {
	labels := data.Labels{"__name__": "up", "job": "api", "instance": "a:1"}

	if got := SeriesName("", labels, "up"); got != `up{instance="a:1", job="api"}` {
		t.Errorf("got %q", got)
	}

	if got := SeriesName("__auto", data.Labels{}, "sum(up)"); got != "sum(up)" {
		t.Errorf("a series without labels is named by its query, got %q", got)
	}
}

func TestPromQLInstantPutsOnePointAtTheEnd(t *testing.T) {
	at := time.Unix(1790000000, 0).UTC()
	result := answer(t, `{"columns":["value","job"],"rows":[[3, "api"]]}`)

	frames, err := PromQLInstant(result, "", "up", at)

	if err != nil || len(frames) != 1 {
		t.Fatalf("frames: %v %v", frames, err)
	}

	moment, _ := frames[0].Fields[0].ConcreteAt(0)

	if !moment.(time.Time).Equal(at) {
		t.Errorf("point at %v", moment)
	}
}

func TestTableTypesColumnsByTheirValues(t *testing.T) {
	result := answer(t, `{"columns":["_timestamp","level","n","ok","attrs","mixed"],"rows":[
		[1790000000000000, "error", 3, true, {"a":1}, "x"],
		[1790000060000000, null, 4.5, false, [1,2], 2]
	]}`)

	frame := Table(result, "")
	want := []data.FieldType{
		data.FieldTypeNullableTime,
		data.FieldTypeNullableString,
		data.FieldTypeNullableFloat64,
		data.FieldTypeNullableBool,
		data.FieldTypeNullableJSON,
		data.FieldTypeNullableString,
	}

	for at, field := range frame.Fields {
		if field.Type() != want[at] {
			t.Errorf("%s: got %s, want %s", field.Name, field.Type(), want[at])
		}
	}
}

func TestANumberNamedLikeTimeOutsideTheEpochRangeStaysANumber(t *testing.T) {
	result := answer(t, `{"columns":["time"],"rows":[[42]]}`)

	if got := Table(result, "").Fields[0].Type(); got != data.FieldTypeNullableFloat64 {
		t.Errorf("got %s", got)
	}
}

func TestTimeSeriesWidensALongAnswer(t *testing.T) {
	result := answer(t, `{"columns":["time","service","n"],"rows":[
		[1790000060000000, "api", 2],
		[1790000000000000, "api", 1],
		[1790000000000000, "web", 5]
	]}`)

	frame, err := TimeSeries(result, "")

	if err != nil {
		t.Fatal(err)
	}

	if frame.Meta.Type != data.FrameTypeTimeSeriesWide {
		t.Errorf("frame type %s", frame.Meta.Type)
	}

	// Time, then one value field per service.
	if len(frame.Fields) != 3 {
		t.Fatalf("want 3 fields, got %d", len(frame.Fields))
	}

	if _, err := TimeSeries(answer(t, `{"columns":["level","n"],"rows":[["a",1]]}`), ""); err == nil {
		t.Error("an answer without time is no time series")
	}
}

func TestLogLinesFollowTheDataPlaneContract(t *testing.T) {
	records := []map[string]any{
		{"_timestamp": 1790000000000000.0, "_event_id": "e1", "message": "boom", "level": "error", "trace_id": "t1", "service": "api"},
		{"_timestamp": 1790000001000000.0, "service": "web"},
	}
	link := data.DataLink{Title: "Trace"}

	frame := LogLines(records, LogFields{Message: "message", Level: "level", TraceID: "trace_id"}, "", &link)

	names := []string{"timestamp", "body", "severity", "id", "labels", "traceID"}

	for at, name := range names {
		if frame.Fields[at].Name != name {
			t.Fatalf("field %d is %s, want %s", at, frame.Fields[at].Name, name)
		}
	}

	if body, _ := frame.Fields[1].ConcreteAt(0); body != "boom" {
		t.Errorf("body %v", body)
	}

	if body, _ := frame.Fields[1].ConcreteAt(1); body != `{"service":"web"}` {
		t.Errorf("a record without a message is shown whole, got %v", body)
	}

	labels, _ := frame.Fields[4].ConcreteAt(0)

	if string(labels.(json.RawMessage)) != `{"level":"error","service":"api","trace_id":"t1"}` {
		t.Errorf("labels %s", labels)
	}

	if frame.Meta.Type != data.FrameTypeLogLines || frame.Meta.PreferredVisualization != data.VisTypeLogs {
		t.Errorf("meta %+v", frame.Meta)
	}

	if len(frame.Fields[5].Config.Links) != 1 {
		t.Error("the trace id carries the trace link")
	}
}

func TestLogVolumeSplitsErrorsWhenItCan(t *testing.T) {
	histogram := &molesignal.LogHistogram{
		Split:   true,
		Buckets: []molesignal.HistogramBucket{{StartMicros: 1790000000000000, Total: 10, Errors: 3}},
	}

	frames := LogVolume(histogram, "")

	if len(frames) != 2 || frames[1].Fields[1].Labels["level"] != "error" {
		t.Fatalf("frames %v", frames)
	}

	if rest, _ := frames[0].Fields[1].ConcreteAt(0); rest != 7.0 {
		t.Errorf("non-error lines %v", rest)
	}
}

func TestTraceFrameHasTheFieldsOfTheTraceView(t *testing.T) {
	parent := "a"
	trace := &molesignal.Trace{TraceID: "t1", Spans: []molesignal.Span{
		{SpanID: "a", Service: "api", Operation: "GET /", StartTime: 2_000, Duration: 5_000, Kind: 2, Status: "OK",
			Resource: molesignal.Resource{Attributes: map[string]any{"host.name": "h1"}}},
		{SpanID: "b", ParentSpanID: &parent, Service: "db", Operation: "SELECT", StartTime: 3_000, Duration: 1_000, Kind: 3,
			Status: "ERROR", Late: true, Events: []molesignal.SpanEvent{{Time: 3_500, Name: "exception"}}},
	}}

	frame := TraceFrame(trace)

	if frame.Meta.PreferredVisualization != data.VisTypeTrace {
		t.Errorf("meta %+v", frame.Meta)
	}

	row := func(name string, at int) any {
		field, _ := frame.FieldByName(name)
		return field.At(at)
	}

	if row("startTime", 0) != 2.0 || row("duration", 0) != 5.0 {
		t.Errorf("times are in milliseconds: %v %v", row("startTime", 0), row("duration", 0))
	}

	if row("kind", 1) != "client" || row("statusCode", 1) != int64(2) || row("parentSpanID", 1) != "a" {
		t.Errorf("kind %v status %v parent %v", row("kind", 1), row("statusCode", 1), row("parentSpanID", 1))
	}

	if string(row("serviceTags", 0).(json.RawMessage)) != `[{"key":"host.name","value":"h1"}]` {
		t.Errorf("service tags %s", row("serviceTags", 0))
	}

	if string(row("warnings", 1).(json.RawMessage)) != `["This span arrived late."]` {
		t.Errorf("warnings %s", row("warnings", 1))
	}
}

func TestServiceGraphSumsBucketsPerEdge(t *testing.T) {
	p95 := int64(20_000)
	graph := &molesignal.ServiceGraph{Edges: []molesignal.GraphEdge{
		{ClientService: "web", ServerService: "api", RequestCount: 60, ErrorCount: 6, P95Us: &p95},
		{ClientService: "web", ServerService: "api", RequestCount: 60, ErrorCount: 0},
	}}

	frames := ServiceGraph(graph, 60)
	nodes, edges := frames[0], frames[1]

	if nodes.Rows() != 2 || edges.Rows() != 1 {
		t.Fatalf("nodes %d edges %d", nodes.Rows(), edges.Rows())
	}

	// api, then web: api served 120 requests in a minute, 5% failed.
	if rate := nodes.Fields[2].At(0); rate != 2.0 {
		t.Errorf("rate %v", rate)
	}

	if failed := nodes.Fields[5].At(0); failed != 0.05 {
		t.Errorf("failed %v", failed)
	}

	if p95 := edges.Fields[4].At(0); p95 != 20.0 {
		t.Errorf("p95 %v", p95)
	}
}

func TestREDReadsMeasuresPerSecondAndInMilliseconds(t *testing.T) {
	errors := int64(6)
	p95 := 40_000.0
	red := &molesignal.RED{BucketMicros: 60_000_000, Buckets: []molesignal.REDBucket{
		{StartMicros: 1790000000000000, Figures: molesignal.Figures{Requests: 120, Errors: &errors, P95Time: &p95}},
	}}

	cases := map[string]float64{MeasureRate: 2, MeasureErrors: 0.1, MeasureErrorRatio: 0.05, MeasureP95: 40}

	for measure, want := range cases {
		frame, err := RED(red, measure, "")

		if err != nil {
			t.Fatal(err)
		}

		if got, _ := frame.Fields[1].ConcreteAt(0); got != want {
			t.Errorf("%s: got %v, want %v", measure, got, want)
		}
	}

	if _, err := RED(red, "latency", ""); err == nil {
		t.Error("an unknown measure is refused")
	}
}

func TestIncidentsOverlappingTheWindowBecomeRegions(t *testing.T) {
	from, to := time.Unix(1790000000, 0), time.Unix(1790003600, 0)
	resolved := to.Add(-time.Minute).UnixMicro()
	incidents := []molesignal.Incident{
		{Summary: "high errors", Severity: "critical", Status: "resolved", CreatedAt: from.Add(time.Minute).UnixMicro(), ResolvedAt: &resolved},
		{Summary: "old", CreatedAt: from.Add(-48 * time.Hour).UnixMicro(), ResolvedAt: ptr(from.Add(-47 * time.Hour).UnixMicro())},
		{Summary: "open", CreatedAt: from.Add(time.Hour / 2).UnixMicro(), AffectedServices: []string{"api"}},
	}

	events := FromIncidents(incidents, from, to, "")

	if len(events) != 2 {
		t.Fatalf("events %+v", events)
	}

	if !events[1].End.Equal(to) {
		t.Errorf("an open incident runs to the end of the window: %v", events[1].End)
	}

	if only := FromIncidents(incidents, from, to, "api"); len(only) != 1 || only[0].Title != "open" {
		t.Errorf("service filter %+v", only)
	}
}

func ptr[T any](value T) *T { return &value }
