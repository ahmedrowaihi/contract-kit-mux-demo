package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type DRMConfigurationsAPI interface {
	// GET /video/v1/drm-configurations
	ListDrmConfigurations(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (*ListDRMConfigurationsResponse, error)
	// GET /video/v1/drm-configurations
	ListDrmConfigurationsWithResponse(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (*ListDRMConfigurationsResponse, *http.Response, error)
	// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
	GetDrmConfiguration(ctx context.Context, dRMCONFIGURATIONID string, opts RequestOptions) (*DRMConfigurationResponse, error)
	// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
	GetDrmConfigurationWithResponse(ctx context.Context, dRMCONFIGURATIONID string, opts RequestOptions) (*DRMConfigurationResponse, *http.Response, error)
}

type NetHTTPDRMConfigurationsAPI struct {
	client *APIClient
}

func NewNetHTTPDRMConfigurationsAPI(client *APIClient) *NetHTTPDRMConfigurationsAPI {
	return &NetHTTPDRMConfigurationsAPI{client: client}
}

// GET /video/v1/drm-configurations
func (a *NetHTTPDRMConfigurationsAPI) ListDrmConfigurations(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (result *ListDRMConfigurationsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "drm-configurations")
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
	return Execute[*ListDRMConfigurationsResponse](client, req, opts)
}

// GET /video/v1/drm-configurations
func (a *NetHTTPDRMConfigurationsAPI) ListDrmConfigurationsWithResponse(ctx context.Context, page *int32, limit *int32, opts RequestOptions) (result *ListDRMConfigurationsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "drm-configurations")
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
	return ExecuteWithResponse[*ListDRMConfigurationsResponse](client, req, opts)
}

// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
func (a *NetHTTPDRMConfigurationsAPI) GetDrmConfiguration(ctx context.Context, dRMCONFIGURATIONID string, opts RequestOptions) (result *DRMConfigurationResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "drm-configurations", url.PathEscape(dRMCONFIGURATIONID))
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
	return Execute[*DRMConfigurationResponse](client, req, opts)
}

// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
func (a *NetHTTPDRMConfigurationsAPI) GetDrmConfigurationWithResponse(ctx context.Context, dRMCONFIGURATIONID string, opts RequestOptions) (result *DRMConfigurationResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "drm-configurations", url.PathEscape(dRMCONFIGURATIONID))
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
	return ExecuteWithResponse[*DRMConfigurationResponse](client, req, opts)
}
