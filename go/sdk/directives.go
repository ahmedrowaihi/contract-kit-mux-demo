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

type DirectivesAPI interface {
	// GET /robots/v0/directives
	ListDirectives(ctx context.Context, limit *int, page *int, opts RequestOptions) (*DirectiveListResponse, error)
	// GET /robots/v0/directives
	ListDirectivesWithResponse(ctx context.Context, limit *int, page *int, opts RequestOptions) (*DirectiveListResponse, *http.Response, error)
	// POST /robots/v0/directives
	CreateDirective(ctx context.Context, body *CreateDirectiveRequest, opts RequestOptions) (*DirectiveResponse, error)
	// POST /robots/v0/directives
	CreateDirectiveWithResponse(ctx context.Context, body *CreateDirectiveRequest, opts RequestOptions) (*DirectiveResponse, *http.Response, error)
	// GET /robots/v0/directives/{DIRECTIVE_ID}
	GetDirective(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (*DirectiveResponse, error)
	// GET /robots/v0/directives/{DIRECTIVE_ID}
	GetDirectiveWithResponse(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (*DirectiveResponse, *http.Response, error)
	// DELETE /robots/v0/directives/{DIRECTIVE_ID}
	DeleteDirective(ctx context.Context, dIRECTIVEID string, opts RequestOptions) error
	// DELETE /robots/v0/directives/{DIRECTIVE_ID}
	DeleteDirectiveWithResponse(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (*http.Response, error)
	// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
	ListDirectiveRuns(ctx context.Context, dIRECTIVEID string, limit *int, page *int, opts RequestOptions) (*DirectiveRunListResponse, error)
	// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
	ListDirectiveRunsWithResponse(ctx context.Context, dIRECTIVEID string, limit *int, page *int, opts RequestOptions) (*DirectiveRunListResponse, *http.Response, error)
	// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
	RunDirective(ctx context.Context, dIRECTIVEID string, body *RunDirectiveRequest, opts RequestOptions) (*DirectiveRunResponse, error)
	// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
	RunDirectiveWithResponse(ctx context.Context, dIRECTIVEID string, body *RunDirectiveRequest, opts RequestOptions) (*DirectiveRunResponse, *http.Response, error)
	// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
	GetDirectiveRun(ctx context.Context, dIRECTIVEID string, rUNID string, opts RequestOptions) (*DirectiveRunDetailResponse, error)
	// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
	GetDirectiveRunWithResponse(ctx context.Context, dIRECTIVEID string, rUNID string, opts RequestOptions) (*DirectiveRunDetailResponse, *http.Response, error)
}

type NetHTTPDirectivesAPI struct {
	client *APIClient
}

func NewNetHTTPDirectivesAPI(client *APIClient) *NetHTTPDirectivesAPI {
	return &NetHTTPDirectivesAPI{client: client}
}

// GET /robots/v0/directives
func (a *NetHTTPDirectivesAPI) ListDirectives(ctx context.Context, limit *int, page *int, opts RequestOptions) (result *DirectiveListResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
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
	return Execute[*DirectiveListResponse](client, req, opts)
}

// GET /robots/v0/directives
func (a *NetHTTPDirectivesAPI) ListDirectivesWithResponse(ctx context.Context, limit *int, page *int, opts RequestOptions) (result *DirectiveListResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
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
	return ExecuteWithResponse[*DirectiveListResponse](client, req, opts)
}

// POST /robots/v0/directives
func (a *NetHTTPDirectivesAPI) CreateDirective(ctx context.Context, body *CreateDirectiveRequest, opts RequestOptions) (result *DirectiveResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives")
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
	return Execute[*DirectiveResponse](client, req, opts)
}

// POST /robots/v0/directives
func (a *NetHTTPDirectivesAPI) CreateDirectiveWithResponse(ctx context.Context, body *CreateDirectiveRequest, opts RequestOptions) (result *DirectiveResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives")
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
	return ExecuteWithResponse[*DirectiveResponse](client, req, opts)
}

// GET /robots/v0/directives/{DIRECTIVE_ID}
func (a *NetHTTPDirectivesAPI) GetDirective(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (result *DirectiveResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID))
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
	return Execute[*DirectiveResponse](client, req, opts)
}

// GET /robots/v0/directives/{DIRECTIVE_ID}
func (a *NetHTTPDirectivesAPI) GetDirectiveWithResponse(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (result *DirectiveResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID))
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
	return ExecuteWithResponse[*DirectiveResponse](client, req, opts)
}

// DELETE /robots/v0/directives/{DIRECTIVE_ID}
func (a *NetHTTPDirectivesAPI) DeleteDirective(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID))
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

// DELETE /robots/v0/directives/{DIRECTIVE_ID}
func (a *NetHTTPDirectivesAPI) DeleteDirectiveWithResponse(ctx context.Context, dIRECTIVEID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID))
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

// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
func (a *NetHTTPDirectivesAPI) ListDirectiveRuns(ctx context.Context, dIRECTIVEID string, limit *int, page *int, opts RequestOptions) (result *DirectiveRunListResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID), "runs")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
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
	return Execute[*DirectiveRunListResponse](client, req, opts)
}

// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
func (a *NetHTTPDirectivesAPI) ListDirectiveRunsWithResponse(ctx context.Context, dIRECTIVEID string, limit *int, page *int, opts RequestOptions) (result *DirectiveRunListResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID), "runs")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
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
	return ExecuteWithResponse[*DirectiveRunListResponse](client, req, opts)
}

// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
func (a *NetHTTPDirectivesAPI) RunDirective(ctx context.Context, dIRECTIVEID string, body *RunDirectiveRequest, opts RequestOptions) (result *DirectiveRunResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID), "runs")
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
	return Execute[*DirectiveRunResponse](client, req, opts)
}

// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
func (a *NetHTTPDirectivesAPI) RunDirectiveWithResponse(ctx context.Context, dIRECTIVEID string, body *RunDirectiveRequest, opts RequestOptions) (result *DirectiveRunResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID), "runs")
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
	return ExecuteWithResponse[*DirectiveRunResponse](client, req, opts)
}

// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
func (a *NetHTTPDirectivesAPI) GetDirectiveRun(ctx context.Context, dIRECTIVEID string, rUNID string, opts RequestOptions) (result *DirectiveRunDetailResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID), "runs", url.PathEscape(rUNID))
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
	return Execute[*DirectiveRunDetailResponse](client, req, opts)
}

// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
func (a *NetHTTPDirectivesAPI) GetDirectiveRunWithResponse(ctx context.Context, dIRECTIVEID string, rUNID string, opts RequestOptions) (result *DirectiveRunDetailResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "directives", url.PathEscape(dIRECTIVEID), "runs", url.PathEscape(rUNID))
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
	return ExecuteWithResponse[*DirectiveRunDetailResponse](client, req, opts)
}
