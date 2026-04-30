package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type URLSigningKeysAPI interface {
	// GET /video/v1/signing-keys
	ListUrlSigningKeys(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListSigningKeysResponse, error)
	// GET /video/v1/signing-keys
	ListUrlSigningKeysWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListSigningKeysResponse, *http.Response, error)
	// POST /video/v1/signing-keys
	CreateUrlSigningKey(ctx context.Context, opts RequestOptions) (*SigningKeyCreateResponse, error)
	// POST /video/v1/signing-keys
	CreateUrlSigningKeyWithResponse(ctx context.Context, opts RequestOptions) (*SigningKeyCreateResponse, *http.Response, error)
	// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
	GetUrlSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (*SigningKeyResponse, error)
	// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
	GetUrlSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (*SigningKeyResponse, *http.Response, error)
	// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
	DeleteUrlSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) error
	// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
	DeleteUrlSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (*http.Response, error)
}

type NetHTTPURLSigningKeysAPI struct {
	client *APIClient
}

func NewNetHTTPURLSigningKeysAPI(client *APIClient) *NetHTTPURLSigningKeysAPI {
	return &NetHTTPURLSigningKeysAPI{client: client}
}

// GET /video/v1/signing-keys
func (a *NetHTTPURLSigningKeysAPI) ListUrlSigningKeys(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListSigningKeysResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys")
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
	return Execute[*ListSigningKeysResponse](client, req, opts)
}

// GET /video/v1/signing-keys
func (a *NetHTTPURLSigningKeysAPI) ListUrlSigningKeysWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListSigningKeysResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys")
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
	return ExecuteWithResponse[*ListSigningKeysResponse](client, req, opts)
}

// POST /video/v1/signing-keys
func (a *NetHTTPURLSigningKeysAPI) CreateUrlSigningKey(ctx context.Context, opts RequestOptions) (result *SigningKeyCreateResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys")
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
	return Execute[*SigningKeyCreateResponse](client, req, opts)
}

// POST /video/v1/signing-keys
func (a *NetHTTPURLSigningKeysAPI) CreateUrlSigningKeyWithResponse(ctx context.Context, opts RequestOptions) (result *SigningKeyCreateResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys")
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
	return ExecuteWithResponse[*SigningKeyCreateResponse](client, req, opts)
}

// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPURLSigningKeysAPI) GetUrlSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (result *SigningKeyResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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
	return Execute[*SigningKeyResponse](client, req, opts)
}

// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPURLSigningKeysAPI) GetUrlSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (result *SigningKeyResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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
	return ExecuteWithResponse[*SigningKeyResponse](client, req, opts)
}

// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPURLSigningKeysAPI) DeleteUrlSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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

// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPURLSigningKeysAPI) DeleteUrlSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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
