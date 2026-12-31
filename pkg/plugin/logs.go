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
	defaultLogLines = 1_000
	maxLogLines     = 5_000
	contextLines    = 50
	// maxBuckets is the most bars MoleSignal counts in one histogram.
	maxBuckets = 512
)

// logFields name the fields a log line is read from.
func (d *Datasource) logFields() frames.LogFields {
	return frames.LogFields{
		Message: d.settings.LogMessageField,
		Level:   d.settings.LogLevelField,
		TraceID: d.settings.TraceIDField,
	}
}

// logStream is the stream of a logs query: its own, or the datasource's.
func (d *Datasource) logStream(r request) string {
	if stream := strings.TrimSpace(r.model.Stream); stream != "" {
		return stream
	}

	return d.settings.LogsStream
}

// logs reads the newest records a field query matches in a logs stream.
func (d *Datasource) logs(ctx context.Context, r request) backend.DataResponse {
	stream := d.logStream(r)

	if stream == "" {
		return invalid("choose a logs stream")
	}

	limit := r.limit(defaultLogLines, maxLogLines)

	page, err := d.client.Logs(ctx, molesignal.LogsRequest{
		Stream:     stream,
		From:       r.from(),
		To:         r.to(),
		Expression: strings.TrimSpace(r.model.Expr),
		Limit:      limit,
	})

	if err != nil {
		return failed(err)
	}

	traceLink := d.traceLink()
	frame := frames.LogLines(page.Items, d.logFields(), r.model.Expr, &traceLink)

	if trace := frame.Fields; len(trace) > 5 {
		addLinks(trace[5], d.webTraceLink())
	}

	addLinks(frame.Fields[1], d.webLink("/logs", url.Values{"stream": {stream}, "q": {r.model.Expr}}, r.query.TimeRange.From, r.query.TimeRange.To))

	if page.HasMore {
		frame.AppendNotices(data.Notice{
			Severity: data.NoticeSeverityInfo,
			Text:     fmt.Sprintf("Showing the newest %d records. Narrow the query or raise its line limit to see more.", limit),
		})
	}

	return backend.DataResponse{Frames: data.Frames{frame}}
}

// logsVolume counts the records of a logs query in bars across its window,
// for Explore's log volume.
func (d *Datasource) logsVolume(ctx context.Context, r request) backend.DataResponse {
	stream := d.logStream(r)

	if stream == "" {
		return invalid("choose a logs stream")
	}

	bucket := bucketWidth(r.query.Interval, r.span())

	histogram, err := d.client.LogHistogram(ctx, molesignal.LogHistogramRequest{
		Stream:       stream,
		From:         r.from(),
		To:           r.to(),
		Expression:   strings.TrimSpace(r.model.Expr),
		BucketMicros: bucket.Microseconds(),
		OriginMicros: alignDown(r.query.TimeRange.From, bucket).UnixMicro(),
	})

	if err != nil {
		return failed(err)
	}

	if histogram.Unavailable != "" {
		return invalid(fmt.Sprintf("MoleSignal could not count the records (%s)", histogram.Unavailable))
	}

	return backend.DataResponse{Frames: frames.LogVolume(histogram, r.model.Expr)}
}

// logsContext reads the records of the stream just before or after the
// moment of a log line, for Explore's log context.
func (d *Datasource) logsContext(ctx context.Context, r request) backend.DataResponse {
	stream := d.logStream(r)

	if stream == "" || r.model.ContextTimestamp == 0 {
		return invalid("log context needs the stream and the moment of a line")
	}

	limit := r.limit(contextLines, maxLogLines)

	around, err := d.client.SearchAround(ctx, molesignal.SearchAroundRequest{
		EventTime:  r.model.ContextTimestamp,
		Stream:     stream,
		StreamType: "logs",
		Before:     limit,
		After:      limit,
	})

	if err != nil {
		return failed(err)
	}

	result := around.Before

	if r.model.ContextDirection == "forward" {
		result = around.After
	}

	traceLink := d.traceLink()
	frame := frames.LogLines(frames.Records(&result), d.logFields(), "", &traceLink)

	return backend.DataResponse{Frames: data.Frames{frame}}
}

// bucketWidth is the width of a histogram bar: Grafana's interval, wide
// enough that the window needs no more bars than MoleSignal counts.
func bucketWidth(interval, span time.Duration) time.Duration {
	width := max(interval, time.Second)

	if narrowest := span/(maxBuckets-1) + time.Millisecond; width < narrowest {
		width = narrowest
	}

	return width.Truncate(time.Millisecond)
}
