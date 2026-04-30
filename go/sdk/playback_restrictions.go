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

type PlaybackRestrictionsAPI interface {
	// GET /video/v1/playback-restrictions
	ListPlaybackRestrictions(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (*ListPlaybackRestrictionsResponse, error)
	// GET /video/v1/playback-restrictions
	ListPlaybackRestrictionsWithResponse(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (*ListPlaybackRestrictionsResponse, *http.Response, error)
	// POST /video/v1/playback-restrictions
	CreatePlaybackRestriction(ctx context.Context, body *CreatePlaybackRestrictionRequest, opts RequestOptions) (*PlaybackRestrictionResponse, error)
	// POST /video/v1/playback-restrictions
	CreatePlaybackRestrictionWithResponse(ctx context.Context, body *CreatePlaybackRestrictionRequest, opts RequestOptions) (*PlaybackRestrictionResponse, *http.Response, error)
	// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
	GetPlaybackRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (*PlaybackRestrictionResponse, error)
	// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
	GetPlaybackRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (*PlaybackRestrictionResponse, *http.Response, error)
	// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
	DeletePlaybackRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) error
	// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
	DeletePlaybackRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (*http.Response, error)
	// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
	UpdateReferrerDomainRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateReferrerDomainRestrictionRequest, opts RequestOptions) (*PlaybackRestrictionResponse, error)
	// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
	UpdateReferrerDomainRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateReferrerDomainRestrictionRequest, opts RequestOptions) (*PlaybackRestrictionResponse, *http.Response, error)
	// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
	UpdateUserAgentRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateUserAgentRestrictionRequest, opts RequestOptions) (*PlaybackRestrictionResponse, error)
	// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
	UpdateUserAgentRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateUserAgentRestrictionRequest, opts RequestOptions) (*PlaybackRestrictionResponse, *http.Response, error)
}

type NetHTTPPlaybackRestrictionsAPI struct {
	client *APIClient
}

func NewNetHTTPPlaybackRestrictionsAPI(client *APIClient) *NetHTTPPlaybackRestrictionsAPI {
	return &NetHTTPPlaybackRestrictionsAPI{client: client}
}

// GET /video/v1/playback-restrictions
func (a *NetHTTPPlaybackRestrictionsAPI) ListPlaybackRestrictions(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (result *ListPlaybackRestrictionsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions")
	q := u.Query()
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return Execute[*ListPlaybackRestrictionsResponse](client, req, opts)
}

// GET /video/v1/playback-restrictions
func (a *NetHTTPPlaybackRestrictionsAPI) ListPlaybackRestrictionsWithResponse(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (result *ListPlaybackRestrictionsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions")
	q := u.Query()
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "limit", limit)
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
	return ExecuteWithResponse[*ListPlaybackRestrictionsResponse](client, req, opts)
}

// POST /video/v1/playback-restrictions
func (a *NetHTTPPlaybackRestrictionsAPI) CreatePlaybackRestriction(ctx context.Context, body *CreatePlaybackRestrictionRequest, opts RequestOptions) (result *PlaybackRestrictionResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions")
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
	return Execute[*PlaybackRestrictionResponse](client, req, opts)
}

// POST /video/v1/playback-restrictions
func (a *NetHTTPPlaybackRestrictionsAPI) CreatePlaybackRestrictionWithResponse(ctx context.Context, body *CreatePlaybackRestrictionRequest, opts RequestOptions) (result *PlaybackRestrictionResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions")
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
	return ExecuteWithResponse[*PlaybackRestrictionResponse](client, req, opts)
}

// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
func (a *NetHTTPPlaybackRestrictionsAPI) GetPlaybackRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (result *PlaybackRestrictionResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID))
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
	return Execute[*PlaybackRestrictionResponse](client, req, opts)
}

// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
func (a *NetHTTPPlaybackRestrictionsAPI) GetPlaybackRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (result *PlaybackRestrictionResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID))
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
	return ExecuteWithResponse[*PlaybackRestrictionResponse](client, req, opts)
}

// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
func (a *NetHTTPPlaybackRestrictionsAPI) DeletePlaybackRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID))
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

// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
func (a *NetHTTPPlaybackRestrictionsAPI) DeletePlaybackRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID))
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

// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
func (a *NetHTTPPlaybackRestrictionsAPI) UpdateReferrerDomainRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateReferrerDomainRestrictionRequest, opts RequestOptions) (result *PlaybackRestrictionResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID), "referrer")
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
	return Execute[*PlaybackRestrictionResponse](client, req, opts)
}

// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
func (a *NetHTTPPlaybackRestrictionsAPI) UpdateReferrerDomainRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateReferrerDomainRestrictionRequest, opts RequestOptions) (result *PlaybackRestrictionResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID), "referrer")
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
	return ExecuteWithResponse[*PlaybackRestrictionResponse](client, req, opts)
}

// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
func (a *NetHTTPPlaybackRestrictionsAPI) UpdateUserAgentRestriction(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateUserAgentRestrictionRequest, opts RequestOptions) (result *PlaybackRestrictionResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID), "user_agent")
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
	return Execute[*PlaybackRestrictionResponse](client, req, opts)
}

// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
func (a *NetHTTPPlaybackRestrictionsAPI) UpdateUserAgentRestrictionWithResponse(ctx context.Context, pLAYBACKRESTRICTIONID string, body *UpdateUserAgentRestrictionRequest, opts RequestOptions) (result *PlaybackRestrictionResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "playback-restrictions", url.PathEscape(pLAYBACKRESTRICTIONID), "user_agent")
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
	return ExecuteWithResponse[*PlaybackRestrictionResponse](client, req, opts)
}
