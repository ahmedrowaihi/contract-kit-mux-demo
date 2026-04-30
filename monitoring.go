package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type MonitoringAPI interface {
	// GET /data/v1/monitoring/dimensions
	ListMonitoringDimensions(ctx context.Context, opts RequestOptions) (*ListMonitoringDimensionsResponse, error)
	// GET /data/v1/monitoring/dimensions
	ListMonitoringDimensionsWithResponse(ctx context.Context, opts RequestOptions) (*ListMonitoringDimensionsResponse, *http.Response, error)
	// GET /data/v1/monitoring/metrics
	ListMonitoringMetrics(ctx context.Context, opts RequestOptions) (*ListMonitoringMetricsResponse, error)
	// GET /data/v1/monitoring/metrics
	ListMonitoringMetricsWithResponse(ctx context.Context, opts RequestOptions) (*ListMonitoringMetricsResponse, *http.Response, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
	GetMonitoringBreakdown(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetMonitoringBreakdownParamOrderBy, orderDirection *GetMonitoringBreakdownParamOrderDirection, opts RequestOptions) (*GetMonitoringBreakdownResponse, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
	GetMonitoringBreakdownWithResponse(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetMonitoringBreakdownParamOrderBy, orderDirection *GetMonitoringBreakdownParamOrderDirection, opts RequestOptions) (*GetMonitoringBreakdownResponse, *http.Response, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
	GetMonitoringBreakdownTimeseries(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownTimeseriesParamDimension, timeframe []string, filters []string, limit *int32, orderBy *GetMonitoringBreakdownTimeseriesParamOrderBy, orderDirection *GetMonitoringBreakdownTimeseriesParamOrderDirection, opts RequestOptions) (*GetMonitoringBreakdownTimeseriesResponse, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
	GetMonitoringBreakdownTimeseriesWithResponse(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownTimeseriesParamDimension, timeframe []string, filters []string, limit *int32, orderBy *GetMonitoringBreakdownTimeseriesParamOrderBy, orderDirection *GetMonitoringBreakdownTimeseriesParamOrderDirection, opts RequestOptions) (*GetMonitoringBreakdownTimeseriesResponse, *http.Response, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
	GetMonitoringHistogramTimeseries(ctx context.Context, mONITORINGHISTOGRAMMETRICID GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICID, filters []string, opts RequestOptions) (*GetMonitoringHistogramTimeseriesResponse, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
	GetMonitoringHistogramTimeseriesWithResponse(ctx context.Context, mONITORINGHISTOGRAMMETRICID GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICID, filters []string, opts RequestOptions) (*GetMonitoringHistogramTimeseriesResponse, *http.Response, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
	GetMonitoringTimeseries(ctx context.Context, mONITORINGMETRICID GetMonitoringTimeseriesParamMONITORINGMETRICID, filters []string, timestamp *int32, opts RequestOptions) (*GetMonitoringTimeseriesResponse, error)
	// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
	GetMonitoringTimeseriesWithResponse(ctx context.Context, mONITORINGMETRICID GetMonitoringTimeseriesParamMONITORINGMETRICID, filters []string, timestamp *int32, opts RequestOptions) (*GetMonitoringTimeseriesResponse, *http.Response, error)
}

type NetHTTPMonitoringAPI struct {
	client *APIClient
}

func NewNetHTTPMonitoringAPI(client *APIClient) *NetHTTPMonitoringAPI {
	return &NetHTTPMonitoringAPI{client: client}
}

// GET /data/v1/monitoring/dimensions
func (a *NetHTTPMonitoringAPI) ListMonitoringDimensions(ctx context.Context, opts RequestOptions) (result *ListMonitoringDimensionsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "dimensions")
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
	return Execute[*ListMonitoringDimensionsResponse](client, req, opts)
}

// GET /data/v1/monitoring/dimensions
func (a *NetHTTPMonitoringAPI) ListMonitoringDimensionsWithResponse(ctx context.Context, opts RequestOptions) (result *ListMonitoringDimensionsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "dimensions")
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
	return ExecuteWithResponse[*ListMonitoringDimensionsResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics
func (a *NetHTTPMonitoringAPI) ListMonitoringMetrics(ctx context.Context, opts RequestOptions) (result *ListMonitoringMetricsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics")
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
	return Execute[*ListMonitoringMetricsResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics
func (a *NetHTTPMonitoringAPI) ListMonitoringMetricsWithResponse(ctx context.Context, opts RequestOptions) (result *ListMonitoringMetricsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics")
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
	return ExecuteWithResponse[*ListMonitoringMetricsResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
func (a *NetHTTPMonitoringAPI) GetMonitoringBreakdown(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetMonitoringBreakdownParamOrderBy, orderDirection *GetMonitoringBreakdownParamOrderDirection, opts RequestOptions) (result *GetMonitoringBreakdownResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGMETRICID)), "breakdown")
	q := u.Query()
	URLEncoding.AddScalar(q, "dimension", dimension)
	URLEncoding.AddScalar(q, "timestamp", timestamp)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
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
	return Execute[*GetMonitoringBreakdownResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
func (a *NetHTTPMonitoringAPI) GetMonitoringBreakdownWithResponse(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetMonitoringBreakdownParamOrderBy, orderDirection *GetMonitoringBreakdownParamOrderDirection, opts RequestOptions) (result *GetMonitoringBreakdownResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGMETRICID)), "breakdown")
	q := u.Query()
	URLEncoding.AddScalar(q, "dimension", dimension)
	URLEncoding.AddScalar(q, "timestamp", timestamp)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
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
	return ExecuteWithResponse[*GetMonitoringBreakdownResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
func (a *NetHTTPMonitoringAPI) GetMonitoringBreakdownTimeseries(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownTimeseriesParamDimension, timeframe []string, filters []string, limit *int32, orderBy *GetMonitoringBreakdownTimeseriesParamOrderBy, orderDirection *GetMonitoringBreakdownTimeseriesParamOrderDirection, opts RequestOptions) (result *GetMonitoringBreakdownTimeseriesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGMETRICID)), "breakdown-timeseries")
	q := u.Query()
	URLEncoding.AddScalar(q, "dimension", dimension)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return Execute[*GetMonitoringBreakdownTimeseriesResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
func (a *NetHTTPMonitoringAPI) GetMonitoringBreakdownTimeseriesWithResponse(ctx context.Context, mONITORINGMETRICID GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID, dimension *GetMonitoringBreakdownTimeseriesParamDimension, timeframe []string, filters []string, limit *int32, orderBy *GetMonitoringBreakdownTimeseriesParamOrderBy, orderDirection *GetMonitoringBreakdownTimeseriesParamOrderDirection, opts RequestOptions) (result *GetMonitoringBreakdownTimeseriesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGMETRICID)), "breakdown-timeseries")
	q := u.Query()
	URLEncoding.AddScalar(q, "dimension", dimension)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return ExecuteWithResponse[*GetMonitoringBreakdownTimeseriesResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
func (a *NetHTTPMonitoringAPI) GetMonitoringHistogramTimeseries(ctx context.Context, mONITORINGHISTOGRAMMETRICID GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICID, filters []string, opts RequestOptions) (result *GetMonitoringHistogramTimeseriesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGHISTOGRAMMETRICID)), "histogram-timeseries")
	q := u.Query()
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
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
	return Execute[*GetMonitoringHistogramTimeseriesResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
func (a *NetHTTPMonitoringAPI) GetMonitoringHistogramTimeseriesWithResponse(ctx context.Context, mONITORINGHISTOGRAMMETRICID GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICID, filters []string, opts RequestOptions) (result *GetMonitoringHistogramTimeseriesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGHISTOGRAMMETRICID)), "histogram-timeseries")
	q := u.Query()
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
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
	return ExecuteWithResponse[*GetMonitoringHistogramTimeseriesResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
func (a *NetHTTPMonitoringAPI) GetMonitoringTimeseries(ctx context.Context, mONITORINGMETRICID GetMonitoringTimeseriesParamMONITORINGMETRICID, filters []string, timestamp *int32, opts RequestOptions) (result *GetMonitoringTimeseriesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGMETRICID)), "timeseries")
	q := u.Query()
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "timestamp", timestamp)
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
	return Execute[*GetMonitoringTimeseriesResponse](client, req, opts)
}

// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
func (a *NetHTTPMonitoringAPI) GetMonitoringTimeseriesWithResponse(ctx context.Context, mONITORINGMETRICID GetMonitoringTimeseriesParamMONITORINGMETRICID, filters []string, timestamp *int32, opts RequestOptions) (result *GetMonitoringTimeseriesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "monitoring", "metrics", url.PathEscape(fmt.Sprint(mONITORINGMETRICID)), "timeseries")
	q := u.Query()
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "timestamp", timestamp)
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
	return ExecuteWithResponse[*GetMonitoringTimeseriesResponse](client, req, opts)
}
