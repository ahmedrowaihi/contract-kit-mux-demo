package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type SigningKeysAPI interface {
	// GET /system/v1/signing-keys
	ListSigningKeys(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListSigningKeysResponse, error)
	// GET /system/v1/signing-keys
	ListSigningKeysWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListSigningKeysResponse, *http.Response, error)
	// POST /system/v1/signing-keys
	CreateSigningKey(ctx context.Context, opts RequestOptions) (*SigningKeyResponse, error)
	// POST /system/v1/signing-keys
	CreateSigningKeyWithResponse(ctx context.Context, opts RequestOptions) (*SigningKeyResponse, *http.Response, error)
	// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
	GetSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (*SigningKeyResponse, error)
	// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
	GetSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (*SigningKeyResponse, *http.Response, error)
	// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
	DeleteSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) error
	// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
	DeleteSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (*http.Response, error)
}

type NetHTTPSigningKeysAPI struct {
	client *APIClient
}

func NewNetHTTPSigningKeysAPI(client *APIClient) *NetHTTPSigningKeysAPI {
	return &NetHTTPSigningKeysAPI{client: client}
}

// GET /system/v1/signing-keys
func (a *NetHTTPSigningKeysAPI) ListSigningKeys(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListSigningKeysResponse, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys")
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

// GET /system/v1/signing-keys
func (a *NetHTTPSigningKeysAPI) ListSigningKeysWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListSigningKeysResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys")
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

// POST /system/v1/signing-keys
func (a *NetHTTPSigningKeysAPI) CreateSigningKey(ctx context.Context, opts RequestOptions) (result *SigningKeyResponse, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys")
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
	return Execute[*SigningKeyResponse](client, req, opts)
}

// POST /system/v1/signing-keys
func (a *NetHTTPSigningKeysAPI) CreateSigningKeyWithResponse(ctx context.Context, opts RequestOptions) (result *SigningKeyResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys")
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
	return ExecuteWithResponse[*SigningKeyResponse](client, req, opts)
}

// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPSigningKeysAPI) GetSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (result *SigningKeyResponse, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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

// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPSigningKeysAPI) GetSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (result *SigningKeyResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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

// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPSigningKeysAPI) DeleteSigningKey(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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

// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
func (a *NetHTTPSigningKeysAPI) DeleteSigningKeyWithResponse(ctx context.Context, sIGNINGKEYID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "signing-keys", url.PathEscape(sIGNINGKEYID))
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
