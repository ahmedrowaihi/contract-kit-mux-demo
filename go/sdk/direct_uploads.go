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

type DirectUploadsAPI interface {
	// GET /video/v1/uploads
	ListDirectUploads(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListUploadsResponse, error)
	// GET /video/v1/uploads
	ListDirectUploadsWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListUploadsResponse, *http.Response, error)
	// POST /video/v1/uploads
	CreateDirectUpload(ctx context.Context, body *CreateUploadRequest, opts RequestOptions) (*UploadResponse, error)
	// POST /video/v1/uploads
	CreateDirectUploadWithResponse(ctx context.Context, body *CreateUploadRequest, opts RequestOptions) (*UploadResponse, *http.Response, error)
	// GET /video/v1/uploads/{UPLOAD_ID}
	GetDirectUpload(ctx context.Context, uPLOADID string, opts RequestOptions) (*UploadResponse, error)
	// GET /video/v1/uploads/{UPLOAD_ID}
	GetDirectUploadWithResponse(ctx context.Context, uPLOADID string, opts RequestOptions) (*UploadResponse, *http.Response, error)
	// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
	CancelDirectUpload(ctx context.Context, uPLOADID string, opts RequestOptions) (*UploadResponse, error)
	// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
	CancelDirectUploadWithResponse(ctx context.Context, uPLOADID string, opts RequestOptions) (*UploadResponse, *http.Response, error)
}

type NetHTTPDirectUploadsAPI struct {
	client *APIClient
}

func NewNetHTTPDirectUploadsAPI(client *APIClient) *NetHTTPDirectUploadsAPI {
	return &NetHTTPDirectUploadsAPI{client: client}
}

// GET /video/v1/uploads
func (a *NetHTTPDirectUploadsAPI) ListDirectUploads(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListUploadsResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads")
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
	return Execute[*ListUploadsResponse](client, req, opts)
}

// GET /video/v1/uploads
func (a *NetHTTPDirectUploadsAPI) ListDirectUploadsWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListUploadsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads")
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
	return ExecuteWithResponse[*ListUploadsResponse](client, req, opts)
}

// POST /video/v1/uploads
func (a *NetHTTPDirectUploadsAPI) CreateDirectUpload(ctx context.Context, body *CreateUploadRequest, opts RequestOptions) (result *UploadResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads")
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
	return Execute[*UploadResponse](client, req, opts)
}

// POST /video/v1/uploads
func (a *NetHTTPDirectUploadsAPI) CreateDirectUploadWithResponse(ctx context.Context, body *CreateUploadRequest, opts RequestOptions) (result *UploadResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads")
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
	return ExecuteWithResponse[*UploadResponse](client, req, opts)
}

// GET /video/v1/uploads/{UPLOAD_ID}
func (a *NetHTTPDirectUploadsAPI) GetDirectUpload(ctx context.Context, uPLOADID string, opts RequestOptions) (result *UploadResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads", url.PathEscape(uPLOADID))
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
	return Execute[*UploadResponse](client, req, opts)
}

// GET /video/v1/uploads/{UPLOAD_ID}
func (a *NetHTTPDirectUploadsAPI) GetDirectUploadWithResponse(ctx context.Context, uPLOADID string, opts RequestOptions) (result *UploadResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads", url.PathEscape(uPLOADID))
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
	return ExecuteWithResponse[*UploadResponse](client, req, opts)
}

// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
func (a *NetHTTPDirectUploadsAPI) CancelDirectUpload(ctx context.Context, uPLOADID string, opts RequestOptions) (result *UploadResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads", url.PathEscape(uPLOADID), "cancel")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return Execute[*UploadResponse](client, req, opts)
}

// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
func (a *NetHTTPDirectUploadsAPI) CancelDirectUploadWithResponse(ctx context.Context, uPLOADID string, opts RequestOptions) (result *UploadResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "uploads", url.PathEscape(uPLOADID), "cancel")
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return ExecuteWithResponse[*UploadResponse](client, req, opts)
}
