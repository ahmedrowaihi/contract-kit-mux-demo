package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type StreamingAPI interface {
	// GET /{PLAYBACK_ID}.m3u8
	GetHlsManifest(ctx context.Context, pLAYBACKID string, tOKEN *string, redundantStreams *bool, rokuTrickPlay *bool, defaultSubtitlesLang *string, maxResolution *GetHlsManifestParamMaxResolution, minResolution *GetHlsManifestParamMinResolution, renditionOrder *GetHlsManifestParamRenditionOrder, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, excludePdt *bool, opts RequestOptions) (string, error)
	// GET /{PLAYBACK_ID}.m3u8
	GetHlsManifestWithResponse(ctx context.Context, pLAYBACKID string, tOKEN *string, redundantStreams *bool, rokuTrickPlay *bool, defaultSubtitlesLang *string, maxResolution *GetHlsManifestParamMaxResolution, minResolution *GetHlsManifestParamMinResolution, renditionOrder *GetHlsManifestParamRenditionOrder, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, excludePdt *bool, opts RequestOptions) (string, *http.Response, error)
	// GET /{PLAYBACK_ID}/{FILENAME}
	GetStaticRendition(ctx context.Context, pLAYBACKID string, fILENAME GetStaticRenditionParamFILENAME, tOKEN *string, opts RequestOptions) ([]byte, error)
	// GET /{PLAYBACK_ID}/{FILENAME}
	GetStaticRenditionWithResponse(ctx context.Context, pLAYBACKID string, fILENAME GetStaticRenditionParamFILENAME, tOKEN *string, opts RequestOptions) ([]byte, *http.Response, error)
}

type NetHTTPStreamingAPI struct {
	client *APIClient
}

func NewNetHTTPStreamingAPI(client *APIClient) *NetHTTPStreamingAPI {
	return &NetHTTPStreamingAPI{client: client}
}

// GET /{PLAYBACK_ID}.m3u8
func (a *NetHTTPStreamingAPI) GetHlsManifest(ctx context.Context, pLAYBACKID string, tOKEN *string, redundantStreams *bool, rokuTrickPlay *bool, defaultSubtitlesLang *string, maxResolution *GetHlsManifestParamMaxResolution, minResolution *GetHlsManifestParamMinResolution, renditionOrder *GetHlsManifestParamRenditionOrder, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, excludePdt *bool, opts RequestOptions) (result string, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(fmt.Sprintf("%v.m3u8", pLAYBACKID)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "redundant_streams", redundantStreams)
	URLEncoding.AddScalar(q, "roku_trick_play", rokuTrickPlay)
	URLEncoding.AddScalar(q, "default_subtitles_lang", defaultSubtitlesLang)
	URLEncoding.AddScalar(q, "max_resolution", maxResolution)
	URLEncoding.AddScalar(q, "min_resolution", minResolution)
	URLEncoding.AddScalar(q, "rendition_order", renditionOrder)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	URLEncoding.AddScalar(q, "exclude_pdt", excludePdt)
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

// GET /{PLAYBACK_ID}.m3u8
func (a *NetHTTPStreamingAPI) GetHlsManifestWithResponse(ctx context.Context, pLAYBACKID string, tOKEN *string, redundantStreams *bool, rokuTrickPlay *bool, defaultSubtitlesLang *string, maxResolution *GetHlsManifestParamMaxResolution, minResolution *GetHlsManifestParamMinResolution, renditionOrder *GetHlsManifestParamRenditionOrder, programStartTime *int, programEndTime *int, assetStartTime *float32, assetEndTime *float32, excludePdt *bool, opts RequestOptions) (result string, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(fmt.Sprintf("%v.m3u8", pLAYBACKID)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "redundant_streams", redundantStreams)
	URLEncoding.AddScalar(q, "roku_trick_play", rokuTrickPlay)
	URLEncoding.AddScalar(q, "default_subtitles_lang", defaultSubtitlesLang)
	URLEncoding.AddScalar(q, "max_resolution", maxResolution)
	URLEncoding.AddScalar(q, "min_resolution", minResolution)
	URLEncoding.AddScalar(q, "rendition_order", renditionOrder)
	URLEncoding.AddScalar(q, "program_start_time", programStartTime)
	URLEncoding.AddScalar(q, "program_end_time", programEndTime)
	URLEncoding.AddScalar(q, "asset_start_time", assetStartTime)
	URLEncoding.AddScalar(q, "asset_end_time", assetEndTime)
	URLEncoding.AddScalar(q, "exclude_pdt", excludePdt)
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

// GET /{PLAYBACK_ID}/{FILENAME}
func (a *NetHTTPStreamingAPI) GetStaticRendition(ctx context.Context, pLAYBACKID string, fILENAME GetStaticRenditionParamFILENAME, tOKEN *string, opts RequestOptions) (result []byte, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprint(fILENAME)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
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

// GET /{PLAYBACK_ID}/{FILENAME}
func (a *NetHTTPStreamingAPI) GetStaticRenditionWithResponse(ctx context.Context, pLAYBACKID string, fILENAME GetStaticRenditionParamFILENAME, tOKEN *string, opts RequestOptions) (result []byte, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprint(fILENAME)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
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
