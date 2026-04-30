package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type FiltersAPI interface {
	// GET /data/v1/filters
	ListFilters(ctx context.Context, opts RequestOptions) (*ListFiltersResponse, error)
	// GET /data/v1/filters
	ListFiltersWithResponse(ctx context.Context, opts RequestOptions) (*ListFiltersResponse, *http.Response, error)
	// GET /data/v1/filters/{FILTER_ID}
	ListFilterValues(ctx context.Context, fILTERID string, limit *int32, page *int32, filters []string, timeframe []string, opts RequestOptions) (*ListFilterValuesResponse, error)
	// GET /data/v1/filters/{FILTER_ID}
	ListFilterValuesWithResponse(ctx context.Context, fILTERID string, limit *int32, page *int32, filters []string, timeframe []string, opts RequestOptions) (*ListFilterValuesResponse, *http.Response, error)
}

type NetHTTPFiltersAPI struct {
	client *APIClient
}

func NewNetHTTPFiltersAPI(client *APIClient) *NetHTTPFiltersAPI {
	return &NetHTTPFiltersAPI{client: client}
}

// GET /data/v1/filters
func (a *NetHTTPFiltersAPI) ListFilters(ctx context.Context, opts RequestOptions) (result *ListFiltersResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "filters")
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
	return Execute[*ListFiltersResponse](client, req, opts)
}

// GET /data/v1/filters
func (a *NetHTTPFiltersAPI) ListFiltersWithResponse(ctx context.Context, opts RequestOptions) (result *ListFiltersResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "filters")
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
	return ExecuteWithResponse[*ListFiltersResponse](client, req, opts)
}

// GET /data/v1/filters/{FILTER_ID}
func (a *NetHTTPFiltersAPI) ListFilterValues(ctx context.Context, fILTERID string, limit *int32, page *int32, filters []string, timeframe []string, opts RequestOptions) (result *ListFilterValuesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "filters", url.PathEscape(fILTERID))
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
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
	return Execute[*ListFilterValuesResponse](client, req, opts)
}

// GET /data/v1/filters/{FILTER_ID}
func (a *NetHTTPFiltersAPI) ListFilterValuesWithResponse(ctx context.Context, fILTERID string, limit *int32, page *int32, filters []string, timeframe []string, opts RequestOptions) (result *ListFilterValuesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "filters", url.PathEscape(fILTERID))
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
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
	return ExecuteWithResponse[*ListFilterValuesResponse](client, req, opts)
}
