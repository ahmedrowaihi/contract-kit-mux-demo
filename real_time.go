package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type RealTimeAPI interface {
	// GET /data/v1/realtime/dimensions
	ListRealtimeDimensions(ctx context.Context, opts RequestOptions) (*ListRealTimeDimensionsResponse, error)
	// GET /data/v1/realtime/dimensions
	ListRealtimeDimensionsWithResponse(ctx context.Context, opts RequestOptions) (*ListRealTimeDimensionsResponse, *http.Response, error)
	// GET /data/v1/realtime/metrics
	ListRealtimeMetrics(ctx context.Context, opts RequestOptions) (*ListRealTimeMetricsResponse, error)
	// GET /data/v1/realtime/metrics
	ListRealtimeMetricsWithResponse(ctx context.Context, opts RequestOptions) (*ListRealTimeMetricsResponse, *http.Response, error)
	// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
	GetRealtimeBreakdown(ctx context.Context, rEALTIMEMETRICID GetRealtimeBreakdownParamREALTIMEMETRICID, dimension *GetRealtimeBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetRealtimeBreakdownParamOrderBy, orderDirection *GetRealtimeBreakdownParamOrderDirection, opts RequestOptions) (*GetRealTimeBreakdownResponse, error)
	// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
	GetRealtimeBreakdownWithResponse(ctx context.Context, rEALTIMEMETRICID GetRealtimeBreakdownParamREALTIMEMETRICID, dimension *GetRealtimeBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetRealtimeBreakdownParamOrderBy, orderDirection *GetRealtimeBreakdownParamOrderDirection, opts RequestOptions) (*GetRealTimeBreakdownResponse, *http.Response, error)
	// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
	GetRealtimeHistogramTimeseries(ctx context.Context, rEALTIMEHISTOGRAMMETRICID GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICID, filters []string, opts RequestOptions) (*GetRealTimeHistogramTimeseriesResponse, error)
	// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
	GetRealtimeHistogramTimeseriesWithResponse(ctx context.Context, rEALTIMEHISTOGRAMMETRICID GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICID, filters []string, opts RequestOptions) (*GetRealTimeHistogramTimeseriesResponse, *http.Response, error)
	// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
	GetRealtimeTimeseries(ctx context.Context, rEALTIMEMETRICID GetRealtimeTimeseriesParamREALTIMEMETRICID, filters []string, timestamp *int32, opts RequestOptions) (*GetRealTimeTimeseriesResponse, error)
	// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
	GetRealtimeTimeseriesWithResponse(ctx context.Context, rEALTIMEMETRICID GetRealtimeTimeseriesParamREALTIMEMETRICID, filters []string, timestamp *int32, opts RequestOptions) (*GetRealTimeTimeseriesResponse, *http.Response, error)
}

type NetHTTPRealTimeAPI struct {
	client *APIClient
}

func NewNetHTTPRealTimeAPI(client *APIClient) *NetHTTPRealTimeAPI {
	return &NetHTTPRealTimeAPI{client: client}
}

// GET /data/v1/realtime/dimensions
func (a *NetHTTPRealTimeAPI) ListRealtimeDimensions(ctx context.Context, opts RequestOptions) (result *ListRealTimeDimensionsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "dimensions")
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
	return Execute[*ListRealTimeDimensionsResponse](client, req, opts)
}

// GET /data/v1/realtime/dimensions
func (a *NetHTTPRealTimeAPI) ListRealtimeDimensionsWithResponse(ctx context.Context, opts RequestOptions) (result *ListRealTimeDimensionsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "dimensions")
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
	return ExecuteWithResponse[*ListRealTimeDimensionsResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics
func (a *NetHTTPRealTimeAPI) ListRealtimeMetrics(ctx context.Context, opts RequestOptions) (result *ListRealTimeMetricsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics")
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
	return Execute[*ListRealTimeMetricsResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics
func (a *NetHTTPRealTimeAPI) ListRealtimeMetricsWithResponse(ctx context.Context, opts RequestOptions) (result *ListRealTimeMetricsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics")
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
	return ExecuteWithResponse[*ListRealTimeMetricsResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
func (a *NetHTTPRealTimeAPI) GetRealtimeBreakdown(ctx context.Context, rEALTIMEMETRICID GetRealtimeBreakdownParamREALTIMEMETRICID, dimension *GetRealtimeBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetRealtimeBreakdownParamOrderBy, orderDirection *GetRealtimeBreakdownParamOrderDirection, opts RequestOptions) (result *GetRealTimeBreakdownResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics", url.PathEscape(fmt.Sprint(rEALTIMEMETRICID)), "breakdown")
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
	return Execute[*GetRealTimeBreakdownResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
func (a *NetHTTPRealTimeAPI) GetRealtimeBreakdownWithResponse(ctx context.Context, rEALTIMEMETRICID GetRealtimeBreakdownParamREALTIMEMETRICID, dimension *GetRealtimeBreakdownParamDimension, timestamp *int32, filters []string, orderBy *GetRealtimeBreakdownParamOrderBy, orderDirection *GetRealtimeBreakdownParamOrderDirection, opts RequestOptions) (result *GetRealTimeBreakdownResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics", url.PathEscape(fmt.Sprint(rEALTIMEMETRICID)), "breakdown")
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
	return ExecuteWithResponse[*GetRealTimeBreakdownResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
func (a *NetHTTPRealTimeAPI) GetRealtimeHistogramTimeseries(ctx context.Context, rEALTIMEHISTOGRAMMETRICID GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICID, filters []string, opts RequestOptions) (result *GetRealTimeHistogramTimeseriesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics", url.PathEscape(fmt.Sprint(rEALTIMEHISTOGRAMMETRICID)), "histogram-timeseries")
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
	return Execute[*GetRealTimeHistogramTimeseriesResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
func (a *NetHTTPRealTimeAPI) GetRealtimeHistogramTimeseriesWithResponse(ctx context.Context, rEALTIMEHISTOGRAMMETRICID GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICID, filters []string, opts RequestOptions) (result *GetRealTimeHistogramTimeseriesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics", url.PathEscape(fmt.Sprint(rEALTIMEHISTOGRAMMETRICID)), "histogram-timeseries")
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
	return ExecuteWithResponse[*GetRealTimeHistogramTimeseriesResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
func (a *NetHTTPRealTimeAPI) GetRealtimeTimeseries(ctx context.Context, rEALTIMEMETRICID GetRealtimeTimeseriesParamREALTIMEMETRICID, filters []string, timestamp *int32, opts RequestOptions) (result *GetRealTimeTimeseriesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics", url.PathEscape(fmt.Sprint(rEALTIMEMETRICID)), "timeseries")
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
	return Execute[*GetRealTimeTimeseriesResponse](client, req, opts)
}

// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
func (a *NetHTTPRealTimeAPI) GetRealtimeTimeseriesWithResponse(ctx context.Context, rEALTIMEMETRICID GetRealtimeTimeseriesParamREALTIMEMETRICID, filters []string, timestamp *int32, opts RequestOptions) (result *GetRealTimeTimeseriesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "realtime", "metrics", url.PathEscape(fmt.Sprint(rEALTIMEMETRICID)), "timeseries")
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
	return ExecuteWithResponse[*GetRealTimeTimeseriesResponse](client, req, opts)
}
