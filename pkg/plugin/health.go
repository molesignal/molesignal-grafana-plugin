package plugin

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// requiredPermissions are what the token needs to list streams and query them.
var requiredPermissions = []string{"streams.read", "streams.query"}

// CheckHealth answers the datasource's Save & test: MoleSignal answers, the
// token is accepted and may read the streams, and how many there are.
func (d *Datasource) CheckHealth(ctx context.Context, _ *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	if d.broken != nil {
		return unhealthy(d.broken.Error()), nil
	}

	version, err := d.client.Version(ctx)

	if err != nil {
		return unhealthy(fmt.Sprintf("MoleSignal at %s did not answer: %s", d.settings.URL, err)), nil
	}

	capabilities, err := d.client.Capabilities(ctx)

	if molesignal.StatusOf(err) == http.StatusUnauthorized {
		return unhealthy("MoleSignal refused the API token. Issue a token for a service account and paste it again."), nil
	}

	if err != nil {
		return unhealthy(fmt.Sprintf("Reading the token's permissions failed: %s", err)), nil
	}

	if missing := missingPermissions(capabilities.Permissions); len(missing) > 0 {
		return unhealthy(fmt.Sprintf(
			"The token lacks %s. Use a token of a service account with the Viewer role, scoped to the account or to the Read-only observer policy.",
			strings.Join(missing, " and "),
		)), nil
	}

	streams, err := d.client.Streams(ctx)

	if err != nil {
		return unhealthy(fmt.Sprintf("Listing the streams failed: %s", err)), nil
	}

	if !d.readsFieldQueries(ctx) {
		return unhealthy(fmt.Sprintf(
			"MoleSignal %s does not read field queries: logs, trace search and RED would answer unfiltered. Upgrade MoleSignal.",
			version.Version,
		)), nil
	}

	counts := map[string]int{}

	for _, stream := range streams {
		counts[stream.StreamType]++
	}

	return &backend.CheckHealthResult{
		Status: backend.HealthStatusOk,
		Message: fmt.Sprintf(
			"Connected to MoleSignal %s: %d logs, %d metrics and %d traces streams.",
			version.Version, counts["logs"], counts["metrics"], counts["traces"],
		),
	}, nil
}

func unhealthy(message string) *backend.CheckHealthResult {
	return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: message}
}

func missingPermissions(granted []string) []string {
	has := map[string]bool{}

	for _, permission := range granted {
		has[permission] = true
	}

	var missing []string

	for _, permission := range requiredPermissions {
		if !has[permission] {
			missing = append(missing, permission)
		}
	}

	return missing
}

// readsFieldQueries says whether MoleSignal reads the `expression` of a
// trace read: one that does refuses a query with an unclosed bracket, one
// from before it ignores the parameter and answers.
func (d *Datasource) readsFieldQueries(ctx context.Context) bool {
	now := time.Now()

	_, err := d.client.Traces(ctx, molesignal.TraceListParams{
		From:       now.Add(-time.Minute).UnixMicro(),
		To:         now.UnixMicro(),
		Expression: "(",
		Limit:      1,
	})

	return molesignal.StatusOf(err) == http.StatusBadRequest
}
