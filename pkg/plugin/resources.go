package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// maxLookupValues is the most values a lookup offers a picker.
const maxLookupValues = 500

// routes are the lookups of the query and variable editors. Each reads one
// thing; none forwards a request to MoleSignal as it came, so a Grafana user
// cannot reach any other MoleSignal API with the datasource's token.
func (d *Datasource) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /streams", d.handle(d.lookupStreams))
	mux.HandleFunc("GET /metrics", d.handle(d.lookupMetrics))
	mux.HandleFunc("GET /capabilities/{language}", d.handle(d.lookupCapabilities))
	mux.HandleFunc("GET /label-values", d.handle(d.lookupLabelValues))
	mux.HandleFunc("GET /field-values", d.handle(d.lookupFieldValues))
	mux.HandleFunc("GET /sql-values", d.handle(d.lookupSQLValues))
	mux.HandleFunc("GET /settings", d.handle(d.lookupSettings))

	return mux
}

type lookup func(*http.Request) (any, error)

// errLookup is a lookup asked for wrongly.
var errLookup = errors.New("bad lookup")

func (d *Datasource) handle(read lookup) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.broken != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": d.broken.Error()})
			return
		}

		value, err := read(r)

		switch {
		case errors.Is(err, errLookup):
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		case err != nil:
			writeJSON(w, httpStatusOf(err), map[string]string{"message": err.Error()})
		default:
			writeJSON(w, http.StatusOK, value)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

type streamInfo struct {
	Name   string                   `json:"name"`
	Type   string                   `json:"type"`
	Fields []molesignal.StreamField `json:"fields"`
}

// lookupStreams lists the streams, of one type when `type` names it.
func (d *Datasource) lookupStreams(r *http.Request) (any, error) {
	streams, err := d.client.Streams(r.Context())

	if err != nil {
		return nil, err
	}

	wanted := r.URL.Query().Get("type")
	infos := []streamInfo{}

	for _, stream := range streams {
		if wanted == "" || stream.StreamType == wanted {
			infos = append(infos, streamInfo{Name: stream.Name, Type: stream.StreamType, Fields: stream.Schema.Fields})
		}
	}

	sort.Slice(infos, func(i, j int) bool { return infos[i].Name < infos[j].Name })

	return infos, nil
}

// lookupMetrics lists the metrics whose names contain `q`.
func (d *Datasource) lookupMetrics(r *http.Request) (any, error) {
	page, err := d.client.Metrics(r.Context(), r.URL.Query().Get("q"), 100, "")

	if err != nil {
		return nil, err
	}

	return page.Items, nil
}

// lookupCapabilities reads the functions an editor completes.
func (d *Datasource) lookupCapabilities(r *http.Request) (any, error) {
	language := r.PathValue("language")

	if language != "promql" && language != "sql" {
		return nil, fmt.Errorf("%w: no capabilities of %q", errLookup, language)
	}

	return d.client.Capability(r.Context(), language)
}

// lookupLabelValues lists the values a metric's label takes in the window.
func (d *Datasource) lookupLabelValues(r *http.Request) (any, error) {
	params := r.URL.Query()
	metric, label := params.Get("metric"), params.Get("label")

	if metric == "" || label == "" {
		return nil, fmt.Errorf("%w: name the metric and the label", errLookup)
	}

	return d.variableValues(r, molesignal.VariableSpec{
		Name:  label,
		Query: fmt.Sprintf("label_values(%s, %s)", metric, label),
		Kind:  "query",
	})
}

// lookupSQLValues lists the values of the first column of a SQL statement.
func (d *Datasource) lookupSQLValues(r *http.Request) (any, error) {
	params := r.URL.Query()
	statement, stream := params.Get("sql"), params.Get("stream")

	if statement == "" {
		return nil, fmt.Errorf("%w: write the statement", errLookup)
	}

	if stream == "" {
		stream = streamOf(statement)
	}

	streamType := params.Get("streamType")

	if streamType == "" {
		streamType = "logs"
	}

	return d.variableValues(r, molesignal.VariableSpec{
		Name:   "values",
		Query:  statement,
		Kind:   "sql",
		Stream: &molesignal.StreamHint{Name: stream, StreamType: streamType},
	})
}

func (d *Datasource) variableValues(r *http.Request, spec molesignal.VariableSpec) (any, error) {
	from, to := window(r)

	values, err := d.client.ResolveVariable(r.Context(), molesignal.VariableRequest{
		Variable:  spec,
		TimeRange: molesignal.TimeRange{Start: from, End: to},
		Limit:     maxLookupValues,
	})

	if err != nil {
		return nil, err
	}

	if values.Values == nil {
		return []string{}, nil
	}

	return values.Values, nil
}

type fieldValue struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

// lookupFieldValues lists the commonest values of a field of a logs stream.
func (d *Datasource) lookupFieldValues(r *http.Request) (any, error) {
	params := r.URL.Query()
	stream, field := params.Get("stream"), params.Get("field")

	if stream == "" {
		stream = d.settings.LogsStream
	}

	if stream == "" || field == "" {
		return nil, fmt.Errorf("%w: name the stream and the field", errLookup)
	}

	from, to := window(r)

	stats, err := d.client.LogFieldStats(r.Context(), molesignal.FieldStatsRequest{
		Stream:     stream,
		From:       from,
		To:         to,
		Expression: strings.TrimSpace(params.Get("expression")),
		Field:      field,
	})

	if err != nil {
		return nil, err
	}

	values := make([]fieldValue, 0, len(stats.Top))

	for _, top := range stats.Top {
		values = append(values, fieldValue{Value: top.Value, Count: top.Count})
	}

	return values, nil
}

type editorSettings struct {
	LogsStream string `json:"logsStream"`
	WebURL     string `json:"webUrl"`
}

// lookupSettings tells the editors the defaults the backend applies.
func (d *Datasource) lookupSettings(*http.Request) (any, error) {
	return editorSettings{LogsStream: d.settings.LogsStream, WebURL: d.settings.WebURL}, nil
}

// window is the window a lookup reads, in microseconds: `from` and `to` in
// epoch milliseconds as Grafana writes them, the last hour without them.
func window(r *http.Request) (int64, int64) {
	params := r.URL.Query()
	now := time.Now()
	to := now.UnixMicro()
	from := now.Add(-time.Hour).UnixMicro()

	if millis, err := strconv.ParseInt(params.Get("to"), 10, 64); err == nil {
		to = millis * 1000
	}

	if millis, err := strconv.ParseInt(params.Get("from"), 10, 64); err == nil {
		from = millis * 1000
	}

	return from, to
}
