package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type CaptionsAndTranscriptsAPI interface {
	// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
	GetVttTextTrack(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (string, error)
	// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
	GetVttTextTrackWithResponse(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (string, *http.Response, error)
	// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
	GetTranscript(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (string, error)
	// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
	GetTranscriptWithResponse(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (string, *http.Response, error)
}

type NetHTTPCaptionsAndTranscriptsAPI struct {
	client *APIClient
}

func NewNetHTTPCaptionsAndTranscriptsAPI(client *APIClient) *NetHTTPCaptionsAndTranscriptsAPI {
	return &NetHTTPCaptionsAndTranscriptsAPI{client: client}
}

// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
func (a *NetHTTPCaptionsAndTranscriptsAPI) GetVttTextTrack(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (result string, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "text", url.PathEscape(fmt.Sprintf("%v.vtt", tRACKID)))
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
	return Execute[string](client, req, opts)
}

// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
func (a *NetHTTPCaptionsAndTranscriptsAPI) GetVttTextTrackWithResponse(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (result string, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "text", url.PathEscape(fmt.Sprintf("%v.vtt", tRACKID)))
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
	return ExecuteWithResponse[string](client, req, opts)
}

// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
func (a *NetHTTPCaptionsAndTranscriptsAPI) GetTranscript(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (result string, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "text", url.PathEscape(fmt.Sprintf("%v.txt", tRACKID)))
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
	return Execute[string](client, req, opts)
}

// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
func (a *NetHTTPCaptionsAndTranscriptsAPI) GetTranscriptWithResponse(ctx context.Context, pLAYBACKID string, tRACKID string, tOKEN *string, opts RequestOptions) (result string, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), "text", url.PathEscape(fmt.Sprintf("%v.txt", tRACKID)))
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
	return ExecuteWithResponse[string](client, req, opts)
}
