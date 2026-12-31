package frames

import (
	"fmt"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// Measures a RED query draws, one per panel series.
const (
	MeasureRate       = "rate"
	MeasureErrors     = "errors"
	MeasureErrorRatio = "error_ratio"
	MeasureP50        = "p50"
	MeasureP95        = "p95"
	MeasureP99        = "p99"
)

// measureUnits are the units Grafana formats each measure in.
var measureUnits = map[string]string{
	MeasureRate:       "reqps",
	MeasureErrors:     "reqps",
	MeasureErrorRatio: "percentunit",
	MeasureP50:        "ms",
	MeasureP95:        "ms",
	MeasureP99:        "ms",
}

// IsMeasure says whether `measure` is one a RED query draws.
func IsMeasure(measure string) bool {
	_, ok := measureUnits[measure]
	return ok
}

// RED turns the RED figures of the requests a trace query matches into one
// series of `measure`, a point per bucket.
func RED(red *molesignal.RED, measure, executed string) (*data.Frame, error) {
	if !IsMeasure(measure) {
		return nil, fmt.Errorf("unknown RED measure %q", measure)
	}

	return redSeries(red.Buckets, red.BucketMicros, measure, nil, measure, executed), nil
}

// REDBreakdown turns the RED figures of each value of a field into a series
// of `measure` per value, labelled with the field.
func REDBreakdown(breakdown *molesignal.REDBreakdown, measure, executed string) (data.Frames, error) {
	if !IsMeasure(measure) {
		return nil, fmt.Errorf("unknown RED measure %q", measure)
	}

	frames := make(data.Frames, 0, len(breakdown.Groups))

	for _, group := range breakdown.Groups {
		value := "(none)"

		if group.Value != nil {
			value = *group.Value
		}

		labels := data.Labels{breakdown.Field: value}
		frames = append(frames, redSeries(group.Series, breakdown.BucketMicros, measure, labels, value, executed))
	}

	return frames, nil
}

func redSeries(buckets []molesignal.REDBucket, bucketMicros int64, measure string, labels data.Labels, name, executed string) *data.Frame {
	seconds := float64(bucketMicros) / 1e6

	if seconds <= 0 {
		seconds = 1
	}

	moments := make([]time.Time, 0, len(buckets))
	values := make([]*float64, 0, len(buckets))

	for _, bucket := range buckets {
		moments = append(moments, time.UnixMicro(bucket.StartMicros).UTC())
		values = append(values, figure(bucket.Figures, measure, seconds))
	}

	value := data.NewField(data.TimeSeriesValueFieldName, labels, values)
	value.Config = &data.FieldConfig{DisplayNameFromDS: name, Unit: measureUnits[measure]}

	frame := data.NewFrame("", data.NewField(data.TimeSeriesTimeFieldName, nil, moments), value)
	frame.Meta = &data.FrameMeta{
		Type:                data.FrameTypeTimeSeriesMulti,
		TypeVersion:         data.FrameTypeVersion{0, 1},
		ExecutedQueryString: executed,
	}

	return frame
}

// figure reads one measure of a bucket: counts per second, durations in
// milliseconds; nil where the figure is unknown.
func figure(figures molesignal.Figures, measure string, seconds float64) *float64 {
	perSecond := func(count int64) *float64 {
		value := float64(count) / seconds
		return &value
	}

	millis := func(micros *float64) *float64 {
		if micros == nil {
			return nil
		}

		value := *micros / 1e3

		return &value
	}

	switch measure {
	case MeasureRate:
		return perSecond(figures.Requests)
	case MeasureErrors:
		if figures.Errors == nil {
			return nil
		}

		return perSecond(*figures.Errors)
	case MeasureErrorRatio:
		if figures.Errors == nil || figures.Requests == 0 {
			return nil
		}

		ratio := float64(*figures.Errors) / float64(figures.Requests)

		return &ratio
	case MeasureP50:
		return millis(figures.P50Time)
	case MeasureP95:
		return millis(figures.P95Time)
	default:
		return millis(figures.P99Time)
	}
}
