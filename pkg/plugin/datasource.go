// Package plugin is the backend of the MoleSignal datasource: it answers
// Grafana's queries, health checks and editor lookups by calling MoleSignal
// with the datasource's API token.
package plugin

import (
	"context"
	"fmt"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/httpclient"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/resource/httpadapter"
	"github.com/grafana/grafana-plugin-sdk-go/build/buildinfo"
	"github.com/grafana/grafana-plugin-sdk-go/experimental/concurrent"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/models"
	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// PluginID is the plugin's identity in Grafana and in the catalog.
const PluginID = "molesignal-datasource"

var (
	_ backend.QueryDataHandler      = (*Datasource)(nil)
	_ backend.CheckHealthHandler    = (*Datasource)(nil)
	_ backend.CallResourceHandler   = (*Datasource)(nil)
	_ instancemgmt.InstanceDisposer = (*Datasource)(nil)
)

// Datasource is one configured MoleSignal datasource.
type Datasource struct {
	settings  *models.Settings
	client    *molesignal.Client
	resources backend.CallResourceHandler
	// broken is why the instance cannot reach MoleSignal; queries and the
	// health check say it.
	broken error
}

// NewDatasource makes the instance Grafana asks for when a datasource is
// created or its settings change.
func NewDatasource(ctx context.Context, source backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	settings, err := models.LoadSettings(source)

	if err != nil {
		return nil, err
	}

	datasource := &Datasource{settings: settings}
	datasource.resources = httpadapter.New(datasource.routes())

	if err := settings.Validate(); err != nil {
		datasource.broken = err
		return datasource, nil
	}

	options, err := source.HTTPClientOptions(ctx)

	if err != nil {
		return nil, fmt.Errorf("http client options: %w", err)
	}

	timeouts := httpclient.DefaultTimeoutOptions

	if options.Timeouts != nil {
		timeouts = *options.Timeouts
	}

	timeouts.Timeout = time.Duration(settings.TimeoutSeconds) * time.Second
	options.Timeouts = &timeouts

	httpClient, err := httpclient.New(options)

	if err != nil {
		return nil, fmt.Errorf("http client: %w", err)
	}

	client, err := molesignal.New(settings.URL, httpClient, settings.APIToken, userAgent())

	if err != nil {
		datasource.broken = err
		return datasource, nil
	}

	datasource.client = client

	return datasource, nil
}

func userAgent() string {
	version := "dev"

	if info, err := buildinfo.GetBuildInfo(); err == nil && info.Version != "" {
		version = info.Version
	}

	return PluginID + "/" + version
}

// Dispose lets go of an instance whose settings changed.
func (d *Datasource) Dispose() {}

// QueryData answers the queries of a request, several at once.
func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	return concurrent.QueryData(ctx, req, d.query, d.settings.MaxConcurrent)
}

// CallResource answers the lookups of the editors: streams, fields,
// metrics, label values.
func (d *Datasource) CallResource(ctx context.Context, req *backend.CallResourceRequest, sender backend.CallResourceResponseSender) error {
	return d.resources.CallResource(ctx, req, sender)
}

func (d *Datasource) query(ctx context.Context, query concurrent.Query) backend.DataResponse {
	if d.broken != nil {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, d.broken.Error())
	}

	model, err := models.ReadQuery(query.DataQuery)

	if err != nil {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, err.Error())
	}

	request := request{query: query.DataQuery, model: model}

	switch model.QueryType {
	case models.QueryTypePromQL:
		return d.promql(ctx, request)
	case models.QueryTypeSQL:
		return d.sql(ctx, request)
	case models.QueryTypeLogs:
		return d.logs(ctx, request)
	case models.QueryTypeLogsVolume:
		return d.logsVolume(ctx, request)
	case models.QueryTypeLogsContext:
		return d.logsContext(ctx, request)
	case models.QueryTypeTrace:
		return d.trace(ctx, request)
	case models.QueryTypeTraceSearch:
		return d.traceSearch(ctx, request)
	case models.QueryTypeRED:
		return d.red(ctx, request)
	case models.QueryTypeServiceGraph:
		return d.serviceGraph(ctx, request)
	case models.QueryTypeAnnotations:
		return d.annotations(ctx, request)
	default:
		return backend.ErrDataResponseWithSource(
			backend.StatusBadRequest,
			backend.ErrorSourceDownstream,
			fmt.Sprintf("unknown query type %q", model.QueryType),
		)
	}
}

// request is one query as Grafana sent it and as its model reads.
type request struct {
	query backend.DataQuery
	model models.Query
}

func (r request) from() int64 { return r.query.TimeRange.From.UnixMicro() }
func (r request) to() int64   { return r.query.TimeRange.To.UnixMicro() }

func (r request) span() time.Duration {
	return r.query.TimeRange.To.Sub(r.query.TimeRange.From)
}

// limit is the model's row limit within [1, maximum], or `fallback`.
func (r request) limit(fallback, maximum int) int {
	limit := r.model.Limit

	if limit <= 0 {
		limit = fallback
	}

	if limit > maximum {
		limit = maximum
	}

	return limit
}

// clusters are the federated clusters a query reaches.
func (d *Datasource) clusters(model models.Query) []string {
	if len(model.Clusters) > 0 {
		return model.Clusters
	}

	return d.settings.DefaultClusters()
}
