package frames

import (
	"sort"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

type callTotals struct {
	requests int64
	errors   int64
	p95Us    int64
}

func (t *callTotals) add(edge molesignal.GraphEdge) {
	t.requests += edge.RequestCount
	t.errors += edge.ErrorCount

	// A window's p95 is read as its slowest bucket's: an upper bound.
	if edge.P95Time != nil && *edge.P95Time > t.p95Us {
		t.p95Us = *edge.P95Time
	}
}

// ServiceGraph turns the calls between services into the node and edge
// frames of Grafana's node graph: requests per second over `seconds`, the
// p95 duration, and the share of failed requests on each node's arc.
func ServiceGraph(graph *molesignal.ServiceGraph, seconds float64) data.Frames {
	if seconds <= 0 {
		seconds = 1
	}

	edges := map[[2]string]*callTotals{}
	served := map[string]*callTotals{}

	for _, edge := range graph.Edges {
		key := [2]string{edge.ClientService, edge.ServerService}

		if edges[key] == nil {
			edges[key] = &callTotals{}
		}

		edges[key].add(edge)

		for _, service := range key {
			if served[service] == nil {
				served[service] = &callTotals{}
			}
		}

		served[edge.ServerService].add(edge)
	}

	services := make([]string, 0, len(served))

	for service := range served {
		services = append(services, service)
	}

	sort.Strings(services)

	nodes := data.NewFrame("nodes",
		data.NewField("id", nil, []string{}),
		data.NewField("title", nil, []string{}),
		data.NewField("mainstat", nil, []float64{}).SetConfig(&data.FieldConfig{DisplayName: "Requests", Unit: "reqps"}),
		data.NewField("secondarystat", nil, []float64{}).SetConfig(&data.FieldConfig{DisplayName: "p95", Unit: "ms"}),
		data.NewField("arc__success", nil, []float64{}).SetConfig(arcConfig("Success", "green")),
		data.NewField("arc__failed", nil, []float64{}).SetConfig(arcConfig("Failed", "red")),
	)

	for _, service := range services {
		totals := served[service]
		failed := 0.0

		if totals.requests > 0 {
			failed = float64(totals.errors) / float64(totals.requests)
		}

		nodes.AppendRow(
			service,
			service,
			float64(totals.requests)/seconds,
			float64(totals.p95Us)/1000,
			1-failed,
			failed,
		)
	}

	links := make([][2]string, 0, len(edges))

	for key := range edges {
		links = append(links, key)
	}

	sort.Slice(links, func(i, j int) bool {
		if links[i][0] != links[j][0] {
			return links[i][0] < links[j][0]
		}

		return links[i][1] < links[j][1]
	})

	edgeFrame := data.NewFrame("edges",
		data.NewField("id", nil, []string{}),
		data.NewField("source", nil, []string{}),
		data.NewField("target", nil, []string{}),
		data.NewField("mainstat", nil, []float64{}).SetConfig(&data.FieldConfig{DisplayName: "Requests", Unit: "reqps"}),
		data.NewField("secondarystat", nil, []float64{}).SetConfig(&data.FieldConfig{DisplayName: "p95", Unit: "ms"}),
	)

	for _, key := range links {
		totals := edges[key]

		edgeFrame.AppendRow(
			key[0]+"->"+key[1],
			key[0],
			key[1],
			float64(totals.requests)/seconds,
			float64(totals.p95Us)/1000,
		)
	}

	for _, frame := range []*data.Frame{nodes, edgeFrame} {
		frame.Meta = &data.FrameMeta{PreferredVisualization: data.VisTypeNodeGraph}
	}

	return data.Frames{nodes, edgeFrame}
}

func arcConfig(name, color string) *data.FieldConfig {
	return &data.FieldConfig{
		DisplayName: name,
		Color:       map[string]any{"mode": "fixed", "fixedColor": color},
	}
}
