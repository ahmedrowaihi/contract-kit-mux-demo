package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type PlaybackIDAPI interface {
	// GET /video/v1/playback-ids/{PLAYBACK_ID}
	GetAssetOrLivestreamId(ctx context.Context, pLAYBACKID string, opts RequestOptions) (*GetAssetOrLiveStreamIdResponse, error)
	// GET /video/v1/playback-ids/{PLAYBACK_ID}
	GetAssetOrLivestreamIdWithResponse(ctx context.Context, pLAYBACKID string, opts RequestOptions) (*GetAssetOrLiveStreamIdResponse, *http.Response, error)
}

type NetHTTPPlaybackIDAPI struct {
	client *APIClient
}

func NewNetHTTPPlaybackIDAPI(client *APIClient) *NetHTTPPlaybackIDAPI {
	return &NetHTTPPlaybackIDAPI{client: client}
}

// GET /video/v1/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPPlaybackIDAPI) GetAssetOrLivestreamId(ctx context.Context, pLAYBACKID string, opts RequestOptions) (result *GetAssetOrLiveStreamIdResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-ids", url.PathEscape(pLAYBACKID))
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
	return Execute[*GetAssetOrLiveStreamIdResponse](client, req, opts)
}

// GET /video/v1/playback-ids/{PLAYBACK_ID}
func (a *NetHTTPPlaybackIDAPI) GetAssetOrLivestreamIdWithResponse(ctx context.Context, pLAYBACKID string, opts RequestOptions) (result *GetAssetOrLiveStreamIdResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-ids", url.PathEscape(pLAYBACKID))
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
	return ExecuteWithResponse[*GetAssetOrLiveStreamIdResponse](client, req, opts)
}
