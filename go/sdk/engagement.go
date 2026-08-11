package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type EngagementAPI interface {
	// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
	GetEngagementHeatmapAsset(ctx context.Context, aSSETID string, timeframe []string, opts RequestOptions) (*GetEngagementHeatmapResponse, error)
	// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
	GetEngagementHeatmapAssetWithResponse(ctx context.Context, aSSETID string, timeframe []string, opts RequestOptions) (*GetEngagementHeatmapResponse, *http.Response, error)
	// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
	GetEngagementHeatmapVideo(ctx context.Context, vIDEOID string, timeframe []string, opts RequestOptions) (*GetEngagementHeatmapResponse, error)
	// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
	GetEngagementHeatmapVideoWithResponse(ctx context.Context, vIDEOID string, timeframe []string, opts RequestOptions) (*GetEngagementHeatmapResponse, *http.Response, error)
	// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
	GetEngagementHeatmapPlaybackId(ctx context.Context, pLAYBACKID string, timeframe []string, opts RequestOptions) (*GetEngagementHeatmapResponse, error)
	// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
	GetEngagementHeatmapPlaybackIdWithResponse(ctx context.Context, pLAYBACKID string, timeframe []string, opts RequestOptions) (*GetEngagementHeatmapResponse, *http.Response, error)
	// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
	GetEngagementHotspotsAsset(ctx context.Context, aSSETID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsAssetParamOrderDirection, opts RequestOptions) (*GetEngagementHotspotsResponse, error)
	// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
	GetEngagementHotspotsAssetWithResponse(ctx context.Context, aSSETID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsAssetParamOrderDirection, opts RequestOptions) (*GetEngagementHotspotsResponse, *http.Response, error)
	// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
	GetEngagementHotspotsVideo(ctx context.Context, vIDEOID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsVideoParamOrderDirection, opts RequestOptions) (*GetEngagementHotspotsResponse, error)
	// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
	GetEngagementHotspotsVideoWithResponse(ctx context.Context, vIDEOID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsVideoParamOrderDirection, opts RequestOptions) (*GetEngagementHotspotsResponse, *http.Response, error)
	// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
	GetEngagementHotspotsPlaybackId(ctx context.Context, pLAYBACKID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsPlaybackIdParamOrderDirection, opts RequestOptions) (*GetEngagementHotspotsResponse, error)
	// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
	GetEngagementHotspotsPlaybackIdWithResponse(ctx context.Context, pLAYBACKID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsPlaybackIdParamOrderDirection, opts RequestOptions) (*GetEngagementHotspotsResponse, *http.Response, error)
}

type NetHTTPEngagementAPI struct {
	client *APIClient
}

func NewNetHTTPEngagementAPI(client *APIClient) *NetHTTPEngagementAPI {
	return &NetHTTPEngagementAPI{client: client}
}

// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
func (a *NetHTTPEngagementAPI) GetEngagementHeatmapAsset(ctx context.Context, aSSETID string, timeframe []string, opts RequestOptions) (result *GetEngagementHeatmapResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "assets", url.PathEscape(aSSETID), "heatmap")
	q := u.Query()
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
	return Execute[*GetEngagementHeatmapResponse](client, req, opts)
}

// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
func (a *NetHTTPEngagementAPI) GetEngagementHeatmapAssetWithResponse(ctx context.Context, aSSETID string, timeframe []string, opts RequestOptions) (result *GetEngagementHeatmapResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "assets", url.PathEscape(aSSETID), "heatmap")
	q := u.Query()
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
	return ExecuteWithResponse[*GetEngagementHeatmapResponse](client, req, opts)
}

// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
func (a *NetHTTPEngagementAPI) GetEngagementHeatmapVideo(ctx context.Context, vIDEOID string, timeframe []string, opts RequestOptions) (result *GetEngagementHeatmapResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "videos", url.PathEscape(vIDEOID), "heatmap")
	q := u.Query()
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
	return Execute[*GetEngagementHeatmapResponse](client, req, opts)
}

// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
func (a *NetHTTPEngagementAPI) GetEngagementHeatmapVideoWithResponse(ctx context.Context, vIDEOID string, timeframe []string, opts RequestOptions) (result *GetEngagementHeatmapResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "videos", url.PathEscape(vIDEOID), "heatmap")
	q := u.Query()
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
	return ExecuteWithResponse[*GetEngagementHeatmapResponse](client, req, opts)
}

// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
func (a *NetHTTPEngagementAPI) GetEngagementHeatmapPlaybackId(ctx context.Context, pLAYBACKID string, timeframe []string, opts RequestOptions) (result *GetEngagementHeatmapResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "playback-ids", url.PathEscape(pLAYBACKID), "heatmap")
	q := u.Query()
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
	return Execute[*GetEngagementHeatmapResponse](client, req, opts)
}

// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
func (a *NetHTTPEngagementAPI) GetEngagementHeatmapPlaybackIdWithResponse(ctx context.Context, pLAYBACKID string, timeframe []string, opts RequestOptions) (result *GetEngagementHeatmapResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "playback-ids", url.PathEscape(pLAYBACKID), "heatmap")
	q := u.Query()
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
	return ExecuteWithResponse[*GetEngagementHeatmapResponse](client, req, opts)
}

// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
func (a *NetHTTPEngagementAPI) GetEngagementHotspotsAsset(ctx context.Context, aSSETID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsAssetParamOrderDirection, opts RequestOptions) (result *GetEngagementHotspotsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "assets", url.PathEscape(aSSETID), "hotspots")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return Execute[*GetEngagementHotspotsResponse](client, req, opts)
}

// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
func (a *NetHTTPEngagementAPI) GetEngagementHotspotsAssetWithResponse(ctx context.Context, aSSETID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsAssetParamOrderDirection, opts RequestOptions) (result *GetEngagementHotspotsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "assets", url.PathEscape(aSSETID), "hotspots")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return ExecuteWithResponse[*GetEngagementHotspotsResponse](client, req, opts)
}

// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
func (a *NetHTTPEngagementAPI) GetEngagementHotspotsVideo(ctx context.Context, vIDEOID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsVideoParamOrderDirection, opts RequestOptions) (result *GetEngagementHotspotsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "videos", url.PathEscape(vIDEOID), "hotspots")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return Execute[*GetEngagementHotspotsResponse](client, req, opts)
}

// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
func (a *NetHTTPEngagementAPI) GetEngagementHotspotsVideoWithResponse(ctx context.Context, vIDEOID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsVideoParamOrderDirection, opts RequestOptions) (result *GetEngagementHotspotsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "videos", url.PathEscape(vIDEOID), "hotspots")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return ExecuteWithResponse[*GetEngagementHotspotsResponse](client, req, opts)
}

// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
func (a *NetHTTPEngagementAPI) GetEngagementHotspotsPlaybackId(ctx context.Context, pLAYBACKID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsPlaybackIdParamOrderDirection, opts RequestOptions) (result *GetEngagementHotspotsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "playback-ids", url.PathEscape(pLAYBACKID), "hotspots")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return Execute[*GetEngagementHotspotsResponse](client, req, opts)
}

// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
func (a *NetHTTPEngagementAPI) GetEngagementHotspotsPlaybackIdWithResponse(ctx context.Context, pLAYBACKID string, timeframe []string, limit *int32, orderDirection *GetEngagementHotspotsPlaybackIdParamOrderDirection, opts RequestOptions) (result *GetEngagementHotspotsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "engagement", "playback-ids", url.PathEscape(pLAYBACKID), "hotspots")
	q := u.Query()
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return ExecuteWithResponse[*GetEngagementHotspotsResponse](client, req, opts)
}
