package mux

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
)

type LiveStreamsAPI interface {
	// GET /video/v1/live-streams
	ListLiveStreams(ctx context.Context, limit *int32, page *int32, streamKey *string, status *LiveStreamStatus, opts RequestOptions) (*ListLiveStreamsResponse, error)
	// GET /video/v1/live-streams
	ListLiveStreamsWithResponse(ctx context.Context, limit *int32, page *int32, streamKey *string, status *LiveStreamStatus, opts RequestOptions) (*ListLiveStreamsResponse, *http.Response, error)
	// POST /video/v1/live-streams
	CreateLiveStream(ctx context.Context, body *CreateLiveStreamRequest, opts RequestOptions) (*LiveStreamResponse, error)
	// POST /video/v1/live-streams
	CreateLiveStreamWithResponse(ctx context.Context, body *CreateLiveStreamRequest, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// GET /video/v1/live-streams/{LIVE_STREAM_ID}
	GetLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*LiveStreamResponse, error)
	// GET /video/v1/live-streams/{LIVE_STREAM_ID}
	GetLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
	DeleteLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) error
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
	DeleteLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*http.Response, error)
	// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
	UpdateLiveStream(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamRequest, opts RequestOptions) (*LiveStreamResponse, error)
	// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
	UpdateLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamRequest, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
	CreateLiveStreamPlaybackId(ctx context.Context, lIVESTREAMID string, body *CreatePlaybackIDRequest, opts RequestOptions) (*CreatePlaybackIDResponse, error)
	// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
	CreateLiveStreamPlaybackIdWithResponse(ctx context.Context, lIVESTREAMID string, body *CreatePlaybackIDRequest, opts RequestOptions) (*CreatePlaybackIDResponse, *http.Response, error)
	// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
	GetLiveStreamPlaybackId(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (*GetLiveStreamPlaybackIDResponse, error)
	// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
	GetLiveStreamPlaybackIdWithResponse(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (*GetLiveStreamPlaybackIDResponse, *http.Response, error)
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
	DeleteLiveStreamPlaybackId(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) error
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
	DeleteLiveStreamPlaybackIdWithResponse(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (*http.Response, error)
	// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
	ResetStreamKey(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*LiveStreamResponse, error)
	// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
	ResetStreamKeyWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
	SignalLiveStreamComplete(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*SignalLiveStreamCompleteResponse, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
	SignalLiveStreamCompleteWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*SignalLiveStreamCompleteResponse, *http.Response, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
	DisableLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*DisableLiveStreamResponse, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
	DisableLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*DisableLiveStreamResponse, *http.Response, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
	EnableLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*EnableLiveStreamResponse, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
	EnableLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*EnableLiveStreamResponse, *http.Response, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
	UpdateLiveStreamEmbeddedSubtitles(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamEmbeddedSubtitlesRequest, opts RequestOptions) (*LiveStreamResponse, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
	UpdateLiveStreamEmbeddedSubtitlesWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamEmbeddedSubtitlesRequest, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
	UpdateLiveStreamGeneratedSubtitles(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamGeneratedSubtitlesRequest, opts RequestOptions) (*LiveStreamResponse, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
	UpdateLiveStreamGeneratedSubtitlesWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamGeneratedSubtitlesRequest, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
	CreateLiveStreamSimulcastTarget(ctx context.Context, lIVESTREAMID string, body *CreateSimulcastTargetRequest, opts RequestOptions) (*SimulcastTargetResponse, error)
	// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
	CreateLiveStreamSimulcastTargetWithResponse(ctx context.Context, lIVESTREAMID string, body *CreateSimulcastTargetRequest, opts RequestOptions) (*SimulcastTargetResponse, *http.Response, error)
	// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
	GetLiveStreamSimulcastTarget(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (*SimulcastTargetResponse, error)
	// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
	GetLiveStreamSimulcastTargetWithResponse(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (*SimulcastTargetResponse, *http.Response, error)
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
	DeleteLiveStreamSimulcastTarget(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) error
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
	DeleteLiveStreamSimulcastTargetWithResponse(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (*http.Response, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
	UpdateLiveStreamNewAssetSettingsStaticRenditions(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest, opts RequestOptions) (*LiveStreamResponse, error)
	// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
	UpdateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest, opts RequestOptions) (*LiveStreamResponse, *http.Response, error)
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
	DeleteLiveStreamNewAssetSettingsStaticRenditions(ctx context.Context, lIVESTREAMID string, opts RequestOptions) error
	// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
	DeleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (*http.Response, error)
}

type NetHTTPLiveStreamsAPI struct {
	client *APIClient
}

func NewNetHTTPLiveStreamsAPI(client *APIClient) *NetHTTPLiveStreamsAPI {
	return &NetHTTPLiveStreamsAPI{client: client}
}

// GET /video/v1/live-streams
func (a *NetHTTPLiveStreamsAPI) ListLiveStreams(ctx context.Context, limit *int32, page *int32, streamKey *string, status *LiveStreamStatus, opts RequestOptions) (result *ListLiveStreamsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "stream_key", streamKey)
	URLEncoding.AddScalar(q, "status", status)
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
	return Execute[*ListLiveStreamsResponse](client, req, opts)
}

// GET /video/v1/live-streams
func (a *NetHTTPLiveStreamsAPI) ListLiveStreamsWithResponse(ctx context.Context, limit *int32, page *int32, streamKey *string, status *LiveStreamStatus, opts RequestOptions) (result *ListLiveStreamsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "stream_key", streamKey)
	URLEncoding.AddScalar(q, "status", status)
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
	return ExecuteWithResponse[*ListLiveStreamsResponse](client, req, opts)
}

// POST /video/v1/live-streams
func (a *NetHTTPLiveStreamsAPI) CreateLiveStream(ctx context.Context, body *CreateLiveStreamRequest, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// POST /video/v1/live-streams
func (a *NetHTTPLiveStreamsAPI) CreateLiveStreamWithResponse(ctx context.Context, body *CreateLiveStreamRequest, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// GET /video/v1/live-streams/{LIVE_STREAM_ID}
func (a *NetHTTPLiveStreamsAPI) GetLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID))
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// GET /video/v1/live-streams/{LIVE_STREAM_ID}
func (a *NetHTTPLiveStreamsAPI) GetLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID))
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnit(client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnitWithResponse(client, req, opts)
}

// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStream(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamRequest, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID))
	req, err := http.NewRequestWithContext(ctx, "PATCH", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamRequest, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID))
	req, err := http.NewRequestWithContext(ctx, "PATCH", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
func (a *NetHTTPLiveStreamsAPI) CreateLiveStreamPlaybackId(ctx context.Context, lIVESTREAMID string, body *CreatePlaybackIDRequest, opts RequestOptions) (result *CreatePlaybackIDResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "playback-ids")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*CreatePlaybackIDResponse](client, req, opts)
}

// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
func (a *NetHTTPLiveStreamsAPI) CreateLiveStreamPlaybackIdWithResponse(ctx context.Context, lIVESTREAMID string, body *CreatePlaybackIDRequest, opts RequestOptions) (result *CreatePlaybackIDResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "playback-ids")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*CreatePlaybackIDResponse](client, req, opts)
}

// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPLiveStreamsAPI) GetLiveStreamPlaybackId(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (result *GetLiveStreamPlaybackIDResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "playback-ids", url.PathEscape(pLAYBACKID))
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
	return Execute[*GetLiveStreamPlaybackIDResponse](client, req, opts)
}

// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPLiveStreamsAPI) GetLiveStreamPlaybackIdWithResponse(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (result *GetLiveStreamPlaybackIDResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "playback-ids", url.PathEscape(pLAYBACKID))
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
	return ExecuteWithResponse[*GetLiveStreamPlaybackIDResponse](client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamPlaybackId(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "playback-ids", url.PathEscape(pLAYBACKID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnit(client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamPlaybackIdWithResponse(ctx context.Context, lIVESTREAMID string, pLAYBACKID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "playback-ids", url.PathEscape(pLAYBACKID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnitWithResponse(client, req, opts)
}

// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
func (a *NetHTTPLiveStreamsAPI) ResetStreamKey(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "reset-stream-key")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
func (a *NetHTTPLiveStreamsAPI) ResetStreamKeyWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "reset-stream-key")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
func (a *NetHTTPLiveStreamsAPI) SignalLiveStreamComplete(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *SignalLiveStreamCompleteResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "complete")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return Execute[*SignalLiveStreamCompleteResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
func (a *NetHTTPLiveStreamsAPI) SignalLiveStreamCompleteWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *SignalLiveStreamCompleteResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "complete")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return ExecuteWithResponse[*SignalLiveStreamCompleteResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
func (a *NetHTTPLiveStreamsAPI) DisableLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *DisableLiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "disable")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return Execute[*DisableLiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
func (a *NetHTTPLiveStreamsAPI) DisableLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *DisableLiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "disable")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return ExecuteWithResponse[*DisableLiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
func (a *NetHTTPLiveStreamsAPI) EnableLiveStream(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *EnableLiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "enable")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return Execute[*EnableLiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
func (a *NetHTTPLiveStreamsAPI) EnableLiveStreamWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (result *EnableLiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "enable")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return ExecuteWithResponse[*EnableLiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamEmbeddedSubtitles(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamEmbeddedSubtitlesRequest, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "embedded-subtitles")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamEmbeddedSubtitlesWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamEmbeddedSubtitlesRequest, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "embedded-subtitles")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamGeneratedSubtitles(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamGeneratedSubtitlesRequest, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "generated-subtitles")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamGeneratedSubtitlesWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamGeneratedSubtitlesRequest, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "generated-subtitles")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
func (a *NetHTTPLiveStreamsAPI) CreateLiveStreamSimulcastTarget(ctx context.Context, lIVESTREAMID string, body *CreateSimulcastTargetRequest, opts RequestOptions) (result *SimulcastTargetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "simulcast-targets")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*SimulcastTargetResponse](client, req, opts)
}

// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
func (a *NetHTTPLiveStreamsAPI) CreateLiveStreamSimulcastTargetWithResponse(ctx context.Context, lIVESTREAMID string, body *CreateSimulcastTargetRequest, opts RequestOptions) (result *SimulcastTargetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "simulcast-targets")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*SimulcastTargetResponse](client, req, opts)
}

// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
func (a *NetHTTPLiveStreamsAPI) GetLiveStreamSimulcastTarget(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (result *SimulcastTargetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "simulcast-targets", url.PathEscape(sIMULCASTTARGETID))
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
	return Execute[*SimulcastTargetResponse](client, req, opts)
}

// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
func (a *NetHTTPLiveStreamsAPI) GetLiveStreamSimulcastTargetWithResponse(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (result *SimulcastTargetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "simulcast-targets", url.PathEscape(sIMULCASTTARGETID))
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
	return ExecuteWithResponse[*SimulcastTargetResponse](client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamSimulcastTarget(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "simulcast-targets", url.PathEscape(sIMULCASTTARGETID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnit(client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamSimulcastTargetWithResponse(ctx context.Context, lIVESTREAMID string, sIMULCASTTARGETID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "simulcast-targets", url.PathEscape(sIMULCASTTARGETID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnitWithResponse(client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamNewAssetSettingsStaticRenditions(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest, opts RequestOptions) (result *LiveStreamResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "new-asset-settings", "static-renditions")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return Execute[*LiveStreamResponse](client, req, opts)
}

// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
func (a *NetHTTPLiveStreamsAPI) UpdateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(ctx context.Context, lIVESTREAMID string, body *UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest, opts RequestOptions) (result *LiveStreamResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "new-asset-settings", "static-renditions")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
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
	return ExecuteWithResponse[*LiveStreamResponse](client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamNewAssetSettingsStaticRenditions(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "new-asset-settings", "static-renditions")
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnit(client, req, opts)
}

// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
func (a *NetHTTPLiveStreamsAPI) DeleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(ctx context.Context, lIVESTREAMID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "live-streams", url.PathEscape(lIVESTREAMID), "new-asset-settings", "static-renditions")
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnitWithResponse(client, req, opts)
}
