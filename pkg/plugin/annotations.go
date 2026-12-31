package plugin

import (
	"context"
	"fmt"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/frames"
	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// Incidents are read by how far back they opened: at least an hour, at most
// a year, as MoleSignal takes it.
const (
	minIncidentWindow = time.Hour
	maxIncidentWindow = 365 * 24 * time.Hour
)

// rolloutKinds are the changes the deployments source marks: what pipelines
// report and the versions APM saw a service start running.
var rolloutKinds = []string{"deployment", "configuration", "feature_flag", "scaling", "infrastructure", "version"}

func nonEmptyList(value string) []string {
	if value == "" {
		return nil
	}

	return []string{value}
}

// annotations reads the events a dashboard marks on its time axis:
// MoleSignal's annotations, deployments or incidents.
func (d *Datasource) annotations(ctx context.Context, r request) backend.DataResponse {
	var events []frames.Event

	switch r.model.Source {
	case "", "annotations":
		annotations, err := d.client.Changes(ctx, molesignal.ChangeParams{
			From:   r.from(),
			To:     r.to(),
			Kinds:  []string{"annotation"},
			Stream: r.model.Stream,
		})

		if err != nil {
			return failed(err)
		}

		events = frames.FromAnnotations(annotations, r.model.Tag)
	case "deployments":
		deployments, err := d.client.Changes(ctx, molesignal.ChangeParams{
			From:     r.from(),
			To:       r.to(),
			Kinds:    rolloutKinds,
			Services: nonEmptyList(r.model.Service),
		})

		if err != nil {
			return failed(err)
		}

		events = frames.FromDeployments(deployments)
	case "incidents":
		window := time.Since(r.query.TimeRange.From)
		window = min(max(window, minIncidentWindow), maxIncidentWindow)

		incidents, err := d.client.Incidents(ctx, window)

		if err != nil {
			return failed(err)
		}

		events = frames.FromIncidents(incidents, r.query.TimeRange.From, r.query.TimeRange.To, r.model.Service)
	default:
		return invalid(fmt.Sprintf("unknown annotation source %q", r.model.Source))
	}

	return backend.DataResponse{Frames: data.Frames{frames.AnnotationFrame(events)}}
}
