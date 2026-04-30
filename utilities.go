package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type UtilitiesAPI interface {
	// GET /system/v1/whoami
	GetWhoami(ctx context.Context, opts RequestOptions) (*WhoAmIResponse, error)
	// GET /system/v1/whoami
	GetWhoamiWithResponse(ctx context.Context, opts RequestOptions) (*WhoAmIResponse, *http.Response, error)
}

type NetHTTPUtilitiesAPI struct {
	client *APIClient
}

func NewNetHTTPUtilitiesAPI(client *APIClient) *NetHTTPUtilitiesAPI {
	return &NetHTTPUtilitiesAPI{client: client}
}

// GET /system/v1/whoami
func (a *NetHTTPUtilitiesAPI) GetWhoami(ctx context.Context, opts RequestOptions) (result *WhoAmIResponse, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "whoami")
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
	return Execute[*WhoAmIResponse](client, req, opts)
}

// GET /system/v1/whoami
func (a *NetHTTPUtilitiesAPI) GetWhoamiWithResponse(ctx context.Context, opts RequestOptions) (result *WhoAmIResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "system", "v1", "whoami")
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
	return ExecuteWithResponse[*WhoAmIResponse](client, req, opts)
}
