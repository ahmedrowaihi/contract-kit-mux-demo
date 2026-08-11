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

type AssetsAPI interface {
	// GET /video/v1/assets
	ListAssets(ctx context.Context, limit *int32, page *int32, cursor *string, liveStreamId *string, uploadId *string, opts RequestOptions) (*ListAssetsResponse, error)
	// GET /video/v1/assets
	ListAssetsWithResponse(ctx context.Context, limit *int32, page *int32, cursor *string, liveStreamId *string, uploadId *string, opts RequestOptions) (*ListAssetsResponse, *http.Response, error)
	// POST /video/v1/assets
	CreateAsset(ctx context.Context, body *CreateAssetRequest, opts RequestOptions) (*AssetResponse, error)
	// POST /video/v1/assets
	CreateAssetWithResponse(ctx context.Context, body *CreateAssetRequest, opts RequestOptions) (*AssetResponse, *http.Response, error)
	// GET /video/v1/assets/{ASSET_ID}
	GetAsset(ctx context.Context, aSSETID string, opts RequestOptions) (*AssetResponse, error)
	// GET /video/v1/assets/{ASSET_ID}
	GetAssetWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (*AssetResponse, *http.Response, error)
	// DELETE /video/v1/assets/{ASSET_ID}
	DeleteAsset(ctx context.Context, aSSETID string, opts RequestOptions) error
	// DELETE /video/v1/assets/{ASSET_ID}
	DeleteAssetWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (*http.Response, error)
	// PATCH /video/v1/assets/{ASSET_ID}
	UpdateAsset(ctx context.Context, aSSETID string, body *UpdateAssetRequest, opts RequestOptions) (*AssetResponse, error)
	// PATCH /video/v1/assets/{ASSET_ID}
	UpdateAssetWithResponse(ctx context.Context, aSSETID string, body *UpdateAssetRequest, opts RequestOptions) (*AssetResponse, *http.Response, error)
	// GET /video/v1/assets/{ASSET_ID}/input-info
	GetAssetInputInfo(ctx context.Context, aSSETID string, opts RequestOptions) (*GetAssetInputInfoResponse, error)
	// GET /video/v1/assets/{ASSET_ID}/input-info
	GetAssetInputInfoWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (*GetAssetInputInfoResponse, *http.Response, error)
	// POST /video/v1/assets/{ASSET_ID}/playback-ids
	CreateAssetPlaybackId(ctx context.Context, aSSETID string, body *CreatePlaybackIDRequest, opts RequestOptions) (*CreatePlaybackIDResponse, error)
	// POST /video/v1/assets/{ASSET_ID}/playback-ids
	CreateAssetPlaybackIdWithResponse(ctx context.Context, aSSETID string, body *CreatePlaybackIDRequest, opts RequestOptions) (*CreatePlaybackIDResponse, *http.Response, error)
	// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
	GetAssetPlaybackId(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (*GetAssetPlaybackIDResponse, error)
	// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
	GetAssetPlaybackIdWithResponse(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (*GetAssetPlaybackIDResponse, *http.Response, error)
	// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
	DeleteAssetPlaybackId(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) error
	// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
	DeleteAssetPlaybackIdWithResponse(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (*http.Response, error)
	// PUT /video/v1/assets/{ASSET_ID}/mp4-support
	UpdateAssetMp4Support(ctx context.Context, aSSETID string, body *UpdateAssetMP4SupportRequest, opts RequestOptions) (*AssetResponse, error)
	// PUT /video/v1/assets/{ASSET_ID}/mp4-support
	UpdateAssetMp4SupportWithResponse(ctx context.Context, aSSETID string, body *UpdateAssetMP4SupportRequest, opts RequestOptions) (*AssetResponse, *http.Response, error)
	// PUT /video/v1/assets/{ASSET_ID}/master-access
	UpdateAssetMasterAccess(ctx context.Context, aSSETID string, body *UpdateAssetMasterAccessRequest, opts RequestOptions) (*AssetResponse, error)
	// PUT /video/v1/assets/{ASSET_ID}/master-access
	UpdateAssetMasterAccessWithResponse(ctx context.Context, aSSETID string, body *UpdateAssetMasterAccessRequest, opts RequestOptions) (*AssetResponse, *http.Response, error)
	// POST /video/v1/assets/{ASSET_ID}/static-renditions
	CreateAssetStaticRendition(ctx context.Context, aSSETID string, body *CreateStaticRenditionRequest, opts RequestOptions) (*CreateStaticRenditionResponse, error)
	// POST /video/v1/assets/{ASSET_ID}/static-renditions
	CreateAssetStaticRenditionWithResponse(ctx context.Context, aSSETID string, body *CreateStaticRenditionRequest, opts RequestOptions) (*CreateStaticRenditionResponse, *http.Response, error)
	// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
	DeleteAssetStaticRendition(ctx context.Context, aSSETID string, sTATICRENDITIONID string, opts RequestOptions) error
	// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
	DeleteAssetStaticRenditionWithResponse(ctx context.Context, aSSETID string, sTATICRENDITIONID string, opts RequestOptions) (*http.Response, error)
	// POST /video/v1/assets/{ASSET_ID}/tracks
	CreateAssetTrack(ctx context.Context, aSSETID string, body *CreateTrackRequest, opts RequestOptions) (*CreateTrackResponse, error)
	// POST /video/v1/assets/{ASSET_ID}/tracks
	CreateAssetTrackWithResponse(ctx context.Context, aSSETID string, body *CreateTrackRequest, opts RequestOptions) (*CreateTrackResponse, *http.Response, error)
	// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
	DeleteAssetTrack(ctx context.Context, aSSETID string, tRACKID string, opts RequestOptions) error
	// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
	DeleteAssetTrackWithResponse(ctx context.Context, aSSETID string, tRACKID string, opts RequestOptions) (*http.Response, error)
	// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
	UpdateAssetTrack(ctx context.Context, aSSETID string, tRACKID string, body *UpdateAssetTrackRequest, opts RequestOptions) (*UpdateAssetTrackResponse, error)
	// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
	UpdateAssetTrackWithResponse(ctx context.Context, aSSETID string, tRACKID string, body *UpdateAssetTrackRequest, opts RequestOptions) (*UpdateAssetTrackResponse, *http.Response, error)
	// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
	GenerateAssetTrackSubtitles(ctx context.Context, aSSETID string, tRACKID string, body *GenerateTrackSubtitlesRequest, opts RequestOptions) (*GenerateTrackSubtitlesResponse, error)
	// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
	GenerateAssetTrackSubtitlesWithResponse(ctx context.Context, aSSETID string, tRACKID string, body *GenerateTrackSubtitlesRequest, opts RequestOptions) (*GenerateTrackSubtitlesResponse, *http.Response, error)
	// GET /video/v1/assets/{ASSET_ID}/shots
	GetAssetShots(ctx context.Context, aSSETID string, opts RequestOptions) (*GetAssetShotsResponse, error)
	// GET /video/v1/assets/{ASSET_ID}/shots
	GetAssetShotsWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (*GetAssetShotsResponse, *http.Response, error)
	// POST /video/v1/assets/{ASSET_ID}/shots
	GenerateAssetShots(ctx context.Context, aSSETID string, body *GenerateAssetShotsRequest, opts RequestOptions) (*GenerateAssetShotsResponse, error)
	// POST /video/v1/assets/{ASSET_ID}/shots
	GenerateAssetShotsWithResponse(ctx context.Context, aSSETID string, body *GenerateAssetShotsRequest, opts RequestOptions) (*GenerateAssetShotsResponse, *http.Response, error)
	// DELETE /video/v1/assets/{ASSET_ID}/shots
	DeleteAssetShots(ctx context.Context, aSSETID string, opts RequestOptions) error
	// DELETE /video/v1/assets/{ASSET_ID}/shots
	DeleteAssetShotsWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (*http.Response, error)
}

type NetHTTPAssetsAPI struct {
	client *APIClient
}

func NewNetHTTPAssetsAPI(client *APIClient) *NetHTTPAssetsAPI {
	return &NetHTTPAssetsAPI{client: client}
}

// GET /video/v1/assets
func (a *NetHTTPAssetsAPI) ListAssets(ctx context.Context, limit *int32, page *int32, cursor *string, liveStreamId *string, uploadId *string, opts RequestOptions) (result *ListAssetsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "cursor", cursor)
	URLEncoding.AddScalar(q, "live_stream_id", liveStreamId)
	URLEncoding.AddScalar(q, "upload_id", uploadId)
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
	return Execute[*ListAssetsResponse](client, req, opts)
}

// GET /video/v1/assets
func (a *NetHTTPAssetsAPI) ListAssetsWithResponse(ctx context.Context, limit *int32, page *int32, cursor *string, liveStreamId *string, uploadId *string, opts RequestOptions) (result *ListAssetsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "cursor", cursor)
	URLEncoding.AddScalar(q, "live_stream_id", liveStreamId)
	URLEncoding.AddScalar(q, "upload_id", uploadId)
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
	return ExecuteWithResponse[*ListAssetsResponse](client, req, opts)
}

// POST /video/v1/assets
func (a *NetHTTPAssetsAPI) CreateAsset(ctx context.Context, body *CreateAssetRequest, opts RequestOptions) (result *AssetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets")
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
	return Execute[*AssetResponse](client, req, opts)
}

// POST /video/v1/assets
func (a *NetHTTPAssetsAPI) CreateAssetWithResponse(ctx context.Context, body *CreateAssetRequest, opts RequestOptions) (result *AssetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets")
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
	return ExecuteWithResponse[*AssetResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}
func (a *NetHTTPAssetsAPI) GetAsset(ctx context.Context, aSSETID string, opts RequestOptions) (result *AssetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID))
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
	return Execute[*AssetResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}
func (a *NetHTTPAssetsAPI) GetAssetWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (result *AssetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID))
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
	return ExecuteWithResponse[*AssetResponse](client, req, opts)
}

// DELETE /video/v1/assets/{ASSET_ID}
func (a *NetHTTPAssetsAPI) DeleteAsset(ctx context.Context, aSSETID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID))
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

// DELETE /video/v1/assets/{ASSET_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID))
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

// PATCH /video/v1/assets/{ASSET_ID}
func (a *NetHTTPAssetsAPI) UpdateAsset(ctx context.Context, aSSETID string, body *UpdateAssetRequest, opts RequestOptions) (result *AssetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID))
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
	return Execute[*AssetResponse](client, req, opts)
}

// PATCH /video/v1/assets/{ASSET_ID}
func (a *NetHTTPAssetsAPI) UpdateAssetWithResponse(ctx context.Context, aSSETID string, body *UpdateAssetRequest, opts RequestOptions) (result *AssetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID))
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
	return ExecuteWithResponse[*AssetResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}/input-info
func (a *NetHTTPAssetsAPI) GetAssetInputInfo(ctx context.Context, aSSETID string, opts RequestOptions) (result *GetAssetInputInfoResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "input-info")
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
	return Execute[*GetAssetInputInfoResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}/input-info
func (a *NetHTTPAssetsAPI) GetAssetInputInfoWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (result *GetAssetInputInfoResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "input-info")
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
	return ExecuteWithResponse[*GetAssetInputInfoResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/playback-ids
func (a *NetHTTPAssetsAPI) CreateAssetPlaybackId(ctx context.Context, aSSETID string, body *CreatePlaybackIDRequest, opts RequestOptions) (result *CreatePlaybackIDResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "playback-ids")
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

// POST /video/v1/assets/{ASSET_ID}/playback-ids
func (a *NetHTTPAssetsAPI) CreateAssetPlaybackIdWithResponse(ctx context.Context, aSSETID string, body *CreatePlaybackIDRequest, opts RequestOptions) (result *CreatePlaybackIDResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "playback-ids")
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

// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPAssetsAPI) GetAssetPlaybackId(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (result *GetAssetPlaybackIDResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "playback-ids", url.PathEscape(pLAYBACKID))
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
	return Execute[*GetAssetPlaybackIDResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPAssetsAPI) GetAssetPlaybackIdWithResponse(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (result *GetAssetPlaybackIDResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "playback-ids", url.PathEscape(pLAYBACKID))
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
	return ExecuteWithResponse[*GetAssetPlaybackIDResponse](client, req, opts)
}

// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetPlaybackId(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "playback-ids", url.PathEscape(pLAYBACKID))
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

// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetPlaybackIdWithResponse(ctx context.Context, aSSETID string, pLAYBACKID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "playback-ids", url.PathEscape(pLAYBACKID))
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

// PUT /video/v1/assets/{ASSET_ID}/mp4-support
func (a *NetHTTPAssetsAPI) UpdateAssetMp4Support(ctx context.Context, aSSETID string, body *UpdateAssetMP4SupportRequest, opts RequestOptions) (result *AssetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "mp4-support")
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
	return Execute[*AssetResponse](client, req, opts)
}

// PUT /video/v1/assets/{ASSET_ID}/mp4-support
func (a *NetHTTPAssetsAPI) UpdateAssetMp4SupportWithResponse(ctx context.Context, aSSETID string, body *UpdateAssetMP4SupportRequest, opts RequestOptions) (result *AssetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "mp4-support")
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
	return ExecuteWithResponse[*AssetResponse](client, req, opts)
}

// PUT /video/v1/assets/{ASSET_ID}/master-access
func (a *NetHTTPAssetsAPI) UpdateAssetMasterAccess(ctx context.Context, aSSETID string, body *UpdateAssetMasterAccessRequest, opts RequestOptions) (result *AssetResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "master-access")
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
	return Execute[*AssetResponse](client, req, opts)
}

// PUT /video/v1/assets/{ASSET_ID}/master-access
func (a *NetHTTPAssetsAPI) UpdateAssetMasterAccessWithResponse(ctx context.Context, aSSETID string, body *UpdateAssetMasterAccessRequest, opts RequestOptions) (result *AssetResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "master-access")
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
	return ExecuteWithResponse[*AssetResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/static-renditions
func (a *NetHTTPAssetsAPI) CreateAssetStaticRendition(ctx context.Context, aSSETID string, body *CreateStaticRenditionRequest, opts RequestOptions) (result *CreateStaticRenditionResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "static-renditions")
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
	return Execute[*CreateStaticRenditionResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/static-renditions
func (a *NetHTTPAssetsAPI) CreateAssetStaticRenditionWithResponse(ctx context.Context, aSSETID string, body *CreateStaticRenditionRequest, opts RequestOptions) (result *CreateStaticRenditionResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "static-renditions")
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
	return ExecuteWithResponse[*CreateStaticRenditionResponse](client, req, opts)
}

// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetStaticRendition(ctx context.Context, aSSETID string, sTATICRENDITIONID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "static-renditions", url.PathEscape(sTATICRENDITIONID))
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

// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetStaticRenditionWithResponse(ctx context.Context, aSSETID string, sTATICRENDITIONID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "static-renditions", url.PathEscape(sTATICRENDITIONID))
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

// POST /video/v1/assets/{ASSET_ID}/tracks
func (a *NetHTTPAssetsAPI) CreateAssetTrack(ctx context.Context, aSSETID string, body *CreateTrackRequest, opts RequestOptions) (result *CreateTrackResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks")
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
	return Execute[*CreateTrackResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/tracks
func (a *NetHTTPAssetsAPI) CreateAssetTrackWithResponse(ctx context.Context, aSSETID string, body *CreateTrackRequest, opts RequestOptions) (result *CreateTrackResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks")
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
	return ExecuteWithResponse[*CreateTrackResponse](client, req, opts)
}

// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetTrack(ctx context.Context, aSSETID string, tRACKID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks", url.PathEscape(tRACKID))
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

// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
func (a *NetHTTPAssetsAPI) DeleteAssetTrackWithResponse(ctx context.Context, aSSETID string, tRACKID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks", url.PathEscape(tRACKID))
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

// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
func (a *NetHTTPAssetsAPI) UpdateAssetTrack(ctx context.Context, aSSETID string, tRACKID string, body *UpdateAssetTrackRequest, opts RequestOptions) (result *UpdateAssetTrackResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks", url.PathEscape(tRACKID))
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
	return Execute[*UpdateAssetTrackResponse](client, req, opts)
}

// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
func (a *NetHTTPAssetsAPI) UpdateAssetTrackWithResponse(ctx context.Context, aSSETID string, tRACKID string, body *UpdateAssetTrackRequest, opts RequestOptions) (result *UpdateAssetTrackResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks", url.PathEscape(tRACKID))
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
	return ExecuteWithResponse[*UpdateAssetTrackResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
func (a *NetHTTPAssetsAPI) GenerateAssetTrackSubtitles(ctx context.Context, aSSETID string, tRACKID string, body *GenerateTrackSubtitlesRequest, opts RequestOptions) (result *GenerateTrackSubtitlesResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks", url.PathEscape(tRACKID), "generate-subtitles")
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
	return Execute[*GenerateTrackSubtitlesResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
func (a *NetHTTPAssetsAPI) GenerateAssetTrackSubtitlesWithResponse(ctx context.Context, aSSETID string, tRACKID string, body *GenerateTrackSubtitlesRequest, opts RequestOptions) (result *GenerateTrackSubtitlesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "tracks", url.PathEscape(tRACKID), "generate-subtitles")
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
	return ExecuteWithResponse[*GenerateTrackSubtitlesResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}/shots
func (a *NetHTTPAssetsAPI) GetAssetShots(ctx context.Context, aSSETID string, opts RequestOptions) (result *GetAssetShotsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "shots")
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
	return Execute[*GetAssetShotsResponse](client, req, opts)
}

// GET /video/v1/assets/{ASSET_ID}/shots
func (a *NetHTTPAssetsAPI) GetAssetShotsWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (result *GetAssetShotsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "shots")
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
	return ExecuteWithResponse[*GetAssetShotsResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/shots
func (a *NetHTTPAssetsAPI) GenerateAssetShots(ctx context.Context, aSSETID string, body *GenerateAssetShotsRequest, opts RequestOptions) (result *GenerateAssetShotsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "shots")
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
	return Execute[*GenerateAssetShotsResponse](client, req, opts)
}

// POST /video/v1/assets/{ASSET_ID}/shots
func (a *NetHTTPAssetsAPI) GenerateAssetShotsWithResponse(ctx context.Context, aSSETID string, body *GenerateAssetShotsRequest, opts RequestOptions) (result *GenerateAssetShotsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "shots")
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
	return ExecuteWithResponse[*GenerateAssetShotsResponse](client, req, opts)
}

// DELETE /video/v1/assets/{ASSET_ID}/shots
func (a *NetHTTPAssetsAPI) DeleteAssetShots(ctx context.Context, aSSETID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "shots")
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

// DELETE /video/v1/assets/{ASSET_ID}/shots
func (a *NetHTTPAssetsAPI) DeleteAssetShotsWithResponse(ctx context.Context, aSSETID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "assets", url.PathEscape(aSSETID), "shots")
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
