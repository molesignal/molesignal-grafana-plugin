package frames

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// MoleSignal writes every timestamp as microseconds since the epoch. A column
// is read as time when its name says so and every value is a moment between
// these two (2000-01-01 and 2100-01-01).
const (
	earliestMicros = 946_684_800_000_000
	latestMicros   = 4_102_444_800_000_000
)

type columnKind int

const (
	kindEmpty columnKind = iota
	kindNumber
	kindBool
	kindText
	kindJSON
	kindTime
)

// Table turns a query answer into one frame, each column typed by its values.
func Table(result *molesignal.QueryResult, executed string) *data.Frame {
	frame := data.NewFrame("")

	for at, name := range result.Columns {
		frame.Fields = append(frame.Fields, column(name, at, result.Rows))
	}

	frame.Meta = &data.FrameMeta{ExecutedQueryString: executed}

	return frame
}

// TimeSeries shapes a query answer as time series: a time column, number
// columns, and text columns that name the series. It answers an error for
// an answer without a time column or a number column.
func TimeSeries(result *molesignal.QueryResult, executed string) (*data.Frame, error) {
	frame := Table(result, executed)
	hasTime, hasNumber, hasText := false, false, false

	for _, field := range frame.Fields {
		switch field.Type() {
		case data.FieldTypeNullableTime:
			hasTime = true
		case data.FieldTypeNullableFloat64:
			hasNumber = true
		case data.FieldTypeNullableString:
			hasText = true
		}
	}

	if !hasTime || !hasNumber {
		return nil, fmt.Errorf("a time series needs a time column (such as _timestamp, or one named time) and a number column")
	}

	if len(frame.Fields) > 0 && frame.Fields[0].Type() != data.FieldTypeNullableTime {
		moveTimeFirst(frame)
	}

	if !hasText {
		frame.Meta.Type = data.FrameTypeTimeSeriesWide
		frame.Meta.TypeVersion = data.FrameTypeVersion{0, 1}

		return frame, nil
	}

	sortByTime(frame)

	wide, err := data.LongToWide(frame, &data.FillMissing{Mode: data.FillModeNull})

	if err != nil {
		return nil, fmt.Errorf("shape the answer as time series: %w", err)
	}

	wide.Meta = &data.FrameMeta{
		Type:                data.FrameTypeTimeSeriesWide,
		TypeVersion:         data.FrameTypeVersion{0, 1},
		ExecutedQueryString: executed,
	}

	return wide, nil
}

func column(name string, at int, rows [][]any) *data.Field {
	kind := kindOf(name, at, rows)

	switch kind {
	case kindNumber:
		values := make([]*float64, len(rows))

		for row := range rows {
			values[row] = FloatOf(cell(rows, row, at))
		}

		return data.NewField(name, nil, values)
	case kindBool:
		values := make([]*bool, len(rows))

		for row := range rows {
			if value, ok := cell(rows, row, at).(bool); ok {
				values[row] = &value
			}
		}

		return data.NewField(name, nil, values)
	case kindTime:
		values := make([]*time.Time, len(rows))

		for row := range rows {
			if moment, ok := MicrosToTime(cell(rows, row, at)); ok {
				values[row] = &moment
			}
		}

		return data.NewField(name, nil, values)
	case kindJSON:
		values := make([]*json.RawMessage, len(rows))

		for row := range rows {
			if value := cell(rows, row, at); value != nil {
				raw, _ := json.Marshal(value)
				message := json.RawMessage(raw)
				values[row] = &message
			}
		}

		return data.NewField(name, nil, values)
	default:
		values := make([]*string, len(rows))

		for row := range rows {
			if value := cell(rows, row, at); value != nil {
				text := TextOf(value)
				values[row] = &text
			}
		}

		return data.NewField(name, nil, values)
	}
}

// kindOf reads the type of a column from its values: one kind throughout,
// else text.
func kindOf(name string, at int, rows [][]any) columnKind {
	kind := kindEmpty
	moments := isTimeName(name)

	for row := range rows {
		value := cell(rows, row, at)

		if value == nil {
			continue
		}

		next := kindText

		switch typed := value.(type) {
		case float64:
			next = kindNumber
			moments = moments && typed == math.Trunc(typed) && typed >= earliestMicros && typed <= latestMicros
		case bool:
			next = kindBool
		case map[string]any, []any:
			next = kindJSON
		}

		if kind != kindEmpty && kind != next {
			return kindText
		}

		kind = next
	}

	if kind == kindNumber && moments {
		return kindTime
	}

	if kind == kindEmpty {
		return kindText
	}

	return kind
}

func isTimeName(name string) bool {
	lower := strings.ToLower(name)

	switch lower {
	case "_timestamp", "time", "timestamp", "ts", "bucket", "time_bucket", "minute", "hour", "day":
		return true
	}

	return strings.HasSuffix(lower, "_time") || strings.HasSuffix(lower, "_at") || strings.HasSuffix(lower, "_ts")
}

func cell(rows [][]any, row, at int) any {
	if at < len(rows[row]) {
		return rows[row][at]
	}

	return nil
}

func moveTimeFirst(frame *data.Frame) {
	for at, field := range frame.Fields {
		if field.Type() == data.FieldTypeNullableTime {
			frame.Fields = append([]*data.Field{field}, append(frame.Fields[:at:at], frame.Fields[at+1:]...)...)
			return
		}
	}
}

// sortByTime orders the rows of a frame whose first field is time, as
// LongToWide needs.
func sortByTime(frame *data.Frame) {
	rows, _ := frame.RowLen()
	order := make([]int, rows)

	for row := range order {
		order[row] = row
	}

	timeField := frame.Fields[0]
	momentAt := func(row int) time.Time {
		if moment, ok := timeField.ConcreteAt(row); ok {
			return moment.(time.Time)
		}

		return time.Time{}
	}

	sort.SliceStable(order, func(a, b int) bool { return momentAt(order[a]).Before(momentAt(order[b])) })

	for at, field := range frame.Fields {
		copied := data.NewFieldFromFieldType(field.Type(), rows)
		copied.Name = field.Name
		copied.Labels = field.Labels
		copied.Config = field.Config

		for to, from := range order {
			copied.Set(to, field.CopyAt(from))
		}

		frame.Fields[at] = copied
	}
}

// MicrosToTime reads a microsecond timestamp; false for anything else.
func MicrosToTime(value any) (time.Time, bool) {
	number := FloatOf(value)

	if number == nil {
		return time.Time{}, false
	}

	return time.UnixMicro(int64(*number)).UTC(), true
}

// FloatOf reads a number, or a numeric text such as `NaN`; nil for anything else.
func FloatOf(value any) *float64 {
	switch typed := value.(type) {
	case float64:
		return &typed
	case int64:
		number := float64(typed)
		return &number
	case int:
		number := float64(typed)
		return &number
	case json.Number:
		if number, err := typed.Float64(); err == nil {
			return &number
		}
	case string:
		if number, err := strconv.ParseFloat(typed, 64); err == nil {
			return &number
		}
	}

	return nil
}

// TextOf writes a value as text: strings as they are, the rest as JSON.
func TextOf(value any) string {
	if text, ok := value.(string); ok {
		return text
	}

	raw, err := json.Marshal(value)

	if err != nil {
		return fmt.Sprint(value)
	}

	return string(raw)
}
