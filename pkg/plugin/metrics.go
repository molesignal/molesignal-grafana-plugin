package plugin

import (
	"context"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/frames"
	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

const (
	defaultPromRows = 100_000
	maxPromRows     = 1_000_000
	defaultSQLRows  = 10_000
	maxSQLRows      = 1_000_000
)

// promql runs a PromQL query: a range query at Grafana's interval, or the
// value at the end of the window for an instant query.
func (d *Datasource) promql(ctx context.Context, r request) backend.DataResponse {
	if strings.TrimSpace(r.model.Expr) == "" {
		return backend.DataResponse{}
	}

	values := d.intervals(r)
	statement := replaceIntervals(r.model.Expr, values)

	query := molesignal.QueryRequest{
		Language:  "promql",
		Statement: statement,
		TimeRange: molesignal.TimeRange{Start: r.from(), End: r.to()},
	}

	if !r.model.Instant {
		step := promStep(r.query.Interval, r.model.MinStep, r.span())
		query.Step = step.Microseconds()
		query.TimeRange.Start = alignDown(r.query.TimeRange.From, step).UnixMicro()
		query.Limit = r.limit(defaultPromRows, maxPromRows)
	}

	result, err := d.client.Query(ctx, query, d.clusters(r.model))

	if err != nil {
		return failed(err)
	}

	var series data.Frames

	if r.model.Instant {
		series, err = frames.PromQLInstant(result, r.model.LegendFormat, statement, r.query.TimeRange.To)
	} else {
		series, err = frames.PromQLRange(result, r.model.LegendFormat, statement)
	}

	if err != nil {
		return failed(err)
	}

	link := d.webLink("/metrics", url.Values{"promql": {statement}}, r.query.TimeRange.From, r.query.TimeRange.To)

	for _, frame := range series {
		addLinks(frame.Fields[1], link)
	}

	if r.model.Format == "table" {
		series = seriesTable(series)
	}

	response := backend.DataResponse{Frames: series}

	if r.model.Exemplars && !r.model.Instant {
		response.Frames = append(response.Frames, d.exemplars(ctx, r, statement)...)
	}

	return response
}

// exemplars reads the exemplars of a range query; a failure leaves them out
// rather than failing the series.
func (d *Datasource) exemplars(ctx context.Context, r request, statement string) data.Frames {
	start := float64(r.query.TimeRange.From.UnixMilli()) / 1000
	end := float64(r.query.TimeRange.To.UnixMilli()) / 1000

	all, err := d.client.Exemplars(ctx, statement, start, end)

	if err != nil || len(all) == 0 {
		return nil
	}

	link := d.traceLink()

	return data.Frames{frames.Exemplars(all, &link)}
}

// seriesTable lays series out as one table: time, the labels, and the value.
func seriesTable(series data.Frames) data.Frames {
	labelNames := map[string]bool{}

	for _, frame := range series {
		for name := range frame.Fields[1].Labels {
			labelNames[name] = true
		}
	}

	names := make([]string, 0, len(labelNames))

	for name := range labelNames {
		names = append(names, name)
	}

	sort.Strings(names)

	table := data.NewFrame("", data.NewField("Time", nil, []time.Time{}))

	for _, name := range names {
		table.Fields = append(table.Fields, data.NewField(name, nil, []string{}))
	}

	table.Fields = append(table.Fields, data.NewField("Value", nil, []*float64{}))

	for _, frame := range series {
		labels := frame.Fields[1].Labels

		for row := 0; row < frame.Fields[0].Len(); row++ {
			values := []any{frame.Fields[0].At(row)}

			for _, name := range names {
				values = append(values, labels[name])
			}

			values = append(values, frame.Fields[1].At(row))
			table.AppendRow(values...)
		}
	}

	if len(series) > 0 {
		table.Meta = series[0].Meta
	}

	return data.Frames{table}
}

// sql runs a SQL statement planned against its stream and shapes the answer
// as a table, time series or log lines.
func (d *Datasource) sql(ctx context.Context, r request) backend.DataResponse {
	if strings.TrimSpace(r.model.Expr) == "" {
		return backend.DataResponse{}
	}

	statement, err := replaceSQLMacros(r.model.Expr, r.query.TimeRange.From, r.query.TimeRange.To, d.intervals(r))

	if err != nil {
		return invalid(err.Error())
	}

	stream := strings.TrimSpace(r.model.Stream)

	if stream == "" {
		stream = streamOf(statement)
	}

	if stream == "" {
		return invalid("name the stream the statement reads, or choose it above the editor")
	}

	streamType := r.model.StreamType

	if streamType == "" {
		streamType = "logs"
	}

	result, err := d.client.Query(ctx, molesignal.QueryRequest{
		Language:  "sql",
		Statement: statement,
		TimeRange: molesignal.TimeRange{Start: r.from(), End: r.to()},
		Stream:    &molesignal.StreamHint{Name: stream, StreamType: streamType},
		Limit:     r.limit(defaultSQLRows, maxSQLRows),
	}, d.clusters(r.model))

	if err != nil {
		return failed(err)
	}

	switch r.model.Format {
	case "time_series":
		frame, err := frames.TimeSeries(result, statement)

		if err != nil {
			return invalid(err.Error())
		}

		return backend.DataResponse{Frames: data.Frames{frame}}
	case "logs":
		link := d.traceLink()
		frame := frames.LogLines(frames.Records(result), d.logFields(), statement, &link)

		return backend.DataResponse{Frames: data.Frames{frame}}
	default:
		return backend.DataResponse{Frames: data.Frames{frames.Table(result, statement)}}
	}
}

var fromClause = regexp.MustCompile(`(?i)\bfrom\s+(?:"((?:[^"]|"")+)"|([A-Za-z_][A-Za-z0-9_.-]*))`)

// streamOf is the first table a statement reads from: the stream it is
// planned against when the query names none.
func streamOf(statement string) string {
	found := fromClause.FindStringSubmatch(statement)

	if found == nil {
		return ""
	}

	if found[1] != "" {
		return strings.ReplaceAll(found[1], `""`, `"`)
	}

	return found[2]
}

// intervals are the values of Grafana's interval variables for a query.
func (d *Datasource) intervals(r request) intervals {
	interval := max(r.query.Interval, time.Second)

	return intervals{
		interval:     interval,
		rateInterval: rateInterval(interval, d.settings.Scrape()),
		span:         r.span(),
	}
}
