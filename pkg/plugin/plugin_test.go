package plugin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// fakeMoleSignal answers the API calls a test registers and keeps what it
// was asked.
type fakeMoleSignal struct {
	mu       sync.Mutex
	answers  map[string]string
	statuses map[string]int
	asked    map[string][]map[string]any
	headers  map[string]http.Header
	queries  map[string][]string
}

func newFake(t *testing.T) (*fakeMoleSignal, *Datasource) {
	t.Helper()

	fake := &fakeMoleSignal{
		answers:  map[string]string{},
		statuses: map[string]int{},
		asked:    map[string][]map[string]any{},
		headers:  map[string]http.Header{},
		queries:  map[string][]string{},
	}
	server := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(server.Close)

	instance, err := NewDatasource(context.Background(), backend.DataSourceInstanceSettings{
		UID:                     "ms-uid",
		Name:                    "MoleSignal",
		URL:                     server.URL,
		JSONData:                json.RawMessage(`{"logsStream":"app"}`),
		DecryptedSecureJSONData: map[string]string{"apiToken": "mspat-test-secret"},
	})

	if err != nil {
		t.Fatal(err)
	}

	return fake, instance.(*Datasource)
}

func (f *fakeMoleSignal) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	path := strings.TrimPrefix(r.URL.Path, "/api/v1")
	raw, _ := io.ReadAll(r.Body)

	var body map[string]any

	_ = json.Unmarshal(raw, &body)
	f.asked[path] = append(f.asked[path], body)
	f.headers[path] = r.Header.Clone()
	f.queries[path] = append(f.queries[path], r.URL.RawQuery)

	answer, ok := f.answers[path]

	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not_found","message":"no route"}`))

		return
	}

	if status := f.statuses[path]; status != 0 {
		w.WriteHeader(status)
	}

	_, _ = w.Write([]byte(answer))
}

func (f *fakeMoleSignal) on(path, answer string) { f.answers[path] = answer }

func (f *fakeMoleSignal) last(path string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()

	asked := f.asked[path]

	if len(asked) == 0 {
		return nil
	}

	return asked[len(asked)-1]
}

var testWindow = backend.TimeRange{
	From: time.Date(2026, 10, 28, 10, 0, 30, 0, time.UTC),
	To:   time.Date(2026, 10, 28, 11, 0, 0, 0, time.UTC),
}

func run(t *testing.T, ds *Datasource, model string) backend.DataResponse {
	t.Helper()

	response, err := ds.QueryData(context.Background(), &backend.QueryDataRequest{
		Queries: []backend.DataQuery{{
			RefID:         "A",
			JSON:          json.RawMessage(model),
			TimeRange:     testWindow,
			Interval:      time.Minute,
			MaxDataPoints: 60,
		}},
	})

	if err != nil {
		t.Fatal(err)
	}

	return response.Responses["A"]
}

func TestPromQLAsksForGrafanasStepFromAnAlignedStart(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/query", `{"columns":["_timestamp","value","job"],"rows":[[1793181600000000, 1, "api"]],"scannedRows":1,"duration":1000}`)

	response := run(t, ds, `{"queryType":"promql","expr":"rate(http_requests_total[$__rate_interval])"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	body := fake.last("/query")

	if body["step"] != float64(60_000_000) {
		t.Errorf("step %v", body["step"])
	}

	if body["statement"] != "rate(http_requests_total[75s])" {
		t.Errorf("$__rate_interval is the interval plus a scrape: %v", body["statement"])
	}

	start := body["timeRange"].(map[string]any)["start"].(float64)

	if int64(start)%60_000_000 != 0 {
		t.Errorf("the start is not on a step: %v", start)
	}

	if got := fake.headers["/query"].Get("Authorization"); got != "Bearer mspat-test-secret" {
		t.Errorf("authorization %q", got)
	}

	if got := fake.headers["/query"].Get("Prefer"); got != "respond-sync" {
		t.Errorf("prefer %q", got)
	}

	if len(response.Frames) != 1 || len(response.Frames[0].Fields[1].Config.Links) != 1 {
		t.Errorf("one series with its MoleSignal link: %+v", response.Frames)
	}
}

func TestAnInstantPromQLQueryHasNoStep(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/query", `{"columns":["value","job"],"rows":[[1, "api"]]}`)

	response := run(t, ds, `{"queryType":"promql","expr":"up","instant":true}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	if _, ok := fake.last("/query")["step"]; ok {
		t.Error("an instant query sends no step")
	}
}

func TestSQLIsPlannedAgainstTheStreamItReads(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/query", `{"columns":["level","n"],"rows":[["error", 3]]}`)

	response := run(t, ds, `{"queryType":"sql","expr":"SELECT level, count(*) AS n FROM \"app-logs\" WHERE $__timeFilter(_timestamp) GROUP BY level"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	body := fake.last("/query")
	stream := body["stream"].(map[string]any)

	if stream["name"] != "app-logs" || stream["streamType"] != "logs" {
		t.Errorf("stream %v", stream)
	}

	if !strings.Contains(body["statement"].(string), "_timestamp >= to_timestamp_micros(") {
		t.Errorf("statement %v", body["statement"])
	}
}

func TestLogsSendTheFieldQueryAsText(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/web/logs", `{"items":[{"_timestamp":1793181600000000,"message":"boom","level":"error"}],"hasMore":true}`)

	response := run(t, ds, `{"queryType":"logs","expr":"level = 'error' AND timeout","limit":10}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	body := fake.last("/web/logs")

	if body["stream"] != "app" || body["expression"] != "level = 'error' AND timeout" || body["limit"] != float64(10) {
		t.Errorf("body %v", body)
	}

	frame := response.Frames[0]

	if frame.Meta.Type != data.FrameTypeLogLines || len(frame.Meta.Notices) != 1 {
		t.Errorf("a log frame telling there is more: %+v", frame.Meta)
	}
}

func TestMoleSignalsRefusalIsTheQuerysError(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/query", `{"error":"invalid","message":"promql parse: unexpected end of input"}`)
	fake.statuses["/query"] = http.StatusBadRequest

	response := run(t, ds, `{"queryType":"promql","expr":"sum("}`)

	if response.Error == nil || !strings.Contains(response.Error.Error(), "unexpected end of input") {
		t.Fatalf("error %v", response.Error)
	}

	if response.Status != backend.StatusBadRequest || response.ErrorSource != backend.ErrorSourceDownstream {
		t.Errorf("status %v source %v", response.Status, response.ErrorSource)
	}
}

func TestATraceIsReadInTheQuerysWindow(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/web/trace/abc", `{"traceId":"abc","spans":[{"spanId":"s1","service":"api","operation":"GET /","startTime":1,"duration":2,"kind":2,"status":"OK","resource":{"attributes":{}},"scope":{},"attributes":{},"events":[],"links":[]}]}`)

	response := run(t, ds, `{"queryType":"trace","traceId":"abc"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	if query := fake.queries["/web/trace/abc"][0]; !strings.Contains(query, "from=") || !strings.Contains(query, "to=") {
		t.Errorf("query %q", query)
	}

	if response.Frames[0].Meta.PreferredVisualization != data.VisTypeTrace {
		t.Error("a trace frame")
	}
}

func TestHealthNamesMissingPermissions(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/version", `{"version":"0.9.0"}`)
	fake.on("/iam/capabilities", `{"organizationId":"o1","permissions":["streams.read"]}`)

	result, err := ds.CheckHealth(context.Background(), &backend.CheckHealthRequest{})

	if err != nil {
		t.Fatal(err)
	}

	if result.Status != backend.HealthStatusError || !strings.Contains(result.Message, "streams.query") {
		t.Errorf("result %+v", result)
	}

	fake.on("/iam/capabilities", `{"organizationId":"o1","permissions":["streams.query","streams.read"]}`)
	fake.on("/streams", `[{"name":"app","streamType":"logs","schema":{"fields":[]}},{"name":"m","streamType":"metrics","schema":{"fields":[]}}]`)
	fake.on("/web/traces", `{"items":[],"hasMore":false}`)

	result, _ = ds.CheckHealth(context.Background(), &backend.CheckHealthRequest{})

	if result.Status != backend.HealthStatusError || !strings.Contains(result.Message, "does not read field queries") {
		t.Errorf("a MoleSignal that ignores the field query is refused: %+v", result)
	}

	fake.on("/web/traces", `{"error":"invalid","message":"the field query cannot read: ("}`)
	fake.statuses["/web/traces"] = http.StatusBadRequest

	result, _ = ds.CheckHealth(context.Background(), &backend.CheckHealthRequest{})

	if result.Status != backend.HealthStatusOk || !strings.Contains(result.Message, "0.9.0: 1 logs, 1 metrics and 0 traces") {
		t.Errorf("result %+v", result)
	}
}

func TestAnInstanceWithoutATokenSaysSo(t *testing.T) {
	instance, err := NewDatasource(context.Background(), backend.DataSourceInstanceSettings{URL: "https://ms.example"})

	if err != nil {
		t.Fatal(err)
	}

	result, _ := instance.(*Datasource).CheckHealth(context.Background(), &backend.CheckHealthRequest{})

	if result.Status != backend.HealthStatusError || !strings.Contains(result.Message, "token") {
		t.Errorf("result %+v", result)
	}
}

type captured struct {
	status int
	body   []byte
}

func (c *captured) Send(response *backend.CallResourceResponse) error {
	c.status = response.Status
	c.body = append(c.body, response.Body...)

	return nil
}

func callLookup(t *testing.T, ds *Datasource, path string) captured {
	t.Helper()

	var sent captured

	err := ds.CallResource(context.Background(), &backend.CallResourceRequest{
		Method: http.MethodGet,
		Path:   strings.SplitN(path, "?", 2)[0],
		URL:    path,
	}, &sent)

	if err != nil {
		t.Fatal(err)
	}

	return sent
}

func TestLookupsReadOneThingEach(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/streams", `[{"name":"b","streamType":"logs","schema":{"fields":[{"name":"level","dataType":"utf8"}]}},{"name":"m","streamType":"metrics","schema":{"fields":[]}},{"name":"a","streamType":"logs","schema":{"fields":[]}}]`)

	sent := callLookup(t, ds, "streams?type=logs")

	if sent.status != http.StatusOK || !strings.HasPrefix(string(sent.body), `[{"name":"a"`) {
		t.Errorf("streams %d %s", sent.status, sent.body)
	}

	if sent := callLookup(t, ds, "capabilities/admin"); sent.status != http.StatusBadRequest {
		t.Errorf("only the editors' catalogs are read: %d", sent.status)
	}

	if sent := callLookup(t, ds, "iam/policies"); sent.status != http.StatusNotFound {
		t.Errorf("no other API is reachable: %d", sent.status)
	}
}

func TestAnnotationsReadTheChangeList(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/changes", `[
		{"id":"a1","kind":"annotation","at":1793181600000000,"end":1793181660000000,"title":"migration","description":"schema v2","tags":["db"]},
		{"id":"a2","kind":"annotation","at":1793181700000000,"title":"other","tags":["web"]}
	]`)

	response := run(t, ds, `{"queryType":"annotations","source":"annotations","stream":"app","tag":"db"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	if query := fake.queries["/changes"][0]; !strings.Contains(query, "kinds=annotation") || !strings.Contains(query, "stream=app") {
		t.Errorf("query %q", query)
	}

	frame := response.Frames[0]

	if frame.Rows() != 1 {
		t.Fatalf("rows %d", frame.Rows())
	}

	if title, _ := frame.Fields[2].ConcreteAt(0); title != "migration" {
		t.Errorf("title %v", title)
	}
}

func TestDeploymentsReadTheRolloutsOfTheChangeList(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/changes", `[{"id":"d1","kind":"deployment","at":1793181600000000,"service":"api","environment":"prod","version":"1.4.0","status":"succeeded"}]`)

	response := run(t, ds, `{"queryType":"annotations","source":"deployments","service":"api"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	query := fake.queries["/changes"][0]

	if !strings.Contains(query, "kinds=deployment%2C") || !strings.Contains(query, "services=api") {
		t.Errorf("query %q", query)
	}

	if title, _ := response.Frames[0].Fields[2].ConcreteAt(0); title != "api 1.4.0" {
		t.Errorf("title %v", title)
	}
}

func TestIncidentsReadTheIncidentListByWindowInMicroseconds(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/incidents", `[]`)

	response := run(t, ds, `{"queryType":"annotations","source":"incidents"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	query := fake.queries["/incidents"][0]

	if !strings.Contains(query, "scope=all") || !strings.Contains(query, "window=") || strings.Contains(query, "windowSecs") {
		t.Errorf("query %q", query)
	}
}

func TestLogsVolumeAsksAndReadsBucketTimes(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/web/logs/histogram", `{"bucketTime":60000000,"originTime":1793181600000000,"buckets":[{"startTime":1793181600000000,"total":4,"errors":1}],"split":true}`)

	response := run(t, ds, `{"queryType":"logs_volume","stream":"app"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	body := fake.last("/web/logs/histogram")

	if body["bucketTime"] == nil || body["originTime"] == nil || body["bucketMicros"] != nil {
		t.Errorf("body %v", body)
	}

	if len(response.Frames) == 0 || response.Frames[0].Rows() != 1 {
		t.Fatalf("frames %v", response.Frames)
	}
}

func TestREDAsksForBucketTimes(t *testing.T) {
	fake, ds := newFake(t)
	fake.on("/web/traces/red", `{"bucketTime":60000000,"originTime":1793181600000000,"total":{"requests":0},"buckets":[],"latency":[]}`)

	response := run(t, ds, `{"queryType":"red","measure":"rate"}`)

	if response.Error != nil {
		t.Fatal(response.Error)
	}

	if query := fake.queries["/web/traces/red"][0]; !strings.Contains(query, "bucketTime=") || !strings.Contains(query, "originTime=") {
		t.Errorf("query %q", query)
	}
}
