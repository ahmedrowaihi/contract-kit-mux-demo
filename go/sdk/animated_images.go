package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type AnimatedImagesAPI interface {
	// GET /{PLAYBACK_ID}/animated.{EXTENSION}
	GetAnimated(ctx context.Context, pLAYBACKID string, eXTENSION GetAnimatedParamEXTENSION, tOKEN *string, start *float32, end *float32, width *int, height *int, fps *int, opts RequestOptions) ([]byte, error)
	// GET /{PLAYBACK_ID}/animated.{EXTENSION}
	GetAnimatedWithResponse(ctx context.Context, pLAYBACKID string, eXTENSION GetAnimatedParamEXTENSION, tOKEN *string, start *float32, end *float32, width *int, height *int, fps *int, opts RequestOptions) ([]byte, *http.Response, error)
}

type NetHTTPAnimatedImagesAPI struct {
	client *APIClient
}

func NewNetHTTPAnimatedImagesAPI(client *APIClient) *NetHTTPAnimatedImagesAPI {
	return &NetHTTPAnimatedImagesAPI{client: client}
}

// GET /{PLAYBACK_ID}/animated.{EXTENSION}
func (a *NetHTTPAnimatedImagesAPI) GetAnimated(ctx context.Context, pLAYBACKID string, eXTENSION GetAnimatedParamEXTENSION, tOKEN *string, start *float32, end *float32, width *int, height *int, fps *int, opts RequestOptions) (result []byte, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprintf("animated.%v", eXTENSION)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "start", start)
	URLEncoding.AddScalar(q, "end", end)
	URLEncoding.AddScalar(q, "width", width)
	URLEncoding.AddScalar(q, "height", height)
	URLEncoding.AddScalar(q, "fps", fps)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[[]byte](client, req, opts)
}

// GET /{PLAYBACK_ID}/animated.{EXTENSION}
func (a *NetHTTPAnimatedImagesAPI) GetAnimatedWithResponse(ctx context.Context, pLAYBACKID string, eXTENSION GetAnimatedParamEXTENSION, tOKEN *string, start *float32, end *float32, width *int, height *int, fps *int, opts RequestOptions) (result []byte, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprintf("animated.%v", eXTENSION)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "start", start)
	URLEncoding.AddScalar(q, "end", end)
	URLEncoding.AddScalar(q, "width", width)
	URLEncoding.AddScalar(q, "height", height)
	URLEncoding.AddScalar(q, "fps", fps)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[[]byte](client, req, opts)
}
