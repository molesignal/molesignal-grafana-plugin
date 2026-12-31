package frames

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// eventIDField is MoleSignal's own identity of a record, never shown.
const eventIDField = "_event_id"

// LogFields name the fields of a record a log line is read from.
type LogFields struct {
	Message string
	Level   string
	TraceID string
}

// LogLines turns log records into a frame of the log-lines data plane
// contract. A record's trace id also goes in a `traceID` field, which carries
// `traceLink`.
func LogLines(records []map[string]any, fields LogFields, executed string, traceLink *data.DataLink) *data.Frame {
	timestamps := make([]time.Time, 0, len(records))
	bodies := make([]string, 0, len(records))
	severities := make([]*string, 0, len(records))
	ids := make([]string, 0, len(records))
	labels := make([]json.RawMessage, 0, len(records))
	traces := make([]*string, 0, len(records))
	hasTrace := false

	for _, record := range records {
		moment, ok := MicrosToTime(record[timestampColumn])

		if !ok {
			continue
		}

		rest := make(map[string]any, len(record))

		for key, value := range record {
			if key != timestampColumn && key != eventIDField && key != fields.Message && value != nil {
				rest[key] = value
			}
		}

		body := ""

		if message, ok := record[fields.Message]; ok && message != nil {
			body = TextOf(message)
		} else {
			body = TextOf(rest)
		}

		var severity *string

		if level, ok := record[fields.Level]; ok && level != nil {
			text := TextOf(level)
			severity = &text
		}

		var trace *string

		if id, ok := record[fields.TraceID].(string); ok && id != "" {
			trace = &id
			hasTrace = true
		}

		encoded, _ := json.Marshal(rest)

		timestamps = append(timestamps, moment)
		bodies = append(bodies, body)
		severities = append(severities, severity)
		ids = append(ids, lineID(moment, record))
		labels = append(labels, encoded)
		traces = append(traces, trace)
	}

	frame := data.NewFrame("",
		data.NewField("timestamp", nil, timestamps),
		data.NewField("body", nil, bodies),
		data.NewField("severity", nil, severities),
		data.NewField("id", nil, ids),
		data.NewField("labels", nil, labels),
	)

	if hasTrace {
		field := data.NewField("traceID", nil, traces)

		if traceLink != nil {
			field.Config = &data.FieldConfig{DisplayName: "Trace", Links: []data.DataLink{*traceLink}}
		}

		frame.Fields = append(frame.Fields, field)
	}

	frame.Meta = &data.FrameMeta{
		Type:                   data.FrameTypeLogLines,
		TypeVersion:            data.FrameTypeVersion{0, 0},
		PreferredVisualization: data.VisTypeLogs,
		ExecutedQueryString:    executed,
	}

	return frame
}

// lineID is an identity a record keeps across reads: its moment and a hash
// of its fields, which Go writes in one order.
func lineID(moment time.Time, record map[string]any) string {
	encoded, _ := json.Marshal(record)
	hash := fnv.New64a()
	_, _ = hash.Write(encoded)

	return fmt.Sprintf("%d_%016x", moment.UnixMicro(), hash.Sum64())
}

// Records reads the rows of a query answer as records by column name.
func Records(result *molesignal.QueryResult) []map[string]any {
	records := make([]map[string]any, 0, len(result.Rows))

	for _, row := range result.Rows {
		record := make(map[string]any, len(result.Columns))

		for at, column := range result.Columns {
			if at < len(row) {
				record[column] = row[at]
			}
		}

		records = append(records, record)
	}

	return records
}

// LogVolume turns a log histogram into the bars of Explore's log volume: the
// errors apart when MoleSignal could tell them, by the `level` label the
// volume colours bars with.
func LogVolume(histogram *molesignal.LogHistogram, executed string) data.Frames {
	moments := make([]time.Time, 0, len(histogram.Buckets))
	errors := make([]float64, 0, len(histogram.Buckets))
	rest := make([]float64, 0, len(histogram.Buckets))

	for _, bucket := range histogram.Buckets {
		moments = append(moments, time.UnixMicro(bucket.StartMicros).UTC())

		if histogram.Split {
			errors = append(errors, float64(bucket.Errors))
			rest = append(rest, float64(bucket.Total-bucket.Errors))
		} else {
			rest = append(rest, float64(bucket.Total))
		}
	}

	volume := func(level string, values []float64) *data.Frame {
		value := data.NewField(data.TimeSeriesValueFieldName, data.Labels{"level": level}, values)
		value.Config = &data.FieldConfig{DisplayNameFromDS: level}

		frame := data.NewFrame("", data.NewField(data.TimeSeriesTimeFieldName, nil, moments), value)
		frame.Meta = &data.FrameMeta{
			Type:                data.FrameTypeTimeSeriesMulti,
			TypeVersion:         data.FrameTypeVersion{0, 1},
			ExecutedQueryString: executed,
		}

		return frame
	}

	frames := data.Frames{volume("unknown", rest)}

	if histogram.Split {
		frames = append(frames, volume("error", errors))
	}

	return frames
}
