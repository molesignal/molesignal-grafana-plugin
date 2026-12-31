package plugin

import (
	"strings"
	"testing"
	"time"
)

func TestIntervalVariablesAreWrittenIn(t *testing.T) {
	values := intervals{interval: 30 * time.Second, rateInterval: 2 * time.Minute, span: time.Hour}

	got := replaceIntervals("rate(x[$__rate_interval]) / $__interval_ms / $__interval / $__range_s", values)

	if got != "rate(x[120s]) / 30000 / 30s / 3600" {
		t.Errorf("got %q", got)
	}
}

func TestRateIntervalSeesFourSamples(t *testing.T) {
	if got := rateInterval(15*time.Second, 15*time.Second); got != time.Minute {
		t.Errorf("got %v", got)
	}

	if got := rateInterval(5*time.Minute, 15*time.Second); got != 5*time.Minute+15*time.Second {
		t.Errorf("got %v", got)
	}
}

func TestAStepIsNeverFinerThanASecondOrTheStepsASeriesMayHave(t *testing.T) {
	if got := promStep(100*time.Millisecond, "", time.Hour); got != time.Second {
		t.Errorf("got %v", got)
	}

	if got := promStep(time.Second, "1m", time.Hour); got != time.Minute {
		t.Errorf("the minimum step wins: %v", got)
	}

	week := 7 * 24 * time.Hour
	step := promStep(time.Second, "", week)

	if steps := int64(week/step) + 1; steps > maxSteps {
		t.Errorf("%v gives %d steps", step, steps)
	}
}

func TestSQLMacrosNameTheWindow(t *testing.T) {
	from := time.UnixMicro(1_790_000_000_000_000)
	to := time.UnixMicro(1_790_003_600_000_000)
	values := intervals{interval: time.Minute, rateInterval: time.Minute, span: time.Hour}

	got, err := replaceSQLMacros(
		"SELECT $__timeGroup(_timestamp, $__interval) AS time, count(*) FROM app WHERE $__timeFilter(_timestamp) AND x < $__timeTo()",
		from, to, values,
	)

	if err != nil {
		t.Fatal(err)
	}

	want := "SELECT date_bin(INTERVAL '60000 milliseconds', _timestamp) AS time, count(*) FROM app " +
		"WHERE (_timestamp >= to_timestamp_micros(1790000000000000) AND _timestamp < to_timestamp_micros(1790003600000000)) " +
		"AND x < to_timestamp_micros(1790003600000000)"

	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	if _, err := replaceSQLMacros("SELECT $__timeGroup(_timestamp, soon) FROM app", from, to, values); err == nil ||
		!strings.Contains(err.Error(), "$__timeGroup") {
		t.Errorf("a bad width is said: %v", err)
	}
}

func TestBarsStayWithinWhatMoleSignalCounts(t *testing.T) {
	for _, span := range []time.Duration{time.Minute, time.Hour, 30 * 24 * time.Hour} {
		width := bucketWidth(time.Second, span)
		bars := int64((span+width-1)/width) + 1

		if bars > maxBuckets {
			t.Errorf("%v in bars of %v is %d bars", span, width, bars)
		}
	}
}

func TestAStepAlignsTheStartDown(t *testing.T) {
	moment := time.Date(2026, 10, 28, 10, 0, 30, 0, time.UTC)

	if got := alignDown(moment, time.Minute); !got.Equal(time.Date(2026, 10, 28, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("got %v", got)
	}
}

func TestTheStreamOfAStatementIsTheTableItReads(t *testing.T) {
	cases := map[string]string{
		`SELECT * FROM app WHERE a = 1`:              "app",
		`select count(*) from "k8s.events" limit 10`: "k8s.events",
		`SELECT 1`: "",
	}

	for statement, want := range cases {
		if got := streamOf(statement); got != want {
			t.Errorf("%s: got %q, want %q", statement, got, want)
		}
	}
}
