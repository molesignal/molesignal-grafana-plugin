package plugin

import (
	"net/url"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// valueToken is how a data link names the value of the field it is on.
const valueToken = "${__value.raw}"

// traceLink opens the trace a field names in this datasource's trace view.
func (d *Datasource) traceLink() data.DataLink {
	return data.DataLink{
		Title: "Trace",
		Internal: &data.InternalDataLink{
			DatasourceUID:  d.settings.UID,
			DatasourceName: d.settings.Name,
			Query: map[string]any{
				"refId":     "A",
				"queryType": "trace",
				"traceId":   valueToken,
			},
		},
	}
}

// webTraceLink opens the trace a field names in MoleSignal.
func (d *Datasource) webTraceLink() data.DataLink {
	return data.DataLink{
		Title:       "Open in MoleSignal",
		URL:         d.settings.WebURL + "/traces/" + valueToken,
		TargetBlank: true,
	}
}

// webLink opens a MoleSignal page with its query and the query's window:
// the page reads its query from the address.
func (d *Datasource) webLink(page string, params url.Values, from, to time.Time) data.DataLink {
	params.Set("time", from.UTC().Format(time.RFC3339)+".."+to.UTC().Format(time.RFC3339))

	return data.DataLink{
		Title:       "Open in MoleSignal",
		URL:         d.settings.WebURL + page + "?" + params.Encode(),
		TargetBlank: true,
	}
}

// addLinks puts links on a field, after any it has.
func addLinks(field *data.Field, links ...data.DataLink) {
	if field.Config == nil {
		field.Config = &data.FieldConfig{}
	}

	field.Config.Links = append(field.Config.Links, links...)
}
