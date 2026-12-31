package plugin

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/models"
)

// maxSteps is the most steps MoleSignal evaluates a PromQL series at.
const maxSteps = 11_000

// intervals are the moments and lengths Grafana's variables stand for.
type intervals struct {
	interval     time.Duration
	rateInterval time.Duration
	span         time.Duration
}

// replaceIntervals writes the interval variables of Grafana into a
// statement: `$__interval`, `$__rate_interval`, `$__range` and their `_ms`
// and `_s` forms. The frontend replaces them in panels; alert rules reach the
// backend without it.
func replaceIntervals(statement string, values intervals) string {
	return strings.NewReplacer(
		"$__rate_interval_ms", strconv.FormatInt(values.rateInterval.Milliseconds(), 10),
		"$__rate_interval", promDuration(values.rateInterval),
		"$__interval_ms", strconv.FormatInt(values.interval.Milliseconds(), 10),
		"$__interval", promDuration(values.interval),
		"$__range_ms", strconv.FormatInt(values.span.Milliseconds(), 10),
		"$__range_s", strconv.FormatInt(int64(values.span.Seconds()), 10),
		"$__range", promDuration(values.span),
	).Replace(statement)
}

// rateInterval is `$__rate_interval` as the Prometheus datasource defines
// it: wide enough for a rate to see four samples, and never narrower than
// the step plus one sample.
func rateInterval(interval, scrape time.Duration) time.Duration {
	return max(interval+scrape, 4*scrape)
}

// promDuration writes a duration as PromQL reads it, in whole seconds when
// it has them.
func promDuration(duration time.Duration) string {
	if duration <= 0 {
		return "1s"
	}

	if duration%time.Second == 0 {
		return fmt.Sprintf("%ds", int64(duration/time.Second))
	}

	return fmt.Sprintf("%dms", duration.Milliseconds())
}

// promStep is the step of a PromQL range query: Grafana's interval, never
// finer than the query's minimum step, a second, or what keeps a series
// within MoleSignal's 11,000 steps.
func promStep(interval time.Duration, minStep string, span time.Duration) time.Duration {
	step := interval

	if minimum, err := models.ParseDuration(minStep); err == nil && minimum > step {
		step = minimum
	}

	step = max(step, time.Second)

	if finest := span / (maxSteps - 1); step <= finest {
		step = finest + time.Second
	}

	return step.Truncate(time.Second)
}

// alignDown is the moment at or before `moment` that is a whole number of
// steps from the epoch, so that a refreshed query lands on the same steps.
func alignDown(moment time.Time, step time.Duration) time.Time {
	micros := step.Microseconds()

	if micros <= 0 {
		return moment
	}

	at := moment.UnixMicro()

	return time.UnixMicro(at - at%micros).UTC()
}

var (
	timeFilter = regexp.MustCompile(`\$__timeFilter\(\s*([^)]+?)\s*\)`)
	timeGroup  = regexp.MustCompile(`\$__timeGroup\(\s*([^,)]+?)\s*,\s*([^)]+?)\s*\)`)
)

// replaceSQLMacros writes the SQL macros of the datasource into a statement:
// `$__timeFilter(column)`, `$__timeFrom()`, `$__timeTo()` and
// `$__timeGroup(column, interval)`. The window is the query's.
func replaceSQLMacros(statement string, from, to time.Time, values intervals) (string, error) {
	fromSQL := fmt.Sprintf("to_timestamp_micros(%d)", from.UnixMicro())
	toSQL := fmt.Sprintf("to_timestamp_micros(%d)", to.UnixMicro())

	statement = timeFilter.ReplaceAllString(statement, fmt.Sprintf("($1 >= %s AND $1 < %s)", fromSQL, toSQL))
	statement = strings.ReplaceAll(statement, "$__timeFrom()", fromSQL)
	statement = strings.ReplaceAll(statement, "$__timeTo()", toSQL)

	var groupErr error

	statement = timeGroup.ReplaceAllStringFunc(statement, func(match string) string {
		parts := timeGroup.FindStringSubmatch(match)
		width := strings.Trim(replaceIntervals(parts[2], values), `'"`)
		duration, err := models.ParseDuration(width)

		if err != nil {
			groupErr = fmt.Errorf("$__timeGroup: %w", err)
			return match
		}

		return fmt.Sprintf("date_bin(INTERVAL '%d milliseconds', %s)", max(duration.Milliseconds(), 1), parts[1])
	})

	if groupErr != nil {
		return "", groupErr
	}

	return replaceIntervals(statement, values), nil
}
