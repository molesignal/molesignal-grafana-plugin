package plugin

import (
	"context"
	"errors"
	"net/http"

	"github.com/grafana/grafana-plugin-sdk-go/backend"

	"github.com/molesignal/molesignal-grafana-plugin/pkg/molesignal"
)

// failed answers a query with an error. What MoleSignal refuses, and what a
// query says wrong, is the downstream's: Grafana does not count it against
// the plugin.
func failed(err error) backend.DataResponse {
	return backend.ErrDataResponseWithSource(statusOf(err), backend.ErrorSourceDownstream, err.Error())
}

// invalid answers a query whose model cannot run.
func invalid(message string) backend.DataResponse {
	return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, message)
}

func statusOf(err error) backend.Status {
	if errors.Is(err, context.DeadlineExceeded) {
		return backend.StatusTimeout
	}

	switch status := molesignal.StatusOf(err); {
	case status == 0:
		return backend.StatusBadGateway
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity, status == http.StatusAccepted:
		return backend.StatusBadRequest
	case status == http.StatusUnauthorized:
		return backend.StatusUnauthorized
	case status == http.StatusForbidden:
		return backend.StatusForbidden
	case status == http.StatusNotFound:
		return backend.StatusNotFound
	case status == http.StatusTooManyRequests:
		return backend.StatusTooManyRequests
	case status == http.StatusGatewayTimeout:
		return backend.StatusTimeout
	default:
		return backend.StatusBadGateway
	}
}

// httpStatusOf is the status an editor lookup answers a failed call with.
func httpStatusOf(err error) int {
	if status := molesignal.StatusOf(err); status >= http.StatusBadRequest {
		return status
	}

	return http.StatusBadGateway
}
