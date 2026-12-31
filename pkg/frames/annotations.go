package frames

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// Event is one annotation: a moment or a span of time with a title.
type Event struct {
	Time  time.Time
	End   *time.Time
	Title string
	Text  string
	Tags  []string
}

// AnnotationFrame turns events into the fields Grafana's annotations read by
// name: time, timeEnd, title, text and tags.
func AnnotationFrame(events []Event) *data.Frame {
	sort.SliceStable(events, func(i, j int) bool { return events[i].Time.Before(events[j].Time) })

	frame := data.NewFrame("annotations",
		data.NewField("time", nil, []time.Time{}),
		data.NewField("timeEnd", nil, []*time.Time{}),
		data.NewField("title", nil, []string{}),
		data.NewField("text", nil, []string{}),
		data.NewField("tags", nil, []string{}),
	)

	for _, event := range events {
		frame.AppendRow(event.Time, event.End, event.Title, event.Text, strings.Join(event.Tags, ","))
	}

	return frame
}

// FromAnnotations reads MoleSignal's annotations as events, keeping those
// with `tag` when one is named.
func FromAnnotations(changes []molesignal.Change, tag string) []Event {
	events := make([]Event, 0, len(changes))

	for _, note := range changes {
		if tag != "" && !contains(note.Tags, tag) {
			continue
		}

		event := Event{Time: time.UnixMicro(note.At).UTC(), Title: note.Title, Text: note.Description, Tags: note.Tags}

		if note.End != nil && *note.End > note.At {
			end := time.UnixMicro(*note.End).UTC()
			event.End = &end
		}

		events = append(events, event)
	}

	return events
}

// FromDeployments reads changes rolled out to services as events, a moment
// each.
func FromDeployments(changes []molesignal.Change) []Event {
	events := make([]Event, 0, len(changes))

	for _, change := range changes {
		title := strings.TrimSpace(fmt.Sprintf("%s %s", change.Service, change.Version))

		if title == "" {
			title = change.Title
		}

		text := strings.Join(nonEmpty(change.Kind, change.Environment, change.Status), " · ")

		if change.Description != "" {
			text += "\n" + change.Description
		}

		events = append(events, Event{
			Time:  time.UnixMicro(change.At).UTC(),
			Title: title,
			Text:  text,
			Tags:  nonEmpty(change.Kind, change.Service, change.Environment),
		})
	}

	return events
}

// FromIncidents reads the incidents that overlap [from, to] as events from
// their opening to their resolution, or to `to` while they are open.
func FromIncidents(incidents []molesignal.Incident, from, to time.Time, service string) []Event {
	events := make([]Event, 0, len(incidents))

	for _, incident := range incidents {
		if service != "" && !contains(incident.AffectedServices, service) {
			continue
		}

		opened := time.UnixMicro(incident.CreatedAt).UTC()
		end := to

		if incident.ResolvedAt != nil {
			end = time.UnixMicro(*incident.ResolvedAt).UTC()
		}

		if opened.After(to) || end.Before(from) {
			continue
		}

		events = append(events, Event{
			Time:  opened,
			End:   &end,
			Title: incident.Summary,
			Text:  fmt.Sprintf("%s · %s", incident.Severity, incident.Status),
			Tags:  nonEmpty(append([]string{"incident", incident.Severity}, incident.AffectedServices...)...),
		})
	}

	return events
}

func contains(items []string, wanted string) bool {
	for _, item := range items {
		if item == wanted {
			return true
		}
	}

	return false
}

func nonEmpty(items ...string) []string {
	kept := make([]string, 0, len(items))

	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			kept = append(kept, item)
		}
	}

	return kept
}
