package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type MetricsAPI interface {
	// GET /data/v1/metrics/{METRIC_ID}/breakdown
	ListBreakdownValues(ctx context.Context, mETRICID ListBreakdownValuesParamMETRICID, groupBy *ListBreakdownValuesParamGroupBy, measurement *ListBreakdownValuesParamMeasurement, filters []string, metricFilters []string, limit *int32, page *int32, orderBy *ListBreakdownValuesParamOrderBy, orderDirection *ListBreakdownValuesParamOrderDirection, timeframe []string, opts RequestOptions) (*ListBreakdownValuesResponse, error)
	// GET /data/v1/metrics/{METRIC_ID}/breakdown
	ListBreakdownValuesWithResponse(ctx context.Context, mETRICID ListBreakdownValuesParamMETRICID, groupBy *ListBreakdownValuesParamGroupBy, measurement *ListBreakdownValuesParamMeasurement, filters []string, metricFilters []string, limit *int32, page *int32, orderBy *ListBreakdownValuesParamOrderBy, orderDirection *ListBreakdownValuesParamOrderDirection, timeframe []string, opts RequestOptions) (*ListBreakdownValuesResponse, *http.Response, error)
	// GET /data/v1/metrics/{METRIC_ID}/overall
	GetOverallValues(ctx context.Context, mETRICID GetOverallValuesParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetOverallValuesParamMeasurement, opts RequestOptions) (*GetOverallValuesResponse, error)
	// GET /data/v1/metrics/{METRIC_ID}/overall
	GetOverallValuesWithResponse(ctx context.Context, mETRICID GetOverallValuesParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetOverallValuesParamMeasurement, opts RequestOptions) (*GetOverallValuesResponse, *http.Response, error)
	// GET /data/v1/metrics/{METRIC_ID}/insights
	ListInsights(ctx context.Context, mETRICID ListInsightsParamMETRICID, measurement *ListInsightsParamMeasurement, orderDirection *ListInsightsParamOrderDirection, timeframe []string, filters []string, metricFilters []string, opts RequestOptions) (*ListInsightsResponse, error)
	// GET /data/v1/metrics/{METRIC_ID}/insights
	ListInsightsWithResponse(ctx context.Context, mETRICID ListInsightsParamMETRICID, measurement *ListInsightsParamMeasurement, orderDirection *ListInsightsParamOrderDirection, timeframe []string, filters []string, metricFilters []string, opts RequestOptions) (*ListInsightsResponse, *http.Response, error)
	// GET /data/v1/metrics/{METRIC_ID}/timeseries
	GetMetricTimeseriesData(ctx context.Context, mETRICID GetMetricTimeseriesDataParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetMetricTimeseriesDataParamMeasurement, orderDirection *GetMetricTimeseriesDataParamOrderDirection, groupBy *GetMetricTimeseriesDataParamGroupBy, opts RequestOptions) (*GetMetricTimeseriesDataResponse, error)
	// GET /data/v1/metrics/{METRIC_ID}/timeseries
	GetMetricTimeseriesDataWithResponse(ctx context.Context, mETRICID GetMetricTimeseriesDataParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetMetricTimeseriesDataParamMeasurement, orderDirection *GetMetricTimeseriesDataParamOrderDirection, groupBy *GetMetricTimeseriesDataParamGroupBy, opts RequestOptions) (*GetMetricTimeseriesDataResponse, *http.Response, error)
	// GET /data/v1/metrics/comparison
	ListAllMetricValues(ctx context.Context, timeframe []string, filters []string, metricFilters []string, dimension *ListAllMetricValuesParamDimension, value *string, opts RequestOptions) (*ListAllMetricValuesResponse, error)
	// GET /data/v1/metrics/comparison
	ListAllMetricValuesWithResponse(ctx context.Context, timeframe []string, filters []string, metricFilters []string, dimension *ListAllMetricValuesParamDimension, value *string, opts RequestOptions) (*ListAllMetricValuesResponse, *http.Response, error)
}

type NetHTTPMetricsAPI struct {
	client *APIClient
}

func NewNetHTTPMetricsAPI(client *APIClient) *NetHTTPMetricsAPI {
	return &NetHTTPMetricsAPI{client: client}
}

// GET /data/v1/metrics/{METRIC_ID}/breakdown
func (a *NetHTTPMetricsAPI) ListBreakdownValues(ctx context.Context, mETRICID ListBreakdownValuesParamMETRICID, groupBy *ListBreakdownValuesParamGroupBy, measurement *ListBreakdownValuesParamMeasurement, filters []string, metricFilters []string, limit *int32, page *int32, orderBy *ListBreakdownValuesParamOrderBy, orderDirection *ListBreakdownValuesParamOrderDirection, timeframe []string, opts RequestOptions) (result *ListBreakdownValuesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "breakdown")
	q := u.Query()
	URLEncoding.AddScalar(q, "group_by", groupBy)
	URLEncoding.AddScalar(q, "measurement", measurement)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return Execute[*ListBreakdownValuesResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/breakdown
func (a *NetHTTPMetricsAPI) ListBreakdownValuesWithResponse(ctx context.Context, mETRICID ListBreakdownValuesParamMETRICID, groupBy *ListBreakdownValuesParamGroupBy, measurement *ListBreakdownValuesParamMeasurement, filters []string, metricFilters []string, limit *int32, page *int32, orderBy *ListBreakdownValuesParamOrderBy, orderDirection *ListBreakdownValuesParamOrderDirection, timeframe []string, opts RequestOptions) (result *ListBreakdownValuesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "breakdown")
	q := u.Query()
	URLEncoding.AddScalar(q, "group_by", groupBy)
	URLEncoding.AddScalar(q, "measurement", measurement)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return ExecuteWithResponse[*ListBreakdownValuesResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/overall
func (a *NetHTTPMetricsAPI) GetOverallValues(ctx context.Context, mETRICID GetOverallValuesParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetOverallValuesParamMeasurement, opts RequestOptions) (result *GetOverallValuesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "overall")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "measurement", measurement)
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
	return Execute[*GetOverallValuesResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/overall
func (a *NetHTTPMetricsAPI) GetOverallValuesWithResponse(ctx context.Context, mETRICID GetOverallValuesParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetOverallValuesParamMeasurement, opts RequestOptions) (result *GetOverallValuesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "overall")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "measurement", measurement)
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
	return ExecuteWithResponse[*GetOverallValuesResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/insights
func (a *NetHTTPMetricsAPI) ListInsights(ctx context.Context, mETRICID ListInsightsParamMETRICID, measurement *ListInsightsParamMeasurement, orderDirection *ListInsightsParamOrderDirection, timeframe []string, filters []string, metricFilters []string, opts RequestOptions) (result *ListInsightsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "insights")
	q := u.Query()
	URLEncoding.AddScalar(q, "measurement", measurement)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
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
	return Execute[*ListInsightsResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/insights
func (a *NetHTTPMetricsAPI) ListInsightsWithResponse(ctx context.Context, mETRICID ListInsightsParamMETRICID, measurement *ListInsightsParamMeasurement, orderDirection *ListInsightsParamOrderDirection, timeframe []string, filters []string, metricFilters []string, opts RequestOptions) (result *ListInsightsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "insights")
	q := u.Query()
	URLEncoding.AddScalar(q, "measurement", measurement)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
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
	return ExecuteWithResponse[*ListInsightsResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/timeseries
func (a *NetHTTPMetricsAPI) GetMetricTimeseriesData(ctx context.Context, mETRICID GetMetricTimeseriesDataParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetMetricTimeseriesDataParamMeasurement, orderDirection *GetMetricTimeseriesDataParamOrderDirection, groupBy *GetMetricTimeseriesDataParamGroupBy, opts RequestOptions) (result *GetMetricTimeseriesDataResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "timeseries")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "measurement", measurement)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
	URLEncoding.AddScalar(q, "group_by", groupBy)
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
	return Execute[*GetMetricTimeseriesDataResponse](client, req, opts)
}

// GET /data/v1/metrics/{METRIC_ID}/timeseries
func (a *NetHTTPMetricsAPI) GetMetricTimeseriesDataWithResponse(ctx context.Context, mETRICID GetMetricTimeseriesDataParamMETRICID, timeframe []string, filters []string, metricFilters []string, measurement *GetMetricTimeseriesDataParamMeasurement, orderDirection *GetMetricTimeseriesDataParamOrderDirection, groupBy *GetMetricTimeseriesDataParamGroupBy, opts RequestOptions) (result *GetMetricTimeseriesDataResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", url.PathEscape(fmt.Sprint(mETRICID)), "timeseries")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "measurement", measurement)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
	URLEncoding.AddScalar(q, "group_by", groupBy)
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
	return ExecuteWithResponse[*GetMetricTimeseriesDataResponse](client, req, opts)
}

// GET /data/v1/metrics/comparison
func (a *NetHTTPMetricsAPI) ListAllMetricValues(ctx context.Context, timeframe []string, filters []string, metricFilters []string, dimension *ListAllMetricValuesParamDimension, value *string, opts RequestOptions) (result *ListAllMetricValuesResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", "comparison")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "dimension", dimension)
	URLEncoding.AddScalar(q, "value", value)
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
	return Execute[*ListAllMetricValuesResponse](client, req, opts)
}

// GET /data/v1/metrics/comparison
func (a *NetHTTPMetricsAPI) ListAllMetricValuesWithResponse(ctx context.Context, timeframe []string, filters []string, metricFilters []string, dimension *ListAllMetricValuesParamDimension, value *string, opts RequestOptions) (result *ListAllMetricValuesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "metrics", "comparison")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddArray(q, "filters[]", filters, QueryStyleForm, true)
	URLEncoding.AddArray(q, "metric_filters[]", metricFilters, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "dimension", dimension)
	URLEncoding.AddScalar(q, "value", value)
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
	return ExecuteWithResponse[*ListAllMetricValuesResponse](client, req, opts)
}
