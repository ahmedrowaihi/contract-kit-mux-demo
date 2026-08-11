package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type UsageExportsAPI interface {
	// GET /system/v1/usage/exports
	ListUsageExports(ctx context.Context, limit *int32, page *int32, timeframe []string, downloadUrlTtl *int, opts RequestOptions) (*ListUsageExportsResponse, error)
	// GET /system/v1/usage/exports
	ListUsageExportsWithResponse(ctx context.Context, limit *int32, page *int32, timeframe []string, downloadUrlTtl *int, opts RequestOptions) (*ListUsageExportsResponse, *http.Response, error)
}

type NetHTTPUsageExportsAPI struct {
	client *APIClient
}

func NewNetHTTPUsageExportsAPI(client *APIClient) *NetHTTPUsageExportsAPI {
	return &NetHTTPUsageExportsAPI{client: client}
}

// GET /system/v1/usage/exports
func (a *NetHTTPUsageExportsAPI) ListUsageExports(ctx context.Context, limit *int32, page *int32, timeframe []string, downloadUrlTtl *int, opts RequestOptions) (result *ListUsageExportsResponse, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "usage", "exports")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "download_url_ttl", downloadUrlTtl)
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
	return Execute[*ListUsageExportsResponse](client, req, opts)
}

// GET /system/v1/usage/exports
func (a *NetHTTPUsageExportsAPI) ListUsageExportsWithResponse(ctx context.Context, limit *int32, page *int32, timeframe []string, downloadUrlTtl *int, opts RequestOptions) (result *ListUsageExportsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "usage", "exports")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
	URLEncoding.AddScalar(q, "download_url_ttl", downloadUrlTtl)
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
	return ExecuteWithResponse[*ListUsageExportsResponse](client, req, opts)
}
