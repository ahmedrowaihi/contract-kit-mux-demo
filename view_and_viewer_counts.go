package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type ViewAndViewerCountsAPI interface {
	// GET /counts
	GetEngagementCounts(ctx context.Context, tOKEN *string, opts RequestOptions) (*StatsCountsResponse, error)
	// GET /counts
	GetEngagementCountsWithResponse(ctx context.Context, tOKEN *string, opts RequestOptions) (*StatsCountsResponse, *http.Response, error)
}

type NetHTTPViewAndViewerCountsAPI struct {
	client *APIClient
}

func NewNetHTTPViewAndViewerCountsAPI(client *APIClient) *NetHTTPViewAndViewerCountsAPI {
	return &NetHTTPViewAndViewerCountsAPI{client: client}
}

// GET /counts
func (a *NetHTTPViewAndViewerCountsAPI) GetEngagementCounts(ctx context.Context, tOKEN *string, opts RequestOptions) (result *StatsCountsResponse, err error) {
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
	u.Path = path.Join(u.Path, "counts")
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
	return Execute[*StatsCountsResponse](client, req, opts)
}

// GET /counts
func (a *NetHTTPViewAndViewerCountsAPI) GetEngagementCountsWithResponse(ctx context.Context, tOKEN *string, opts RequestOptions) (result *StatsCountsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "counts")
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
	return ExecuteWithResponse[*StatsCountsResponse](client, req, opts)
}
