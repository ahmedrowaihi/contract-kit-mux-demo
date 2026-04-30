package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type DimensionsAPI interface {
	// GET /data/v1/dimensions
	ListDimensions(ctx context.Context, opts RequestOptions) (*ListDimensionsResponse, error)
	// GET /data/v1/dimensions
	ListDimensionsWithResponse(ctx context.Context, opts RequestOptions) (*ListDimensionsResponse, *http.Response, error)
	// GET /data/v1/dimensions/{DIMENSION_ID}
	ListDimensionValues(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (*ListDimensionValuesResponse, error)
	// GET /data/v1/dimensions/{DIMENSION_ID}
	ListDimensionValuesWithResponse(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (*ListDimensionValuesResponse, *http.Response, error)
	// GET /data/v1/dimensions/{DIMENSION_ID}/elements
	ListDimensionElements(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, orderBy *ListDimensionElementsParamOrderBy, orderDirection *ListDimensionElementsParamOrderDirection, opts RequestOptions) (*ListDimensionValuesResponse, error)
	// GET /data/v1/dimensions/{DIMENSION_ID}/elements
	ListDimensionElementsWithResponse(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, orderBy *ListDimensionElementsParamOrderBy, orderDirection *ListDimensionElementsParamOrderDirection, opts RequestOptions) (*ListDimensionValuesResponse, *http.Response, error)
}

type NetHTTPDimensionsAPI struct {
	client *APIClient
}

func NewNetHTTPDimensionsAPI(client *APIClient) *NetHTTPDimensionsAPI {
	return &NetHTTPDimensionsAPI{client: client}
}

// GET /data/v1/dimensions
func (a *NetHTTPDimensionsAPI) ListDimensions(ctx context.Context, opts RequestOptions) (result *ListDimensionsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "dimensions")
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
	return Execute[*ListDimensionsResponse](client, req, opts)
}

// GET /data/v1/dimensions
func (a *NetHTTPDimensionsAPI) ListDimensionsWithResponse(ctx context.Context, opts RequestOptions) (result *ListDimensionsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "dimensions")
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
	return ExecuteWithResponse[*ListDimensionsResponse](client, req, opts)
}

// GET /data/v1/dimensions/{DIMENSION_ID}
func (a *NetHTTPDimensionsAPI) ListDimensionValues(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (result *ListDimensionValuesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "dimensions", url.PathEscape(dIMENSIONID))
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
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
	return Execute[*ListDimensionValuesResponse](client, req, opts)
}

// GET /data/v1/dimensions/{DIMENSION_ID}
func (a *NetHTTPDimensionsAPI) ListDimensionValuesWithResponse(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (result *ListDimensionValuesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "dimensions", url.PathEscape(dIMENSIONID))
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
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
	return ExecuteWithResponse[*ListDimensionValuesResponse](client, req, opts)
}

// GET /data/v1/dimensions/{DIMENSION_ID}/elements
func (a *NetHTTPDimensionsAPI) ListDimensionElements(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, orderBy *ListDimensionElementsParamOrderBy, orderDirection *ListDimensionElementsParamOrderDirection, opts RequestOptions) (result *ListDimensionValuesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "dimensions", url.PathEscape(dIMENSIONID), "elements")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return Execute[*ListDimensionValuesResponse](client, req, opts)
}

// GET /data/v1/dimensions/{DIMENSION_ID}/elements
func (a *NetHTTPDimensionsAPI) ListDimensionElementsWithResponse(ctx context.Context, dIMENSIONID string, limit *int32, page *int32, filters []string, metricFilters []string, timeframe []string, orderBy *ListDimensionElementsParamOrderBy, orderDirection *ListDimensionElementsParamOrderDirection, opts RequestOptions) (result *ListDimensionValuesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "dimensions", url.PathEscape(dIMENSIONID), "elements")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return ExecuteWithResponse[*ListDimensionValuesResponse](client, req, opts)
}
