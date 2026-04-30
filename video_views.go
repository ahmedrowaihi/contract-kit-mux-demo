package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type VideoViewsAPI interface {
	// GET /data/v1/video-views
	ListVideoViews(ctx context.Context, limit *int32, page *int32, viewerId *string, errorId *int32, orderDirection *ListVideoViewsParamOrderDirection, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (*ListVideoViewsResponse, error)
	// GET /data/v1/video-views
	ListVideoViewsWithResponse(ctx context.Context, limit *int32, page *int32, viewerId *string, errorId *int32, orderDirection *ListVideoViewsParamOrderDirection, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (*ListVideoViewsResponse, *http.Response, error)
	// GET /data/v1/video-views/{VIDEO_VIEW_ID}
	GetVideoView(ctx context.Context, vIDEOVIEWID string, opts RequestOptions) (*VideoViewResponse, error)
	// GET /data/v1/video-views/{VIDEO_VIEW_ID}
	GetVideoViewWithResponse(ctx context.Context, vIDEOVIEWID string, opts RequestOptions) (*VideoViewResponse, *http.Response, error)
}

type NetHTTPVideoViewsAPI struct {
	client *APIClient
}

func NewNetHTTPVideoViewsAPI(client *APIClient) *NetHTTPVideoViewsAPI {
	return &NetHTTPVideoViewsAPI{client: client}
}

// GET /data/v1/video-views
func (a *NetHTTPVideoViewsAPI) ListVideoViews(ctx context.Context, limit *int32, page *int32, viewerId *string, errorId *int32, orderDirection *ListVideoViewsParamOrderDirection, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (result *ListVideoViewsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "video-views")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "viewer_id", viewerId)
	URLEncoding.AddScalar(q, "error_id", errorId)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return Execute[*ListVideoViewsResponse](client, req, opts)
}

// GET /data/v1/video-views
func (a *NetHTTPVideoViewsAPI) ListVideoViewsWithResponse(ctx context.Context, limit *int32, page *int32, viewerId *string, errorId *int32, orderDirection *ListVideoViewsParamOrderDirection, filters []string, metricFilters []string, timeframe []string, opts RequestOptions) (result *ListVideoViewsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "video-views")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "viewer_id", viewerId)
	URLEncoding.AddScalar(q, "error_id", errorId)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return ExecuteWithResponse[*ListVideoViewsResponse](client, req, opts)
}

// GET /data/v1/video-views/{VIDEO_VIEW_ID}
func (a *NetHTTPVideoViewsAPI) GetVideoView(ctx context.Context, vIDEOVIEWID string, opts RequestOptions) (result *VideoViewResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "video-views", url.PathEscape(vIDEOVIEWID))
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
	return Execute[*VideoViewResponse](client, req, opts)
}

// GET /data/v1/video-views/{VIDEO_VIEW_ID}
func (a *NetHTTPVideoViewsAPI) GetVideoViewWithResponse(ctx context.Context, vIDEOVIEWID string, opts RequestOptions) (result *VideoViewResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "video-views", url.PathEscape(vIDEOVIEWID))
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
	return ExecuteWithResponse[*VideoViewResponse](client, req, opts)
}
