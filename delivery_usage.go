package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type DeliveryUsageAPI interface {
	// GET /video/v1/delivery-usage
	ListDeliveryUsage(ctx context.Context, page *int32, limit *int32, assetId *string, liveStreamId *string, timeframe []string, opts RequestOptions) (*ListDeliveryUsageResponse, error)
	// GET /video/v1/delivery-usage
	ListDeliveryUsageWithResponse(ctx context.Context, page *int32, limit *int32, assetId *string, liveStreamId *string, timeframe []string, opts RequestOptions) (*ListDeliveryUsageResponse, *http.Response, error)
}

type NetHTTPDeliveryUsageAPI struct {
	client *APIClient
}

func NewNetHTTPDeliveryUsageAPI(client *APIClient) *NetHTTPDeliveryUsageAPI {
	return &NetHTTPDeliveryUsageAPI{client: client}
}

// GET /video/v1/delivery-usage
func (a *NetHTTPDeliveryUsageAPI) ListDeliveryUsage(ctx context.Context, page *int32, limit *int32, assetId *string, liveStreamId *string, timeframe []string, opts RequestOptions) (result *ListDeliveryUsageResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "delivery-usage")
	q := u.Query()
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "asset_id", assetId)
	URLEncoding.AddScalar(q, "live_stream_id", liveStreamId)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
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
	return Execute[*ListDeliveryUsageResponse](client, req, opts)
}

// GET /video/v1/delivery-usage
func (a *NetHTTPDeliveryUsageAPI) ListDeliveryUsageWithResponse(ctx context.Context, page *int32, limit *int32, assetId *string, liveStreamId *string, timeframe []string, opts RequestOptions) (result *ListDeliveryUsageResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "delivery-usage")
	q := u.Query()
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "asset_id", assetId)
	URLEncoding.AddScalar(q, "live_stream_id", liveStreamId)
	URLEncoding.AddArray(q, "timeframe[]", timeframe, QueryStyleForm, true)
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
	return ExecuteWithResponse[*ListDeliveryUsageResponse](client, req, opts)
}
