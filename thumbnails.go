package mux

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
)

type ThumbnailsAPI interface {
	// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
	GetThumbnail(ctx context.Context, pLAYBACKID string, eXTENSION GetThumbnailParamEXTENSION, tOKEN *string, time *float32, width *int, height *int, rotate *GetThumbnailParamRotate, fitMode *GetThumbnailParamFitMode, flipV *bool, flipH *bool, programTime *int, latest *bool, opts RequestOptions) ([]byte, error)
	// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
	GetThumbnailWithResponse(ctx context.Context, pLAYBACKID string, eXTENSION GetThumbnailParamEXTENSION, tOKEN *string, time *float32, width *int, height *int, rotate *GetThumbnailParamRotate, fitMode *GetThumbnailParamFitMode, flipV *bool, flipH *bool, programTime *int, latest *bool, opts RequestOptions) ([]byte, *http.Response, error)
}

type NetHTTPThumbnailsAPI struct {
	client *APIClient
}

func NewNetHTTPThumbnailsAPI(client *APIClient) *NetHTTPThumbnailsAPI {
	return &NetHTTPThumbnailsAPI{client: client}
}

// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
func (a *NetHTTPThumbnailsAPI) GetThumbnail(ctx context.Context, pLAYBACKID string, eXTENSION GetThumbnailParamEXTENSION, tOKEN *string, time *float32, width *int, height *int, rotate *GetThumbnailParamRotate, fitMode *GetThumbnailParamFitMode, flipV *bool, flipH *bool, programTime *int, latest *bool, opts RequestOptions) (result []byte, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprintf("thumbnail.%v", eXTENSION)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "time", time)
	URLEncoding.AddScalar(q, "width", width)
	URLEncoding.AddScalar(q, "height", height)
	URLEncoding.AddScalar(q, "rotate", rotate)
	URLEncoding.AddScalar(q, "fit_mode", fitMode)
	URLEncoding.AddScalar(q, "flip_v", flipV)
	URLEncoding.AddScalar(q, "flip_h", flipH)
	URLEncoding.AddScalar(q, "program_time", programTime)
	URLEncoding.AddScalar(q, "latest", latest)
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

// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
func (a *NetHTTPThumbnailsAPI) GetThumbnailWithResponse(ctx context.Context, pLAYBACKID string, eXTENSION GetThumbnailParamEXTENSION, tOKEN *string, time *float32, width *int, height *int, rotate *GetThumbnailParamRotate, fitMode *GetThumbnailParamFitMode, flipV *bool, flipH *bool, programTime *int, latest *bool, opts RequestOptions) (result []byte, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, url.PathEscape(pLAYBACKID), url.PathEscape(fmt.Sprintf("thumbnail.%v", eXTENSION)))
	q := u.Query()
	URLEncoding.AddScalar(q, "TOKEN", tOKEN)
	URLEncoding.AddScalar(q, "time", time)
	URLEncoding.AddScalar(q, "width", width)
	URLEncoding.AddScalar(q, "height", height)
	URLEncoding.AddScalar(q, "rotate", rotate)
	URLEncoding.AddScalar(q, "fit_mode", fitMode)
	URLEncoding.AddScalar(q, "flip_v", flipV)
	URLEncoding.AddScalar(q, "flip_h", flipH)
	URLEncoding.AddScalar(q, "program_time", programTime)
	URLEncoding.AddScalar(q, "latest", latest)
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
