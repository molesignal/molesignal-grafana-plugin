// Package frames turns MoleSignal answers into the data frames Grafana
// draws: time series, tables, log lines, traces and node graphs.
package frames

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

const (
	timestampColumn = "_timestamp"
	valueColumn     = "value"
	metricNameLabel = "__name__"
	// legendAuto asks for the name Grafana would give the series itself.
	legendAuto = "__auto"
)

var legendTemplate = regexp.MustCompile(`\{\{\s*(.+?)\s*\}\}`)

type series struct {
	labels data.Labels
	times  []time.Time
	values []*float64
}

// PromQLRange turns a PromQL range answer, a row per series and step
// (`_timestamp`, `value`, then the labels), into a frame per series.
func PromQLRange(result *molesignal.QueryResult, legend, executed string) (data.Frames, error) {
	timeAt := columnIndex(result.Columns, timestampColumn)
	valueAt := columnIndex(result.Columns, valueColumn)

	if timeAt < 0 || valueAt < 0 {
		return nil, fmt.Errorf("the PromQL answer has no %s and %s columns", timestampColumn, valueColumn)
	}

	all := groupSeries(result, valueAt, func(row []any) (time.Time, bool) {
		return MicrosToTime(row[timeAt])
	})

	return seriesFrames(all, legend, executed), nil
}

// PromQLInstant turns a PromQL answer at one moment, a row per series
// (`value`, then the labels), into a frame per series with one point at `at`.
func PromQLInstant(result *molesignal.QueryResult, legend, executed string, at time.Time) (data.Frames, error) {
	valueAt := columnIndex(result.Columns, valueColumn)

	if valueAt < 0 {
		return nil, fmt.Errorf("the PromQL answer has no %s column", valueColumn)
	}

	all := groupSeries(result, valueAt, func([]any) (time.Time, bool) { return at, true })

	return seriesFrames(all, legend, executed), nil
}

func groupSeries(result *molesignal.QueryResult, valueAt int, momentOf func([]any) (time.Time, bool)) []*series {
	var order []*series
	byKey := map[string]*series{}

	for _, row := range result.Rows {
		if len(row) != len(result.Columns) {
			continue
		}

		moment, ok := momentOf(row)

		if !ok {
			continue
		}

		labels := data.Labels{}

		for at, column := range result.Columns {
			if at == valueAt || column == timestampColumn {
				continue
			}

			if text, ok := row[at].(string); ok {
				labels[column] = text
			}
		}

		key := labels.String()
		current, seen := byKey[key]

		if !seen {
			current = &series{labels: labels}
			byKey[key] = current
			order = append(order, current)
		}

		current.times = append(current.times, moment)
		current.values = append(current.values, FloatOf(row[valueAt]))
	}

	return order
}

func seriesFrames(all []*series, legend, executed string) data.Frames {
	frames := make(data.Frames, 0, len(all))

	for _, one := range all {
		sort.Sort(byTime(*one))

		value := data.NewField(data.TimeSeriesValueFieldName, one.labels, one.values)
		value.Config = &data.FieldConfig{DisplayNameFromDS: SeriesName(legend, one.labels, executed)}

		frame := data.NewFrame("", data.NewField(data.TimeSeriesTimeFieldName, nil, one.times), value)
		frame.Meta = &data.FrameMeta{
			Type:                data.FrameTypeTimeSeriesMulti,
			TypeVersion:         data.FrameTypeVersion{0, 1},
			ExecutedQueryString: executed,
		}
		frames = append(frames, frame)
	}

	return frames
}

type byTime series

func (s byTime) Len() int           { return len(s.times) }
func (s byTime) Less(i, j int) bool { return s.times[i].Before(s.times[j]) }
func (s byTime) Swap(i, j int) {
	s.times[i], s.times[j] = s.times[j], s.times[i]
	s.values[i], s.values[j] = s.values[j], s.values[i]
}

// SeriesName names a series the way the Prometheus datasource does: by the
// legend format, `{{label}}` standing for a label's value, or by the metric
// and its labels when the format is empty or `__auto`.
func SeriesName(legend string, labels data.Labels, executed string) string {
	if legend != "" && legend != legendAuto {
		return legendTemplate.ReplaceAllStringFunc(legend, func(match string) string {
			name := legendTemplate.FindStringSubmatch(match)[1]
			return labels[name]
		})
	}

	if len(labels) == 0 {
		return executed
	}

	keys := make([]string, 0, len(labels))

	for key := range labels {
		if key != metricNameLabel {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))

	for _, key := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%q", key, labels[key]))
	}

	body := ""

	if len(pairs) > 0 {
		body = "{" + strings.Join(pairs, ", ") + "}"
	}

	return labels[metricNameLabel] + body
}

// Exemplars turns the exemplars of a PromQL query into the frame the time
// series panel marks them with; `traceLink` goes on the trace id.
func Exemplars(all []molesignal.ExemplarSeries, traceLink *data.DataLink) *data.Frame {
	keys := map[string]bool{}

	for _, one := range all {
		for key := range one.SeriesLabels {
			keys[key] = true
		}

		for _, exemplar := range one.Exemplars {
			for key := range exemplar.Labels {
				keys[key] = true
			}
		}
	}

	names := make([]string, 0, len(keys))

	for key := range keys {
		names = append(names, key)
	}

	sort.Strings(names)

	times := []time.Time{}
	values := []float64{}
	columns := make([][]string, len(names))

	for _, one := range all {
		for _, exemplar := range one.Exemplars {
			times = append(times, time.UnixMilli(int64(exemplar.Timestamp*1000)).UTC())
			values = append(values, exemplar.Value)

			for at, name := range names {
				value, ok := exemplar.Labels[name]

				if !ok {
					value = one.SeriesLabels[name]
				}

				columns[at] = append(columns[at], value)
			}
		}
	}

	frame := data.NewFrame("exemplar",
		data.NewField(data.TimeSeriesTimeFieldName, nil, times),
		data.NewField(data.TimeSeriesValueFieldName, nil, values),
	)

	for at, name := range names {
		field := data.NewField(name, nil, columns[at])

		if traceLink != nil && isTraceIDName(name) {
			field.Config = &data.FieldConfig{Links: []data.DataLink{*traceLink}}
		}

		frame.Fields = append(frame.Fields, field)
	}

	frame.Meta = &data.FrameMeta{DataTopic: data.DataTopicAnnotations}

	return frame
}

func isTraceIDName(name string) bool {
	switch strings.ToLower(name) {
	case "trace_id", "traceid", "trace.id":
		return true
	default:
		return false
	}
}

func columnIndex(columns []string, name string) int {
	for at, column := range columns {
		if column == name {
			return at
		}
	}

	return -1
}
