package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type StoryboardsAPI interface {
	// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
	GetImageStoryboard(ctx context.Context, pLAYBACKID string, eXTENSION GetImageStoryboardParamEXTENSION, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) ([]byte, error)
	// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
	GetImageStoryboardWithResponse(ctx context.Context, pLAYBACKID string, eXTENSION GetImageStoryboardParamEXTENSION, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) ([]byte, *http.Response, error)
	// GET /{PLAYBACK_ID}/storyboard.vtt
	GetVttStoryboard(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) (string, error)
	// GET /{PLAYBACK_ID}/storyboard.vtt
	GetVttStoryboardWithResponse(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) (string, *http.Response, error)
	// GET /{PLAYBACK_ID}/storyboard.json
	GetJsonStoryboard(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, format *GetJsonStoryboardParamFormat, opts RequestOptions) (string, error)
	// GET /{PLAYBACK_ID}/storyboard.json
	GetJsonStoryboardWithResponse(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, format *GetJsonStoryboardParamFormat, opts RequestOptions) (string, *http.Response, error)
}

type NetHTTPStoryboardsAPI struct {
	client *APIClient
}

func NewNetHTTPStoryboardsAPI(client *APIClient) *NetHTTPStoryboardsAPI {
	return &NetHTTPStoryboardsAPI{client: client}
}

// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
func (a *NetHTTPStoryboardsAPI) GetImageStoryboard(ctx context.Context, pLAYBACKID string, eXTENSION GetImageStoryboardParamEXTENSION, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) (result []byte, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprintf("storyboard.%v", eXTENSION)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[[]byte](client, req, opts)
}

// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
func (a *NetHTTPStoryboardsAPI) GetImageStoryboardWithResponse(ctx context.Context, pLAYBACKID string, eXTENSION GetImageStoryboardParamEXTENSION, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) (result []byte, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprintf("storyboard.%v", eXTENSION)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[[]byte](client, req, opts)
}

// GET /{PLAYBACK_ID}/storyboard.vtt
func (a *NetHTTPStoryboardsAPI) GetVttStoryboard(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) (result string, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "storyboard.vtt")
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[string](client, req, opts)
}

// GET /{PLAYBACK_ID}/storyboard.vtt
func (a *NetHTTPStoryboardsAPI) GetVttStoryboardWithResponse(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, opts RequestOptions) (result string, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "storyboard.vtt")
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[string](client, req, opts)
}

// GET /{PLAYBACK_ID}/storyboard.json
func (a *NetHTTPStoryboardsAPI) GetJsonStoryboard(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, format *GetJsonStoryboardParamFormat, opts RequestOptions) (result string, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "storyboard.json")
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	URLEncoding.AddScalar(q, "format", format)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[string](client, req, opts)
}

// GET /{PLAYBACK_ID}/storyboard.json
func (a *NetHTTPStoryboardsAPI) GetJsonStoryboardWithResponse(ctx context.Context, pLAYBACKID string, tOKEN *string, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, format *GetJsonStoryboardParamFormat, opts RequestOptions) (result string, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "storyboard.json")
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	URLEncoding.AddScalar(q, "format", format)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[string](client, req, opts)
}
