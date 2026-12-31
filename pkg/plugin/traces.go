package plugin

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/frames"
	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

const (
	defaultTraces = 100
	maxTraces     = 5_000
	// maxTraceWindow is the longest window MoleSignal looks for a trace in.
	maxTraceWindow = 31 * 24 * time.Hour
)

// trace reads one trace by its id, looking in the query's window.
func (d *Datasource) trace(ctx context.Context, r request) backend.DataResponse {
	traceID := strings.TrimSpace(r.model.TraceID)

	if traceID == "" {
		traceID = strings.TrimSpace(r.model.Expr)
	}

	if traceID == "" {
		return backend.DataResponse{}
	}

	from := r.query.TimeRange.From

	if r.span() > maxTraceWindow {
		from = r.query.TimeRange.To.Add(-maxTraceWindow)
	}

	trace, err := d.client.Trace(ctx, traceID, from.UnixMicro(), r.to())

	if molesignal.IsNotFound(err) || (err == nil && len(trace.Spans) == 0) {
		return invalid(fmt.Sprintf("no trace %s began in the time range", traceID))
	}

	if err != nil {
		return failed(err)
	}

	frame := frames.TraceFrame(trace)

	if trace.Truncated {
		frame.AppendNotices(data.Notice{
			Severity: data.NoticeSeverityWarning,
			Text:     "The trace has more spans than MoleSignal returns in one answer; some are missing.",
		})
	}

	return backend.DataResponse{Frames: data.Frames{frame}}
}

// traceSearch lists the traces a field query matches.
func (d *Datasource) traceSearch(ctx context.Context, r request) backend.DataResponse {
	page, err := d.client.Traces(ctx, molesignal.TraceListParams{
		From:       r.from(),
		To:         r.to(),
		Expression: strings.TrimSpace(r.model.Expr),
		Sort:       r.model.Sort,
		Limit:      r.limit(defaultTraces, maxTraces),
	})

	if err != nil {
		return failed(err)
	}

	frame := frames.TraceList(page, []data.DataLink{d.traceLink(), d.webTraceLink()})

	if len(frame.Fields) > 1 {
		addLinks(frame.Fields[1], d.webLink("/traces", url.Values{"q": {r.model.Expr}}, r.query.TimeRange.From, r.query.TimeRange.To))
	}

	return backend.DataResponse{Frames: data.Frames{frame}}
}

// red reads the rate, errors or duration of the requests a field query
// matches, as one series or one per value of the breakdown field.
func (d *Datasource) red(ctx context.Context, r request) backend.DataResponse {
	measure := r.model.Measure

	if measure == "" {
		measure = frames.MeasureRate
	}

	if !frames.IsMeasure(measure) {
		return invalid(fmt.Sprintf("unknown RED measure %q", measure))
	}

	bucket := bucketWidth(r.query.Interval, r.span())
	params := molesignal.REDParams{
		From:         r.from(),
		To:           r.to(),
		Expression:   strings.TrimSpace(r.model.Expr),
		BucketMicros: bucket.Microseconds(),
		OriginMicros: alignDown(r.query.TimeRange.From, bucket).UnixMicro(),
		Scope:        r.model.Scope,
		By:           strings.TrimSpace(r.model.Breakdown),
	}

	if params.By == "" {
		red, err := d.client.RED(ctx, params)

		if err != nil {
			return failed(err)
		}

		if red.Unavailable != "" {
			return invalid(fmt.Sprintf("MoleSignal could not read the figures (%s)", red.Unavailable))
		}

		frame, err := frames.RED(red, measure, r.model.Expr)

		if err != nil {
			return invalid(err.Error())
		}

		return backend.DataResponse{Frames: data.Frames{frame}}
	}

	breakdown, err := d.client.REDBreakdown(ctx, params)

	if err != nil {
		return failed(err)
	}

	if breakdown.Unavailable != "" {
		return invalid(fmt.Sprintf("MoleSignal could not read the figures (%s)", breakdown.Unavailable))
	}

	series, err := frames.REDBreakdown(breakdown, measure, r.model.Expr)

	if err != nil {
		return invalid(err.Error())
	}

	if breakdown.More && len(series) > 0 {
		series[0].AppendNotices(data.Notice{
			Severity: data.NoticeSeverityInfo,
			Text:     fmt.Sprintf("Showing the %d commonest values of %s.", len(series), breakdown.Field),
		})
	}

	return backend.DataResponse{Frames: series}
}

// serviceGraph reads the calls between services in the window.
func (d *Datasource) serviceGraph(ctx context.Context, r request) backend.DataResponse {
	graph, err := d.client.ServiceGraph(ctx, r.from(), r.to(), r.model.Service)

	if err != nil {
		return failed(err)
	}

	return backend.DataResponse{Frames: frames.ServiceGraph(graph, r.span().Seconds())}
}
