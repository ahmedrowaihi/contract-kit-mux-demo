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

type AnnotationsAPI interface {
	// GET /data/v1/annotations
	ListAnnotations(ctx context.Context, limit *int32, page *int32, orderDirection *ListAnnotationsParamOrderDirection, timeframe []string, opts RequestOptions) (*ListAnnotationsResponse, error)
	// GET /data/v1/annotations
	ListAnnotationsWithResponse(ctx context.Context, limit *int32, page *int32, orderDirection *ListAnnotationsParamOrderDirection, timeframe []string, opts RequestOptions) (*ListAnnotationsResponse, *http.Response, error)
	// POST /data/v1/annotations
	CreateAnnotation(ctx context.Context, body *AnnotationInput, opts RequestOptions) (*AnnotationResponse, error)
	// POST /data/v1/annotations
	CreateAnnotationWithResponse(ctx context.Context, body *AnnotationInput, opts RequestOptions) (*AnnotationResponse, *http.Response, error)
	// GET /data/v1/annotations/{ANNOTATION_ID}
	GetAnnotation(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (*AnnotationResponse, error)
	// GET /data/v1/annotations/{ANNOTATION_ID}
	GetAnnotationWithResponse(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (*AnnotationResponse, *http.Response, error)
	// DELETE /data/v1/annotations/{ANNOTATION_ID}
	DeleteAnnotation(ctx context.Context, aNNOTATIONID string, opts RequestOptions) error
	// DELETE /data/v1/annotations/{ANNOTATION_ID}
	DeleteAnnotationWithResponse(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (*http.Response, error)
	// PATCH /data/v1/annotations/{ANNOTATION_ID}
	UpdateAnnotation(ctx context.Context, aNNOTATIONID string, body *AnnotationInput, opts RequestOptions) (*AnnotationResponse, error)
	// PATCH /data/v1/annotations/{ANNOTATION_ID}
	UpdateAnnotationWithResponse(ctx context.Context, aNNOTATIONID string, body *AnnotationInput, opts RequestOptions) (*AnnotationResponse, *http.Response, error)
}

type NetHTTPAnnotationsAPI struct {
	client *APIClient
}

func NewNetHTTPAnnotationsAPI(client *APIClient) *NetHTTPAnnotationsAPI {
	return &NetHTTPAnnotationsAPI{client: client}
}

// GET /data/v1/annotations
func (a *NetHTTPAnnotationsAPI) ListAnnotations(ctx context.Context, limit *int32, page *int32, orderDirection *ListAnnotationsParamOrderDirection, timeframe []string, opts RequestOptions) (result *ListAnnotationsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return Execute[*ListAnnotationsResponse](client, req, opts)
}

// GET /data/v1/annotations
func (a *NetHTTPAnnotationsAPI) ListAnnotationsWithResponse(ctx context.Context, limit *int32, page *int32, orderDirection *ListAnnotationsParamOrderDirection, timeframe []string, opts RequestOptions) (result *ListAnnotationsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return ExecuteWithResponse[*ListAnnotationsResponse](client, req, opts)
}

// POST /data/v1/annotations
func (a *NetHTTPAnnotationsAPI) CreateAnnotation(ctx context.Context, body *AnnotationInput, opts RequestOptions) (result *AnnotationResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations")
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
	return Execute[*AnnotationResponse](client, req, opts)
}

// POST /data/v1/annotations
func (a *NetHTTPAnnotationsAPI) CreateAnnotationWithResponse(ctx context.Context, body *AnnotationInput, opts RequestOptions) (result *AnnotationResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations")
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
	return ExecuteWithResponse[*AnnotationResponse](client, req, opts)
}

// GET /data/v1/annotations/{ANNOTATION_ID}
func (a *NetHTTPAnnotationsAPI) GetAnnotation(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (result *AnnotationResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations", url.PathEscape(aNNOTATIONID))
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
	return Execute[*AnnotationResponse](client, req, opts)
}

// GET /data/v1/annotations/{ANNOTATION_ID}
func (a *NetHTTPAnnotationsAPI) GetAnnotationWithResponse(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (result *AnnotationResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations", url.PathEscape(aNNOTATIONID))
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
	return ExecuteWithResponse[*AnnotationResponse](client, req, opts)
}

// DELETE /data/v1/annotations/{ANNOTATION_ID}
func (a *NetHTTPAnnotationsAPI) DeleteAnnotation(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations", url.PathEscape(aNNOTATIONID))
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

// DELETE /data/v1/annotations/{ANNOTATION_ID}
func (a *NetHTTPAnnotationsAPI) DeleteAnnotationWithResponse(ctx context.Context, aNNOTATIONID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations", url.PathEscape(aNNOTATIONID))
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

// PATCH /data/v1/annotations/{ANNOTATION_ID}
func (a *NetHTTPAnnotationsAPI) UpdateAnnotation(ctx context.Context, aNNOTATIONID string, body *AnnotationInput, opts RequestOptions) (result *AnnotationResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations", url.PathEscape(aNNOTATIONID))
	req, err := http.NewRequestWithContext(ctx, "PATCH", u.String(), nil)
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
	return Execute[*AnnotationResponse](client, req, opts)
}

// PATCH /data/v1/annotations/{ANNOTATION_ID}
func (a *NetHTTPAnnotationsAPI) UpdateAnnotationWithResponse(ctx context.Context, aNNOTATIONID string, body *AnnotationInput, opts RequestOptions) (result *AnnotationResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "annotations", url.PathEscape(aNNOTATIONID))
	req, err := http.NewRequestWithContext(ctx, "PATCH", u.String(), nil)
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
	return ExecuteWithResponse[*AnnotationResponse](client, req, opts)
}
