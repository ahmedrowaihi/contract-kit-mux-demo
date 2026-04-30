package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type ErrorsAPI interface {
	// GET /data/v1/errors
	ListErrors(ctx context.Context, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (*ListErrorsResponse, error)
	// GET /data/v1/errors
	ListErrorsWithResponse(ctx context.Context, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (*ListErrorsResponse, *http.Response, error)
}

type NetHTTPErrorsAPI struct {
	client *APIClient
}

func NewNetHTTPErrorsAPI(client *APIClient) *NetHTTPErrorsAPI {
	return &NetHTTPErrorsAPI{client: client}
}

// GET /data/v1/errors
func (a *NetHTTPErrorsAPI) ListErrors(ctx context.Context, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (result *ListErrorsResponse, err error) {
	client := opts.Client
	if client == nil {
		client = a.client
	}
	if client == nil {
		err = Wrap(APIErrorKindTransport, errors.New("APIClient is nil"))
		return
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = client.BaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	u.Path = path.Join(u.Path, "data", "v1", "errors")
	q := u.Query()
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for _, name := range []string{"accessToken", "authorizationToken"} {
		auth, ok := client.Auth[name]
		if ok {
			u = auth.Apply(req, u)
		}
	}
	req.URL = u
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[*ListErrorsResponse](client, req, opts)
}

// GET /data/v1/errors
func (a *NetHTTPErrorsAPI) ListErrorsWithResponse(ctx context.Context, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (result *ListErrorsResponse, resp *http.Response, err error) {
	client := opts.Client
	if client == nil {
		client = a.client
	}
	if client == nil {
		err = Wrap(APIErrorKindTransport, errors.New("APIClient is nil"))
		return
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = client.BaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	u.Path = path.Join(u.Path, "data", "v1", "errors")
	q := u.Query()
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for _, name := range []string{"accessToken", "authorizationToken"} {
		auth, ok := client.Auth[name]
		if ok {
			u = auth.Apply(req, u)
		}
	}
	req.URL = u
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[*ListErrorsResponse](client, req, opts)
}
